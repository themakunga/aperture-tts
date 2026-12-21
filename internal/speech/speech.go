package speech

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/themakunga/aperture-tts/internal/config"
	"github.com/themakunga/aperture-tts/internal/glados"
	"github.com/themakunga/aperture-tts/internal/markup"
)

type waveFormat struct {
	channels uint16
	rate     uint32
	bits     uint16
}

func readWAV(path string) (waveFormat, []byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return waveFormat{}, nil, err
	}
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return waveFormat{}, nil, fmt.Errorf("invalid WAV file")
	}
	var format waveFormat
	var audio []byte
	for pos := 12; pos+8 <= len(b); {
		id := string(b[pos : pos+4])
		size := int(binary.LittleEndian.Uint32(b[pos+4 : pos+8]))
		pos += 8
		if size > len(b)-pos {
			return waveFormat{}, nil, fmt.Errorf("truncated WAV chunk")
		}
		chunk := b[pos : pos+size]
		switch id {
		case "fmt ":
			if len(chunk) < 16 || binary.LittleEndian.Uint16(chunk[:2]) != 1 {
				return waveFormat{}, nil, fmt.Errorf("only PCM WAV audio is supported")
			}
			format = waveFormat{binary.LittleEndian.Uint16(chunk[2:4]), binary.LittleEndian.Uint32(chunk[4:8]), binary.LittleEndian.Uint16(chunk[14:16])}
		case "data":
			audio = append(audio, chunk...)
		}
		pos += size + size%2
	}
	if format.channels == 0 || format.rate == 0 || format.bits != 16 || len(audio) == 0 {
		return waveFormat{}, nil, fmt.Errorf("expected 16-bit PCM WAV audio")
	}
	return format, audio, nil
}

func writeWAV(path string, format waveFormat, audio []byte) error {
	if uint64(len(audio))+36 > uint64(^uint32(0)) {
		return fmt.Errorf("audio is too large for WAV")
	}
	var out bytes.Buffer
	out.WriteString("RIFF")
	_ = binary.Write(&out, binary.LittleEndian, uint32(len(audio)+36))
	out.WriteString("WAVEfmt ")
	_ = binary.Write(&out, binary.LittleEndian, uint32(16))
	_ = binary.Write(&out, binary.LittleEndian, uint16(1))
	_ = binary.Write(&out, binary.LittleEndian, format.channels)
	_ = binary.Write(&out, binary.LittleEndian, format.rate)
	block := format.channels * format.bits / 8
	_ = binary.Write(&out, binary.LittleEndian, format.rate*uint32(block))
	_ = binary.Write(&out, binary.LittleEndian, block)
	_ = binary.Write(&out, binary.LittleEndian, format.bits)
	out.WriteString("data")
	_ = binary.Write(&out, binary.LittleEndian, uint32(len(audio)))
	out.Write(audio)
	return os.WriteFile(path, out.Bytes(), 0600)
}

// Synthesize renders text or supported SSML into a WAV file.
func Synthesize(ctx context.Context, cfg config.Config, character, language, text, output string) error {
	return SynthesizeAtRate(ctx, cfg, character, language, text, output, 1)
}

