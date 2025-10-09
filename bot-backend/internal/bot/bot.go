package bot

import (
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const (
	commandStart = "start"
	replyStart   = "Hi, user"
	debugMode    = true
)

// Bot инкапсулирует всю логику и состояние бота
type Bot struct {
	botAPI *tgbotapi.BotAPI
}

// New создаёт, настраивает и возвращает новый экземпляр бота
func New(token string) (*Bot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create new bot object: %w", err)
	}

	bot.Debug = debugMode

	return &Bot{botAPI: bot}, nil
}

// Start запускает бота
func (b *Bot) Start() {
	updateConfig := tgbotapi.NewUpdate(0)

	for update := range b.botAPI.GetUpdatesChan(updateConfig) {
		if update.Message != nil && update.Message.Command() == commandStart {
			message := tgbotapi.NewMessage(update.Message.Chat.ID, replyStart)

			if _, err := b.botAPI.Send(message); err != nil {
				log.Printf("failed to send message: %v", err)
			}
		}
	}
}
