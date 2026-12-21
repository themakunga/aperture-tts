package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"github.com/themakunga/aperture-tts/internal/config"
	"github.com/themakunga/aperture-tts/internal/speech"
)

const maxText = 1 << 20

func Run(character string, args []string, stdin io.Reader, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprintf(stderr, "Usage: %s <en|es> [--config PATH] [--output FILE] [--no-play] [TEXT...]\nIf TEXT is omitted, read from standard input.\n", character)
		if len(args) == 0 {
			return 2
		}
		return 0
	}
	language := args[0]
	flags := flag.NewFlagSet(character, flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", config.DefaultPath(), "YAML configuration file")
	output := flags.String("output", "", "write WAV to this file")
	noPlay := flags.Bool("no-play", false, "do not play the generated audio")
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	text := strings.Join(flags.Args(), " ")
	if text == "" {
		if f, ok := stdin.(*os.File); ok {
			if stat, err := f.Stat(); err == nil && stat.Mode()&os.ModeCharDevice != 0 {
				fmt.Fprintln(stderr, "Provide text as arguments or standard input.")
				return 2
			}
		}
		data, err := io.ReadAll(io.LimitReader(stdin, maxText+1))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if len(data) > maxText {
			fmt.Fprintln(stderr, "Input exceeds 1 MiB.")
			return 2
		}
		text = string(data)
	}
	if len(text) > maxText {
		fmt.Fprintln(stderr, "Input exceeds 1 MiB.")
		return 2
	}
	if *noPlay && *output == "" {
		fmt.Fprintln(stderr, "--no-play requires --output.")
		return 2
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	path := *output
	if path == "" {
		file, err := os.CreateTemp("", "aperture-tts-*.wav")
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		path = file.Name()
		_ = file.Close()
		defer os.Remove(path)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := speech.Synthesize(ctx, cfg, character, language, text, path); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if !*noPlay {
		if err := speech.Play(ctx, cfg.Player, path); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	return 0
}
