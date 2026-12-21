package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/themakunga/aperture-tts/internal/cli"
)

var phrases = map[string]map[string]string{
	"en": {
		"start":      "The session has started.",
		"complete":   "The task is complete.",
		"failure":    "The operation failed. Review the error.",
		"input":      "Your input is required.",
		"permission": "Your approval is required.",
	},
	"es": {
		"start":      "La sesión ha comenzado.",
		"complete":   "La tarea ha terminado.",
		"failure":    "La operación falló. Revisa el error.",
		"input":      "Se necesita tu respuesta.",
		"permission": "Se necesita tu autorización.",
	},
}

func main() {
	event := flag.String("event", "", "start, complete, failure, input, or permission")
	character := flag.String("character", "glados", "glados, wheatley, or cave")
	language := flag.String("lang", "en", "en or es")
	configPath := flag.String("config", "", "YAML configuration file")
	text := flag.String("text", "", "override the event phrase")
	flag.Parse()
	phrase, ok := phrases[*language][*event]
	if !ok || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "Provide a supported --event and --lang.")
		os.Exit(2)
	}
	if *text != "" {
		phrase = *text
	}
	args := []string{*language}
	if *configPath != "" {
		args = append(args, "--config", *configPath)
	}
	args = append(args, "--", phrase)
	os.Exit(cli.Run(*character, args, os.Stdin, os.Stderr))
}
