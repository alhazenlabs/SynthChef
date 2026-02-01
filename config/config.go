package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	TelegramBotToken string
	MongoURI         string
	DBName           string
	CollectionName   string
	AIHost           string
	ModelName        string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, reading from environment variables")
	}

	return &Config{
		TelegramBotToken: getEnv("TELEGRAM_BOT_TOKEN", ""),
		MongoURI:         getEnv("MONGO_URI", "mongodb://admin:password123@localhost:27017"),
		DBName:           getEnv("DB_NAME", "synthchef"),
		CollectionName:   getEnv("COLLECTION_NAME", "user_profiles"),
		AIHost:           getEnv("AI_HOST", "http://localhost:11434"),
		ModelName:        getEnv("MODEL_NAME", "llama3.1:8b"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
