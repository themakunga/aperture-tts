package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Voice struct {
	Engine  string   `yaml:"engine"`
	Model   string   `yaml:"model"`
	Config  string   `yaml:"config"`
	Command string   `yaml:"command"`
	Args    []string `yaml:"args"`
}

type Config struct {
	Piper       string `yaml:"piper"`
	Player      string `yaml:"player"`
	ModelDir    string `yaml:"model_dir"`
	ONNXRuntime string `yaml:"onnx_runtime"`
	UI          struct {
		Theme string `yaml:"theme"`
	} `yaml:"ui"`
	Voices map[string]map[string]Voice `yaml:"voices"`
}

func DefaultPath() string {
	if path := os.Getenv("APERTURE_TTS_CONFIG"); path != "" {
		return path
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "config.yaml"
	}
	return filepath.Join(dir, "aperture-tts", "config.yaml")
}

func Load(path string) (Config, error) {
	cfg := Config{Piper: "piper"}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) && path == DefaultPath() && os.Getenv("APERTURE_TTS_CONFIG") == "" {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("read configuration: %w", err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("parse configuration: %w", err)
	}
	if cfg.ModelDir != "" && !filepath.IsAbs(cfg.ModelDir) {
		cfg.ModelDir = filepath.Join(filepath.Dir(path), cfg.ModelDir)
	}
	if cfg.ONNXRuntime != "" && !filepath.IsAbs(cfg.ONNXRuntime) {
		cfg.ONNXRuntime = filepath.Join(filepath.Dir(path), cfg.ONNXRuntime)
	}
	for character, languages := range cfg.Voices {
		for language, voice := range languages {
			if voice.Model != "" && !filepath.IsAbs(voice.Model) {
				voice.Model = filepath.Join(filepath.Dir(path), voice.Model)
			}
			if voice.Config != "" && !filepath.IsAbs(voice.Config) {
				voice.Config = filepath.Join(filepath.Dir(path), voice.Config)
			}
			cfg.Voices[character][language] = voice
		}
	}
	return cfg, nil
}

func (c Config) Voice(character, language string) (Voice, error) {
	if character != "glados" && character != "wheatley" && character != "cave" {
		return Voice{}, fmt.Errorf("unknown character %q", character)
	}
	if language != "en" && language != "es" {
		return Voice{}, fmt.Errorf("language must be en or es")
	}
	v, ok := c.Voices[character][language]
	if !ok {
		var dirs []string
		if dir := os.Getenv("APERTURE_TTS_MODELS"); dir != "" {
			dirs = append(dirs, dir)
		} else if c.ModelDir != "" {
			dirs = append(dirs, c.ModelDir)
		} else {
			dirs = append(dirs, "models")
			if base := os.Getenv("XDG_DATA_HOME"); base != "" {
				dirs = append(dirs, filepath.Join(base, "aperture-tts", "models"))
			} else if home, err := os.UserHomeDir(); err == nil {
				dirs = append(dirs, filepath.Join(home, ".local", "share", "aperture-tts", "models"))
			}
		}
		for _, dir := range dirs {
			if character == "glados" && language == "en" {
				path := filepath.Join(dir, character, language, "glados.onnx")
				if info, err := os.Stat(path); err == nil && !info.IsDir() {
					return Voice{Engine: "glados-native", Model: path}, nil
				}
			}
			path := filepath.Join(dir, character, language, "model.onnx")
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				return Voice{Engine: "piper", Model: path}, nil
			}
		}
		return Voice{}, fmt.Errorf("voice %s/%s is not configured; add a model or configure %s", character, language, DefaultPath())
	}
	if v.Engine == "" {
		v.Engine = "piper"
	}
	return v, nil
}
