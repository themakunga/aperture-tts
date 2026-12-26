package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/themakunga/aperture-tts/internal/chat"
	"github.com/themakunga/aperture-tts/internal/chatgpt"
	"github.com/themakunga/aperture-tts/internal/config"
	"github.com/themakunga/aperture-tts/internal/tui"
)

func main() {
	path := flag.String("config", config.DefaultPath(), "YAML configuration file")
	chatPath := flag.String("chat-config", chat.DefaultPath(), "chat provider YAML configuration file")
	login := flag.Bool("login", false, "connect a ChatGPT account")
	models := flag.Bool("models", false, "list ChatGPT models available to the connected account")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "Usage: aperture-chat [--config PATH] [--chat-config PATH]")
		os.Exit(2)
	}
	if *login {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		if err := chatgpt.Login(ctx, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("ChatGPT account connected.")
		return
	}
	if *models {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		list, err := chatgpt.Models(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, model := range list {
			fmt.Println(model)
		}
		return
	}
	cfg, err := config.Load(*path)
	if err == nil {
		var chatCfg chat.Config
		chatCfg, err = chat.Load(*chatPath)
		if err == nil {
			err = tui.RunChat(cfg, chatCfg)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
