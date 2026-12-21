package speech

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/themakunga/aperture-tts/internal/config"
)

func TestWAVRoundTripAndInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.wav")
	format := waveFormat{channels: 1, rate: 22050, bits: 16}
	pcm := []byte{1, 0, 2, 0}
	if err := writeWAV(path, format, pcm); err != nil {
		t.Fatal(err)
	}
	gotFormat, got, err := readWAV(path)
	if err != nil || gotFormat != format || len(got) != len(pcm) || binary.LittleEndian.Uint16(got) != 1 {
		t.Fatalf("round trip: %#v %v %v", gotFormat, got, err)
	}
	if err := os.WriteFile(path, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := readWAV(path); err == nil {
		t.Fatal("invalid WAV accepted")
	}
}

func TestSynthesizeCombinesSpeechAndPause(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.wav")
	if err := writeWAV(source, waveFormat{channels: 1, rate: 1000, bits: 16}, []byte{1, 0, 2, 0}); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "piper")
	content := "#!/bin/sh\nwhile [ $# -gt 0 ]; do if [ \"$1\" = --output_file ]; then cp \"$SOURCE\" \"$2\"; exit; fi; shift; done\nexit 1\n"
	if err := os.WriteFile(script, []byte(content), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SOURCE", source)
	cfg := config.Config{Piper: script, Voices: map[string]map[string]config.Voice{"glados": {"es": {Model: "fake.onnx"}}}}
	out := filepath.Join(dir, "out.wav")
	if err := Synthesize(context.Background(), cfg, "glados", "es", `<speak>Uno<break time="100ms"/>Dos</speak>`, out); err != nil {
		t.Fatal(err)
	}
	_, pcm, err := readWAV(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(pcm) != 208 {
		t.Fatalf("expected two 4-byte samples and 200 bytes of silence, got %d", len(pcm))
	}
	for _, b := range pcm[4:204] {
		if b != 0 {
			t.Fatal("pause is not silence")
		}
	}
}

func TestRejectModelAsOutput(t *testing.T) {
	model := filepath.Join(t.TempDir(), "model.onnx")
	if err := os.WriteFile(model, []byte("model"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{Voices: map[string]map[string]config.Voice{"glados": {"es": {Model: model}}}}
	if err := Synthesize(context.Background(), cfg, "glados", "es", "Hola", model); err == nil {
		t.Fatal("allowed model overwrite")
	}
}
