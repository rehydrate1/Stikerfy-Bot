package main

import (
	"log"
	"os"

	"github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

const (
	commandStart = "start"
	replyStart   = "Hi, user"
	debugMode    = true
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	bot, err := tgbotapi.NewBotAPI(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if err != nil {
		log.Fatalf("Failed to create new bot object: %v", err)
	}
	bot.Debug = debugMode

	updateConfig := tgbotapi.NewUpdate(0)

	for update := range bot.GetUpdatesChan(updateConfig) {
		if update.Message != nil && update.Message.Command() == commandStart {
			message := tgbotapi.NewMessage(update.Message.Chat.ID, replyStart)

			if _, err := bot.Send(message); err != nil {
				log.Printf("Failed to send message: %v", err)
			}
		}
	}
}
