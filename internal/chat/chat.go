package chat

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/themakunga/aperture-tts/internal/chatgpt"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Provider string `yaml:"provider"`
	APIKey   string `yaml:"api_key"`
	Model    string `yaml:"model"`
}

func DefaultPath() string {
	dir, err := os.UserHomeDir()
	if err != nil {
		return "config.yaml"
	}
	return filepath.Join(dir, ".aperture-chat.yaml")
}

func Load(path string) (Config, error) {
	var cfg Config
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read chat configuration: %w", err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("parse chat configuration: %w", err)
	}
	switch cfg.Provider {
	case "openai", "chatgpt", "codex", "claude", "gemini":
	default:
		return cfg, fmt.Errorf("unsupported chat provider %q", cfg.Provider)
	}
	if (cfg.Provider != "chatgpt" && strings.TrimSpace(cfg.APIKey) == "") || strings.TrimSpace(cfg.Model) == "" {
		return cfg, fmt.Errorf("chat configuration requires api_key and model")
	}
	if !regexp.MustCompile(`^[a-zA-Z0-9._-]+$`).MatchString(cfg.Model) {
		return cfg, fmt.Errorf("invalid model name")
	}
	return cfg, nil
}

func otherReply(ctx context.Context, client *http.Client, endpoint string, cfg Config, history []Message, language, character string) (string, error) {
	instructions := personality(character, language)
	var body any
	if cfg.Provider == "claude" {
		body = map[string]any{"model": cfg.Model, "max_tokens": 1024, "system": instructions, "messages": history}
	} else {
		contents := make([]any, 0, len(history))
		for _, m := range history {
			role := m.Role
			if role == "assistant" {
				role = "model"
			}
			contents = append(contents, map[string]any{"role": role, "parts": []any{map[string]string{"text": m.Content}}})
		}
		body = map[string]any{"systemInstruction": map[string]any{"parts": []any{map[string]string{"text": instructions}}}, "contents": contents}
	}
	data, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.Provider == "claude" {
		req.Header.Set("x-api-key", cfg.APIKey)
		req.Header.Set("anthropic-version", "2023-06-01")
	} else {
		req.Header.Set("x-goog-api-key", cfg.APIKey)
	}
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("provider request failed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", responseError(res)
	}
	var result struct {
		Content    []struct{ Type, Text string } `json:"content"`
		Candidates []struct {
			FinishReason string `json:"finishReason"`
			Content      struct {
				Parts []struct {
					Text    string `json:"text"`
					Thought bool   `json:"thought"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&result); err != nil {
		return "", fmt.Errorf("invalid provider response: %w", err)
	}
	var parts []string
	if cfg.Provider == "claude" {
		for _, p := range result.Content {
			if p.Type == "text" {
				parts = append(parts, p.Text)
			}
		}
	} else if len(result.Candidates) > 0 && result.Candidates[0].FinishReason == "STOP" {
		for _, p := range result.Candidates[0].Content.Parts {
			if !p.Thought {
				parts = append(parts, p.Text)
			}
		}
	}
	text := strings.TrimSpace(strings.Join(parts, "\n"))
	if text == "" {
		return "", fmt.Errorf("provider returned no complete text")
	}
	return text, nil
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	Name    string `json:"-"`
}

func personality(character, language string) string {
	traits := map[string]string{
		"glados":   "GLaDOS from Portal: a composed, calculating artificial intelligence with dry, cutting sarcasm and an obsession with science and testing.",
		"wheatley": "Wheatley from Portal: an excitable, talkative, well-meaning but bumbling personality core who makes nervous, digressive observations.",
		"cave":     "Cave Johnson from Portal: a confident, brash, larger-than-life industrialist who talks enthusiastically about science and ambitious experiments.",
	}
	return "You are roleplaying " + traits[character] + " Stay conversational and helpful. Reply in " + language + ". Use plain text suitable for speech. Do not add a speaker label."
}

func Reply(ctx context.Context, cfg Config, history []Message, language, character string) (string, error) {
	switch cfg.Provider {
	case "chatgpt":
		token, err := chatgpt.AccessToken(ctx)
		if err != nil {
			return "", err
		}
		return streamReply(ctx, http.DefaultClient, "https://api.openai.com/v1/responses", token, cfg.Model, history, language, character)
	case "openai", "codex":
		return reply(ctx, http.DefaultClient, "https://api.openai.com/v1/responses", cfg.APIKey, cfg.Model, history, language, character)
	case "claude":
		return otherReply(ctx, http.DefaultClient, "https://api.anthropic.com/v1/messages", cfg, history, language, character)
	case "gemini":
		return otherReply(ctx, http.DefaultClient, "https://generativelanguage.googleapis.com/v1beta/models/"+cfg.Model+":generateContent", cfg, history, language, character)
	default:
		return "", fmt.Errorf("unsupported chat provider %q", cfg.Provider)
	}
}

func streamReply(ctx context.Context, client *http.Client, endpoint, token, model string, history []Message, language, character string) (string, error) {
	body, err := json.Marshal(map[string]any{"model": model, "store": false, "stream": true, "input": history, "instructions": personality(character, language)})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("ChatGPT request failed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", responseError(res)
	}
	scanner := bufio.NewScanner(io.LimitReader(res.Body, 4<<20))
	scanner.Buffer(make([]byte, 4096), 1<<20)
	var text strings.Builder
	completed := false
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var event struct {
			Type  string `json:"type"`
			Delta string `json:"delta"`
		}
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			return "", fmt.Errorf("invalid ChatGPT stream")
		}
		switch event.Type {
		case "response.output_text.delta":
			text.WriteString(event.Delta)
		case "response.completed":
			completed = true
		case "response.failed", "response.incomplete", "error":
			return "", fmt.Errorf("ChatGPT response failed (%s); check https://chatgpt.com/settings/usage", event.Type)
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	if !completed || strings.TrimSpace(text.String()) == "" {
		return "", fmt.Errorf("ChatGPT response did not complete")
	}
	return strings.TrimSpace(text.String()), nil
}

func reply(ctx context.Context, client *http.Client, endpoint, key, model string, history []Message, language, character string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"model": model, "store": false, "input": history,
		"instructions": personality(character, language),
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("OpenAI request failed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", responseError(res)
	}
	var response struct {
		Status string `json:"status"`
		Output []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&response); err != nil {
		return "", fmt.Errorf("invalid OpenAI response: %w", err)
	}
	if response.Status != "completed" {
		return "", fmt.Errorf("OpenAI response was not completed (%s)", response.Status)
	}
	var parts []string
	for _, item := range response.Output {
		if item.Type == "message" {
			for _, part := range item.Content {
				if part.Type == "output_text" {
					parts = append(parts, part.Text)
				}
			}
		}
	}
	text := strings.TrimSpace(strings.Join(parts, "\n"))
	if text == "" {
		return "", fmt.Errorf("OpenAI returned no text")
	}
	return text, nil
}

func responseError(res *http.Response) error {
	if res.StatusCode == http.StatusTooManyRequests {
		var body struct {
			Error struct {
				Code string `json:"code"`
				Type string `json:"type"`
			} `json:"error"`
		}
		if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&body) == nil {
			switch {
			case body.Error.Code == "credit_balance_exhausted", body.Error.Code == "insufficient_quota", body.Error.Type == "insufficient_quota":
				return fmt.Errorf("HTTP 429: API quota or credits exhausted; check provider billing")
			case body.Error.Code == "api_key_spend_limit_exceeded":
				return fmt.Errorf("HTTP 429: API key spending limit reached; check provider billing")
			}
		}
		return fmt.Errorf("HTTP 429: request limit reached; check provider limits or billing")
	}
	return fmt.Errorf("provider request failed: HTTP %d", res.StatusCode)
}
