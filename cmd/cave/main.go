package main

import (
	"github.com/themakunga/aperture-tts/internal/cli"
	"os"
)

func main() { os.Exit(cli.Run("cave", os.Args[1:], os.Stdin, os.Stderr)) }
