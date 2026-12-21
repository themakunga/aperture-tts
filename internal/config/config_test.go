package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVoiceDiscovery(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APERTURE_TTS_MODELS", dir)
	path := filepath.Join(dir, "glados", "es", "model.onnx")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("model"), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := (Config{}).Voice("glados", "es")
	if err != nil || v.Model != path || v.Engine != "piper" {
		t.Fatalf("voice: %#v, %v", v, err)
	}
	if _, err := (Config{}).Voice("cave", "en"); err == nil {
		t.Fatal("missing model accepted")
	}
	if _, err := (Config{}).Voice("glados", "fr"); err == nil {
		t.Fatal("invalid language accepted")
	}
}

func TestLoadRelativePaths(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("ui:\n  theme: cyberpunk\nvoices:\n  glados:\n    es:\n      model: models/voice.onnx\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.UI.Theme != "cyberpunk" || cfg.Voices["glados"]["es"].Model != filepath.Join(dir, "models/voice.onnx") {
		t.Fatalf("unexpected config: %#v", cfg)
	}
}
