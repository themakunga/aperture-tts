package chat

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReplySendsHistoryWithoutTools(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("missing authorization")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if _, ok := body["tools"]; ok {
			t.Error("tools must not be provided")
		}
		if body["store"] != false || !strings.Contains(body["instructions"].(string), "es") {
			t.Errorf("unexpected request: %v", body)
		}
		if !strings.Contains(body["instructions"].(string), "GLaDOS") {
			t.Error("character personality missing")
		}
		if len(body["input"].([]any)) != 2 {
			t.Error("history missing")
		}
		_, _ = w.Write([]byte(`{"status":"completed","output":[{"type":"reasoning"},{"type":"message","content":[{"type":"output_text","text":"Hola"}]}]}`))
	}))
	defer server.Close()
	got, err := reply(context.Background(), server.Client(), server.URL, "test-key", "test-model", []Message{{Role: "user", Content: "Hi"}, {Role: "assistant", Content: "Hello"}}, "es", "glados")
	if err != nil || got != "Hola" {
		t.Fatalf("reply = %q, %v", got, err)
	}
}

func TestCharacterPersonalities(t *testing.T) {
	for name, expected := range map[string]string{"glados": "GLaDOS", "wheatley": "Wheatley", "cave": "Cave Johnson"} {
		if got := personality(name, "es"); !strings.Contains(got, expected) || !strings.Contains(got, "es") {
			t.Fatalf("personality %s: %s", name, got)
		}
	}
}

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	for _, tc := range []struct {
		content string
		valid   bool
	}{
		{"provider: claude\napi_key: key\nmodel: claude-test\n", true},
		{"provider: unknown\napi_key: key\nmodel: model\n", false},
		{"provider: gemini\napi_key: key\nmodel: ../invalid\n", false},
		{"provider: openai\napi_key: ''\nmodel: gpt-5.2\n", false},
	} {
		if err := os.WriteFile(path, []byte(tc.content), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := Load(path)
		if (err == nil) != tc.valid {
			t.Fatalf("Load(%q): %v", tc.content, err)
		}
	}
}

func TestOtherProviders(t *testing.T) {
	for _, provider := range []string{"claude", "gemini"} {
		t.Run(provider, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if _, ok := body["tools"]; ok {
					t.Error("tools supplied")
				}
				if provider == "claude" {
					if r.Header.Get("x-api-key") != "key" || len(body["messages"].([]any)) != 2 {
						t.Error("invalid Claude request")
					}
					_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"Hello"}]}`))
				} else {
					if r.Header.Get("x-goog-api-key") != "key" || body["contents"].([]any)[1].(map[string]any)["role"] != "model" {
						t.Error("invalid Gemini request")
					}
					_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"Hello"}]}}]}`))
				}
			}))
			defer server.Close()
			got, err := otherReply(context.Background(), server.Client(), server.URL, Config{Provider: provider, APIKey: "key", Model: "test"}, []Message{{Role: "user", Content: "Hi"}, {Role: "assistant", Content: "Hi"}}, "en", "glados")
			if err != nil || got != "Hello" {
				t.Fatalf("reply = %q, %v", got, err)
			}
		})
	}
}

func TestReplyRejectsIncompleteAndHTTPFailures(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{{200, `{"status":"incomplete"}`}, {401, `{"error":"secret"}`}} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		}))
		_, err := reply(context.Background(), server.Client(), server.URL, "test-key", "test-model", nil, "en", "glados")
		server.Close()
		if err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatalf("unexpected error: %v", err)
		}
	}
}

func TestQuotaErrorIsActionable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"code":"credit_balance_exhausted","message":"sensitive details"}}`))
	}))
	defer server.Close()
	_, err := reply(context.Background(), server.Client(), server.URL, "key", "model", nil, "en", "glados")
	if err == nil || !strings.Contains(err.Error(), "credits exhausted") || strings.Contains(err.Error(), "sensitive") {
		t.Fatalf("error: %v", err)
	}
}

func TestChatGPTStreamRequiresCompletion(t *testing.T) {
	for _, completed := range []bool{true, false} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
				return
			}
			if body["store"] != false || body["stream"] != true || body["tools"] != nil {
				t.Error("invalid request")
			}
			_, _ = w.Write([]byte("data: {\"type\":\"response.output_text.delta\",\"delta\":\"Hello\"}\n\n"))
			if completed {
				_, _ = w.Write([]byte("data: {\"type\":\"response.completed\"}\n\n"))
			}
		}))
		got, err := streamReply(context.Background(), server.Client(), server.URL, "token", "model", []Message{{Role: "user", Content: "hi"}}, "en", "glados")
		server.Close()
		if completed && (err != nil || got != "Hello") {
			t.Fatalf("reply: %q %v", got, err)
		}
		if !completed && err == nil {
			t.Fatal("accepted incomplete stream")
		}
	}
}
