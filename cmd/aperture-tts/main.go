package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/themakunga/aperture-tts/internal/config"
	"github.com/themakunga/aperture-tts/internal/tui"
)

func main() {
	path := flag.String("config", config.DefaultPath(), "YAML configuration file")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "Usage: aperture-tts [--config PATH]")
		os.Exit(2)
	}
	cfg, err := config.Load(*path)
	if err == nil {
		err = tui.Run(cfg)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
