package telegram

import (
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"telegram-pi-bot/internal/pii"
)

type PollingBot struct {
	bot     *tgbotapi.BotAPI
	handler *Handler
}

func NewPollingBot(token string, runner *pii.Runner) (*PollingBot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot: %w", err)
	}

	log.Printf("authorized as @%s", bot.Self.UserName)

	handler := NewHandler(bot, runner)

	return &PollingBot{
		bot:     bot,
		handler: handler,
	}, nil
}

func (b *PollingBot) Start() error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.bot.GetUpdatesChan(u)

	log.Printf("polling started, waiting for messages...")
	log.Printf("all incoming messages will be sent to pi")

	for update := range updates {
		go b.handler.HandleUpdate(update)
	}

	return nil
}
