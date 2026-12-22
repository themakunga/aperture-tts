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
	if flag.NArg() != 2 || flag.Arg(0) != "glados" || (flag.Arg(1) != "en" && flag.Arg(1) != "es") {
		fmt.Fprintln(os.Stderr, "Usage: aperture-models [--dir MODELS_DIR] glados {en|es}")
		os.Exit(2)
	}
	assets := modelassets.EnglishGLADOS
	if flag.Arg(1) == "es" {
		assets = modelassets.SpanishGLADOS
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	for _, asset := range assets {
		fmt.Fprintf(os.Stderr, "Checking %s...\n", asset.Name)
		if err := modelassets.Download(context.Background(), client, filepath.Join(*dir, "glados", flag.Arg(1)), asset); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