// SynthesizeAtRate applies a global speaking rate in addition to SSML prosody.
func SynthesizeAtRate(ctx context.Context, cfg config.Config, character, language, text, output string, rate float64) error {
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0.5 || rate > 2 {
		return fmt.Errorf("speaking rate must be between 0.5 and 2.0")
	}
	voice, err := cfg.Voice(character, language)
	if err != nil {
		return err
	}
	if voice.Model != "" {
		modelPath, modelErr := filepath.Abs(voice.Model)
		outputPath, outputErr := filepath.Abs(output)
		if modelErr != nil || outputErr != nil {
			return fmt.Errorf("resolve output or model path")
		}
		if modelPath == outputPath {
			return fmt.Errorf("output must not overwrite the voice model")
		}
		modelInfo, modelErr := os.Stat(modelPath)
		outputInfo, outputErr := os.Stat(outputPath)
		if modelErr == nil && outputErr == nil && os.SameFile(modelInfo, outputInfo) {
			return fmt.Errorf("output must not overwrite the voice model")
		}
	}
	segments, err := markup.Parse(text)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "aperture-tts-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	var format waveFormat
	var audio []byte
	var pending time.Duration
	for i, segment := range segments {
		if segment.Text == "" {
			pending += segment.Pause
			continue
		}
		segment.Rate *= rate
		path := filepath.Join(dir, fmt.Sprintf("segment-%d.wav", i))
		var cmd *exec.Cmd
		switch voice.Engine {
		case "piper":
			if voice.Model == "" {
				return fmt.Errorf("voice %s/%s has no Piper model configured", character, language)
			}
			piper := cfg.Piper
			if piper == "" {
				piper = "piper"
			}
			args := []string{"--model", voice.Model, "--output_file", path}
			if voice.Config != "" {
				args = append(args, "--config", voice.Config)
			}
			if segment.Rate != 1 {
				args = append(args, "--length-scale", strconv.FormatFloat(1/segment.Rate, 'f', 3, 64))
			}
			cmd = exec.CommandContext(ctx, piper, args...)
			cmd.Stdin = strings.NewReader(segment.Text + "\n")
		case "glados-legacy":
			if voice.Command == "" {
				return fmt.Errorf("legacy voice requires a command")
			}
			if segment.Rate != 1 {
				return fmt.Errorf("the legacy engine does not support rate or strong emphasis")
			}
			args := append(append([]string{}, voice.Args...), "-t", segment.Text, "-q", "-o", path)
			cmd = exec.CommandContext(ctx, voice.Command, args...)
		case "glados-native":
			if voice.Model == "" {
				return fmt.Errorf("native GLaDOS voice requires a model")
			}
			samples, sampleRate, err := glados.Synthesize(ctx, voice.Model, voice.Config, cfg.ONNXRuntime, segment.Text, segment.Rate)
			if err != nil {
				return fmt.Errorf("synthesis failed: %w", err)
			}
			pcm := make([]byte, len(samples)*2)
			for j, sample := range samples {
				scaled := float64(sample) * 32767
				if scaled > 32767 {
					scaled = 32767
				}
				if scaled < -32768 {
					scaled = -32768
				}
				binary.LittleEndian.PutUint16(pcm[j*2:j*2+2], uint16(int16(scaled)))
			}
			if err := writeWAV(path, waveFormat{channels: 1, rate: uint32(sampleRate), bits: 16}, pcm); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported voice engine %q", voice.Engine)
		}
		if cmd != nil {
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("synthesis failed: %w: %s", err, strings.TrimSpace(stderr.String()))
			}
		}
		f, pcm, err := readWAV(path)
		if err != nil {
			return fmt.Errorf("read synthesized audio: %w", err)
		}
		if format.rate != 0 && f != format {
			return fmt.Errorf("synthesized segments have different audio formats")
		}
		format = f
		if pending > 0 {
			audio = append(audio, make([]byte, int64(f.rate)*int64(f.channels)*2*int64(pending)/int64(time.Second))...)
			pending = 0
		}
		if segment.Volume != 1 {
			for j := 0; j+1 < len(pcm); j += 2 {
				sample := float64(int16(binary.LittleEndian.Uint16(pcm[j:j+2]))) * segment.Volume
				if sample > 32767 {
					sample = 32767
				}
				if sample < -32768 {
					sample = -32768
				}
				binary.LittleEndian.PutUint16(pcm[j:j+2], uint16(int16(sample)))
			}
		}
		audio = append(audio, pcm...)
	}
	if format.rate == 0 {
		return fmt.Errorf("no speech to synthesize")
	}
	if pending > 0 {
		audio = append(audio, make([]byte, int64(format.rate)*int64(format.channels)*2*int64(pending)/int64(time.Second))...)
	}
	return writeWAV(output, format, audio)
}

// Duration returns the duration of a supported PCM WAV file.
func Duration(path string) (time.Duration, error) {
	format, audio, err := readWAV(path)
	if err != nil {
		return 0, err
	}
	bytesPerSecond := int64(format.rate) * int64(format.channels) * int64(format.bits/8)
	return time.Duration(int64(len(audio)) * int64(time.Second) / bytesPerSecond), nil
}

func Play(ctx context.Context, player, path string) error {
	if player == "" {
		switch runtime.GOOS {
		case "darwin":
			player = "afplay"
		case "linux":
			for _, name := range []string{"pw-play", "paplay", "aplay"} {
				if _, err := exec.LookPath(name); err == nil {
					player = name
					break
				}
			}
		default:
			return fmt.Errorf("configure an audio player for %s", runtime.GOOS)
		}
	}
	if player == "" {
		return fmt.Errorf("no audio player found; configure player in YAML")
	}
	cmd := exec.CommandContext(ctx, player, path)
	cmd.Stdout = io.Discard
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("audio playback failed: %w", err)
	}
	return nil
}
