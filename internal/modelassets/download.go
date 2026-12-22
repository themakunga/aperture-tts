package modelassets

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type Asset struct{ Name, URL, SHA256 string }

const source = "https://github.com/themakunga/aperture-tts-models/releases/download/glados-en-v1.0.0/"
const release = source

var EnglishGLADOS = []Asset{
	{"glados.onnx", release + "glados.onnx", "17ea16dd18e1bac343090b8589042b4052f1e5456d42cad8842a4f110de25095"},
	{"phomenizer_en.onnx", release + "phomenizer_en.onnx", "b64dbbeca8b350927a0b6ca5c4642e0230173034abd0b5bb72c07680d700c5a0"},
	{"glados.onnx.json", source + "glados.onnx.json", "01f5e602e1ec04daec6d54960e4d641b5de305f39186e40bf9b4a47bd757a489"},
	{"lang_phoneme_dict.pkl", source + "lang_phoneme_dict.pkl", "9250e3841742081397ef98765e75eecfa7b11d55520bad57a9e22eccb4d3152e"},
	{"token_to_idx.pkl", source + "token_to_idx.pkl", "32b4f54ac2c662b4e6cd9e9dc77461ad08c27c531992ab38359c11375a154e43"},
	{"idx_to_token.pkl", source + "idx_to_token.pkl", "398c6fb9016d9ee380684c3b0f2ac6b10f959edc202e9a5fbd6be009bdfcdecb"},
	{"phoneme_to_id.pkl", source + "phoneme_to_id.pkl", "9e3701cc22f596ae2add7c52953208fda47d55890a6b5f16612de3fe7336259e"},
}

var SpanishGLADOS = []Asset{
	{"model.onnx", "https://github.com/themakunga/aperture-tts-models/releases/download/glados-es-v1.0.0/model.onnx", "f23f7f31b49509fd47747c8f2e978076d0e0bc33d2d3244f2ee1b832a2618a88"},
	{"model.onnx.json", "https://github.com/themakunga/aperture-tts-models/releases/download/glados-es-v1.0.0/model.onnx.json", "4f6a319395d8757543544652d3eb4636493dabe5cb651dc62bf220861ea87be3"},
}

func verify(path, want string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != want {
		return fmt.Errorf("%s exists but has a different checksum", path)
	}
	return nil
}

// Download verifies the expected checksum and never overwrites existing assets.
func Download(ctx context.Context, client *http.Client, dir string, asset Asset) error {
	if asset.Name == "." || filepath.Base(asset.Name) != asset.Name || asset.Name == "" {
		return fmt.Errorf("invalid asset name")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	destination := filepath.Join(dir, asset.Name)
	if err := verify(destination, asset.SHA256); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.URL, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: HTTP %d", asset.Name, response.StatusCode)
	}
	temp, err := os.CreateTemp(dir, ".aperture-download-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(temp, h), io.LimitReader(response.Body, (256<<20)+1))
	if copyErr == nil && n > 256<<20 {
		copyErr = fmt.Errorf("download exceeds size limit")
	}
	if copyErr == nil && hex.EncodeToString(h.Sum(nil)) != asset.SHA256 {
		copyErr = fmt.Errorf("checksum mismatch for %s", asset.Name)
	}
	if copyErr == nil {
		copyErr = temp.Chmod(0644)
	}
	if copyErr == nil {
		copyErr = temp.Sync()
	}
	if err := temp.Close(); copyErr == nil {
		copyErr = err
	}
	if copyErr != nil {
		return copyErr
	}
	if err := os.Link(temp.Name(), destination); err != nil {
		if os.IsExist(err) {
			return verify(destination, asset.SHA256)
		}
		return err
	}
	return nil
}
