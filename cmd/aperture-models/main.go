package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/themakunga/aperture-tts/internal/modelassets"
)

func main() {
	dir := flag.String("dir", "models", "base directory for voice models")
	flag.Parse()
	if flag.NArg() != 2 || flag.Arg(0) != "glados" || flag.Arg(1) != "en" {
		fmt.Fprintln(os.Stderr, "Usage: aperture-models [--dir MODELS_DIR] glados en")
		os.Exit(2)
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	for _, asset := range modelassets.EnglishGLADOS {
		fmt.Fprintf(os.Stderr, "Checking %s...\n", asset.Name)
		if err := modelassets.Download(context.Background(), client, filepath.Join(*dir, "glados", "en"), asset); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
