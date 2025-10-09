package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"

	"github.com/rehydrate1/Stikerfy-Bot/internal/bot"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("Failed to get bot token")
	}

	bot, err := bot.New(token)
	if err != nil {
		log.Fatalf("Failed to connect to Telegram: %v", err)
	}

	bot.Start()
}
