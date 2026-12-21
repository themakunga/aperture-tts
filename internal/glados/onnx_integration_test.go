//go:build cgo

package glados

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"

	ort "github.com/yalue/onnxruntime_go"
)

func TestReferencePhonemizer(t *testing.T) {
	dir := os.Getenv("APERTURE_GLADOS_MODEL_DIR")
	if dir == "" || os.Getenv("ONNXRUNTIME_SHARED_LIBRARY_PATH") == "" {
		t.Skip("set model directory and ONNX Runtime path for integration test")
	}
	if err := initializeRuntime(dir, ""); err != nil {
		t.Fatal(err)
	}
	raw, err := readDictionary(filepath.Join(dir, "lang_phoneme_dict.pkl"))
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := stringDictionary(raw)
	if err != nil {
		t.Fatal(err)
	}
	tokens, indices, err := tokenMaps(dir)
	if err != nil {
		t.Fatal(err)
	}
	session, err := ort.NewDynamicAdvancedSession(filepath.Join(dir, "phomenizer_en.onnx"), []string{"modelInput"}, []string{"modelOutput"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Destroy()
	cases := map[string]string{
		"Hello, test subject.":               "həlˈoʊ, tˈɛst sˈʌbdʒɛkt.",
		"Aperture Science.":                  "ˈæpɚtʃɚ sˈaɪəns.",
		"GLaDOS and OpenAI.":                 "dʒˈiː-lˌæ-dˈiː-ˈoʊ-ˈɛs ænd ˈoʊpən-ˈeːɪ-ˈaɪ.",
		"The cake is a lie.":                 "ðə kˈeɪk ɪz ˈeːɪ lˈaɪ.",
		"supercalifragilisticexpialidocious": "sˌuːpɚkˌælˌɪfɹɐdʒɪlˈᵻzɾik",
	}
	for input, want := range cases {
		got, err := phonemize(input, dictionary, func(words []string) (map[string]string, error) {
			return predictWords(context.Background(), session, tokens, indices, words)
		})
		if err != nil || got != want {
			t.Errorf("%q: got %q, want %q (error: %v)", input, got, want, err)
		}
	}
}

func TestEnglishVoiceInference(t *testing.T) {
	dir := os.Getenv("APERTURE_GLADOS_MODEL_DIR")
	if dir == "" || os.Getenv("ONNXRUNTIME_SHARED_LIBRARY_PATH") == "" {
		t.Skip("set model directory and ONNX Runtime path for integration test")
	}
	samples, rate, err := Synthesize(context.Background(), filepath.Join(dir, "glados.onnx"), "", "", "Hello, test subject.", 1)
	if err != nil {
		t.Fatal(err)
	}
	if rate != 22050 || len(samples) < rate {
		t.Fatalf("unexpected output: rate=%d samples=%d", rate, len(samples))
	}
	nonzero := false
	for _, sample := range samples {
		if math.IsNaN(float64(sample)) || math.IsInf(float64(sample), 0) {
			t.Fatal("non-finite audio")
		}
		if sample != 0 {
			nonzero = true
		}
	}
	if !nonzero {
		t.Fatal("audio is silent")
	}
}
