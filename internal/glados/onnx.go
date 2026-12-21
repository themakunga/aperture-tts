//go:build cgo

package glados

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	ort "github.com/yalue/onnxruntime_go"
)

var runtimeOnce sync.Once
var runtimeErr error

func initializeRuntime(modelDir, configured string) error {
	runtimeOnce.Do(func() {
		path := configured
		if path == "" {
			path = os.Getenv("ONNXRUNTIME_SHARED_LIBRARY_PATH")
		}
		if path == "" {
			name := "libonnxruntime.so"
			if runtime.GOOS == "darwin" {
				name = "libonnxruntime.dylib"
			}
			if runtime.GOOS == "windows" {
				name = "onnxruntime.dll"
			}
			candidate := filepath.Join(modelDir, name)
			if _, err := os.Stat(candidate); err == nil {
				path = candidate
			} else {
				path = name
			}
		}
		ort.SetSharedLibraryPath(path)
		if err := ort.InitializeEnvironment(); err != nil {
			runtimeErr = fmt.Errorf("initialize ONNX Runtime %q: %w (set ONNXRUNTIME_SHARED_LIBRARY_PATH)", path, err)
		}
	})
	return runtimeErr
}

type voiceConfig struct {
	Audio struct {
		SampleRate int `json:"sample_rate"`
	} `json:"audio"`
	Inference struct {
		NoiseScale  float32 `json:"noise_scale"`
		LengthScale float32 `json:"length_scale"`
		NoiseW      float32 `json:"noise_w"`
	} `json:"inference"`
	PhonemeIDs map[string][]int64 `json:"phoneme_id_map"`
}

func readVoiceConfig(path string) (voiceConfig, error) {
	cfg := voiceConfig{}
	cfg.Inference.NoiseScale = .667
	cfg.Inference.LengthScale = 1
	cfg.Inference.NoiseW = .8
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	if cfg.Audio.SampleRate <= 0 || len(cfg.PhonemeIDs["^"]) == 0 || len(cfg.PhonemeIDs["$"]) == 0 || len(cfg.PhonemeIDs["_"]) == 0 {
		return cfg, fmt.Errorf("invalid voice configuration")
	}
	return cfg, nil
}

func tokenMaps(dir string) (map[string]int64, map[int64]string, error) {
	encoded, err := readDictionary(filepath.Join(dir, "token_to_idx.pkl"))
	if err != nil {
		return nil, nil, err
	}
	decoded, err := readDictionary(filepath.Join(dir, "idx_to_token.pkl"))
	if err != nil {
		return nil, nil, err
	}
	tokens := make(map[string]int64, len(encoded))
	indices := make(map[int64]string, len(decoded))
	for k, v := range encoded {
		key, ok := k.(string)
		if !ok {
			return nil, nil, fmt.Errorf("invalid token key")
		}
		value, ok := v.(int64)
		if !ok {
			return nil, nil, fmt.Errorf("invalid token ID")
		}
		tokens[key] = value
	}
	for k, v := range decoded {
		key, ok := k.(int64)
		if !ok {
			return nil, nil, fmt.Errorf("invalid index")
		}
		value, ok := v.(string)
		if !ok {
			return nil, nil, fmt.Errorf("invalid index value")
		}
		indices[key] = value
	}
	if tokens["<start>"] != 1 || tokens["<end>"] != 2 {
		return nil, nil, fmt.Errorf("invalid phonemizer token map")
	}
	return tokens, indices, nil
}

