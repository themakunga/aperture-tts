package glados

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalizeAndPhonemize(t *testing.T) {
	if got := normalize("42 tests at 3.14% / 2"); got != "forty-two tests at three point fourteen percent slash two" {
		t.Fatalf("normalized: %q", got)
	}
	dictionary := map[string]string{"hello": "həloʊ", "world": "wɜld", "a": "eɪ", "i": "aɪ"}
	predict := func(words []string) (map[string]string, error) {
		values := map[string]string{}
		for _, word := range words {
			values[word] = "?"
		}
		return values, nil
	}
	got, err := phonemize("Hello, world! AI.", dictionary, predict)
	if err != nil || got != "həloʊ, wɜld! eɪ-aɪ." {
		t.Fatalf("phonemes: %q, %v", got, err)
	}
	got, err = phonemize("unknown.", dictionary, predict)
	if err != nil || got != "?." {
		t.Fatalf("predicted: %q, %v", got, err)
	}
}

func TestReadDictionaryRejectsUnsafeOpcodes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dictionary.pkl")
	// protocol 4, empty dictionary, mark, string key, integer value, setitems, stop
	data := []byte{0x80, 4, '}', '(', 0x8c, 1, 'x', 'K', 7, 'u', '.'}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	dict, err := readDictionary(path)
	if err != nil || dict["x"] != int64(7) {
		t.Fatalf("dictionary: %#v, %v", dict, err)
	}
	if err := os.WriteFile(path, []byte{0x80, 4, 'c', 'x', '\n', '.'}, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readDictionary(path); err == nil || !strings.Contains(err.Error(), "unsupported pickle opcode") {
		t.Fatalf("unsafe opcode: %v", err)
	}
}
