package main

import (
    "log"
    
    "github.com/alhazenlabs/SynthChef/telegram"
    "github.com/alhazenlabs/SynthChef/ai"
    "github.com/alhazenlabs/SynthChef/db"
    "github.com/alhazenlabs/SynthChef/config"
    tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
    cfg := config.LoadConfig()

    if cfg.TelegramBotToken == "" {
        log.Fatal("TELEGRAM_BOT_TOKEN required in .env or environment")
    }

    bot, err := tgbotapi.NewBotAPI(cfg.TelegramBotToken)
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("Bot %s started", bot.Self.UserName)

    // Initialize AI client
    aiClient := ai.NewClient(cfg.AIHost)
    aiClient.SetModel(cfg.ModelName)

    // Initialize MongoDB client
    dbClient, err := db.NewClient(cfg.MongoURI, cfg.DBName, cfg.CollectionName)
    if err != nil {
        log.Fatalf("Failed to connect to MongoDB: %v", err)
    }

    // Start Telegram handler
    telegram.Start(bot, aiClient, dbClient)
}
