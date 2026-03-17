package telegram

import (
	"context"
	"fmt"
	"log"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"telegram-pi-bot/internal/pii"
)

type Handler struct {
	bot    *tgbotapi.BotAPI
	runner *pii.Runner
}

func NewHandler(bot *tgbotapi.BotAPI, runner *pii.Runner) *Handler {
	return &Handler{
		bot:    bot,
		runner: runner,
	}
}

func (h *Handler) HandleUpdate(update tgbotapi.Update) {
	if update.Message == nil || update.Message.Text == "" {
		return
	}

	text := strings.TrimSpace(update.Message.Text)
	
	if text == "" {
		return
	}

	log.Printf("received message: %q", text)
	result, err := h.runner.Run(context.Background(), text)
	if err != nil {
		log.Printf("error executing command: %v", err)
		h.sendMessage(update.Message.Chat.ID, fmt.Sprintf("Error: %v", err))
		return
	}

	h.sendMessage(update.Message.Chat.ID, result)
	log.Printf("response sent to chat %d", update.Message.Chat.ID)
}

func (h *Handler) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	
	if len([]rune(text)) > 4000 {
		runes := []rune(text)
		text = string(runes[:4000]) + "\n\n... (truncated)"
		msg.Text = text
	}

	if _, err := h.bot.Send(msg); err != nil {
		log.Printf("failed to send message: %v", err)
	}
}