func predictWords(ctx context.Context, session *ort.DynamicAdvancedSession, tokens map[string]int64, indices map[int64]string, words []string) (map[string]string, error) {
	result := make(map[string]string, len(words))
	for start := 0; start < len(words); start += 32 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		end := start + 32
		if end > len(words) {
			end = len(words)
		}
		batch := words[start:end]
		data := make([]int64, len(batch)*64)
		for i, word := range batch {
			sequence := []int64{tokens["<start>"]}
			for _, char := range strings.ToLower(word) {
				if token, ok := tokens[string(char)]; ok {
					for j := 0; j < 3; j++ {
						sequence = append(sequence, token)
					}
				}
			}
			sequence = append(sequence, tokens["<end>"])
			if len(sequence) > 64 {
				sequence = sequence[:64]
			}
			copy(data[i*64:(i+1)*64], sequence)
		}
		input, err := ort.NewTensor(ort.NewShape(int64(len(batch)), 64), data)
		if err != nil {
			return nil, err
		}
		outputs := []ort.Value{nil}
		err = session.Run([]ort.Value{input}, outputs)
		_ = input.Destroy()
		if err != nil {
			return nil, fmt.Errorf("predict phonemes: %w", err)
		}
		output, ok := outputs[0].(*ort.Tensor[float32])
		if !ok {
			if outputs[0] != nil {
				_ = outputs[0].Destroy()
			}
			return nil, fmt.Errorf("unexpected phonemizer output type")
		}
		shape := output.GetShape()
		logits := output.GetData()
		if len(shape) != 3 || shape[0] != int64(len(batch)) || shape[1] != 64 || shape[2] != 64 || len(logits) != len(batch)*64*64 {
			_ = output.Destroy()
			return nil, fmt.Errorf("unexpected phonemizer output shape %v", shape)
		}
		for i, word := range batch {
			var phonemes strings.Builder
			previous := int64(-1)
			for frame := 0; frame < 64; frame++ {
				base := (i*64 + frame) * 64
				best := 0
				for j := 1; j < 64; j++ {
					if logits[base+j] > logits[base+best] {
						best = j
					}
				}
				id := int64(best)
				if id == previous {
					continue
				}
				previous = id
				if id == 0 {
					continue
				}
				if id == 2 {
					break
				}
				if token := indices[id]; token != "_" && token != "<end>" && token != "<en_us>" {
					phonemes.WriteString(token)
				}
			}
			result[word] = phonemes.String()
		}
		_ = output.Destroy()
	}
	return result, nil
}

// Synthesize runs the upstream English phonemizer and voice models through ONNX Runtime.
func Synthesize(ctx context.Context, model, configPath, runtimePath, text string, rate float64) ([]float32, int, error) {
	dir := filepath.Dir(model)
	if err := initializeRuntime(dir, runtimePath); err != nil {
		return nil, 0, err
	}
	if configPath == "" {
		configPath = model + ".json"
	}
	cfg, err := readVoiceConfig(configPath)
	if err != nil {
		return nil, 0, fmt.Errorf("read GLaDOS voice config: %w", err)
	}
	raw, err := readDictionary(filepath.Join(dir, "lang_phoneme_dict.pkl"))
	if err != nil {
		return nil, 0, fmt.Errorf("read phoneme dictionary: %w", err)
	}
	dictionary, err := stringDictionary(raw)
	if err != nil {
		return nil, 0, err
	}
	tokens, indices, err := tokenMaps(dir)
	if err != nil {
		return nil, 0, fmt.Errorf("read phonemizer tokens: %w", err)
	}
	phonemizer, err := ort.NewDynamicAdvancedSession(filepath.Join(dir, "phomenizer_en.onnx"), []string{"modelInput"}, []string{"modelOutput"}, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("load phonemizer: %w", err)
	}
	defer phonemizer.Destroy()
	phonemes, err := phonemize(text, dictionary, func(words []string) (map[string]string, error) {
		return predictWords(ctx, phonemizer, tokens, indices, words)
	})
	if err != nil {
		return nil, 0, err
	}
	ids := append([]int64{}, cfg.PhonemeIDs["^"]...)
	for _, r := range phonemes {
		if v, ok := cfg.PhonemeIDs[string(r)]; ok {
			ids = append(ids, v...)
			ids = append(ids, cfg.PhonemeIDs["_"]...)
		}
	}
	ids = append(ids, cfg.PhonemeIDs["$"]...)
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	voice, err := ort.NewDynamicAdvancedSession(model, []string{"input", "input_lengths", "scales"}, []string{"output"}, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("load voice model: %w", err)
	}
	defer voice.Destroy()
	input, err := ort.NewTensor(ort.NewShape(1, int64(len(ids))), ids)
	if err != nil {
		return nil, 0, err
	}
	defer input.Destroy()
	length, err := ort.NewTensor(ort.NewShape(1), []int64{int64(len(ids))})
	if err != nil {
		return nil, 0, err
	}
	defer length.Destroy()
	scales, err := ort.NewTensor(ort.NewShape(3), []float32{cfg.Inference.NoiseScale, cfg.Inference.LengthScale / float32(rate), cfg.Inference.NoiseW})
	if err != nil {
		return nil, 0, err
	}
	defer scales.Destroy()
	outputs := []ort.Value{nil}
	if err := voice.Run([]ort.Value{input, length, scales}, outputs); err != nil {
		return nil, 0, fmt.Errorf("synthesize speech: %w", err)
	}
	output, ok := outputs[0].(*ort.Tensor[float32])
	if !ok {
		if outputs[0] != nil {
			_ = outputs[0].Destroy()
		}
		return nil, 0, fmt.Errorf("unexpected voice output type")
	}
	defer output.Destroy()
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	return append([]float32(nil), output.GetData()...), cfg.Audio.SampleRate, nil
}
