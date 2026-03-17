package main

import (
	"log"
	"time"

	"telegram-pi-bot/internal/config"
	"telegram-pi-bot/internal/pii"
	"telegram-pi-bot/internal/telegram"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	runner := pii.NewRunner(cfg.PII.Path, cfg.PII.Args, 30*time.Second)
	bot, err := telegram.NewPollingBot(cfg.Telegram.BotToken, runner)
	if err != nil {
		log.Fatalf("failed to create bot: %v", err)
	}

	log.Printf("starting bot in polling mode...")
	log.Printf("all messages will be forwarded to pi")
	
	if err := bot.Start(); err != nil {
		log.Fatalf("bot failed: %v", err)
	}
}
