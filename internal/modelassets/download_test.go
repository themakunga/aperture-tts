package modelassets

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDownloadVerifiesAndDoesNotOverwrite(t *testing.T) {
	contents := []byte("model data")
	hash := sha256.Sum256(contents)
	requests := 0
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		requests++
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(contents))), Header: make(http.Header)}, nil
	})}
	asset := Asset{Name: "model.onnx", URL: "https://example.test/model", SHA256: hex.EncodeToString(hash[:])}
	dir := t.TempDir()
	if err := Download(context.Background(), client, dir, asset); err != nil {
		t.Fatal(err)
	}
	if err := Download(context.Background(), client, dir, asset); err != nil {
		t.Fatal(err)
	}
	if requests != 1 {
		t.Fatalf("expected one request, got %d", requests)
	}
	path := filepath.Join(dir, asset.Name)
	if err := os.WriteFile(path, []byte("different"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Download(context.Background(), client, dir, asset); err == nil {
		t.Fatal("existing file was accepted")
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "different" {
		t.Fatal("existing file was changed")
	}
}

func TestDownloadRejectsBadData(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("wrong")), Header: make(http.Header)}, nil
	})}
	dir := t.TempDir()
	if err := Download(context.Background(), client, dir, Asset{Name: "model.onnx", URL: "https://example.test/model", SHA256: "bad"}); err == nil {
		t.Fatal("invalid checksum accepted")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("partial files left: %v, %v", entries, err)
	}
	if err := Download(context.Background(), client, dir, Asset{Name: "../escape", URL: "https://example.test/model"}); err == nil {
		t.Fatal("path traversal accepted")
	}
}
