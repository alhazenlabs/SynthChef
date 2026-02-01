package main

import (
    "log"
    "os"
    
    "github.com/alhazenlabs/SynthChef/telegram"
    "github.com/alhazenlabs/SynthChef/ai"
    tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
    token := os.Getenv("TELEGRAM_BOT_TOKEN")
    if token == "" {
        log.Fatal("TELEGRAM_BOT_TOKEN required")
    }

    bot, err := tgbotapi.NewBotAPI(token)
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("Bot %s started", bot.Self.UserName)

    // Initialize AI client
    aiClient := ai.NewClient("http://localhost:11434")

    // Start Telegram handler
    telegram.Start(bot, aiClient)
}
