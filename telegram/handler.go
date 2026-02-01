package telegram

import (
	"context"
	"fmt"
	"log"

	"github.com/alhazenlabs/SynthChef/ai"
	"github.com/alhazenlabs/SynthChef/db"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Start(bot *tgbotapi.BotAPI, aiClient *ai.Client, dbClient *db.Client) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		// Handle channel posts
		if update.ChannelPost != nil {
			go handleChannelPost(bot, update.ChannelPost, aiClient, dbClient)
		}
		// Handle direct messages to bot
		if update.Message != nil {
			go handleMessage(bot, update.Message, aiClient, dbClient)
		}
	}
}

func handleChannelPost(bot *tgbotapi.BotAPI, msg *tgbotapi.Message, aiClient *ai.Client, dbClient *db.Client) {
	content := getMessageContent(msg)
	if content == "" {
		return
	}

	log.Printf("Channel post: %s", content)

	// For channels, we might not have a specific 'user' context unless we map channel to user
	// For now, call AI without context
	aiResponse, err := aiClient.Chat(content, "")
	if err != nil {
		log.Printf("AI error: %v", err)
		return
	}

	sendMsg := tgbotapi.NewMessage(msg.Chat.ID, aiResponse)
	sendMsg.ReplyToMessageID = msg.MessageID
	sendMsg.ParseMode = tgbotapi.ModeMarkdown
	bot.Send(sendMsg)
}

func handleMessage(bot *tgbotapi.BotAPI, msg *tgbotapi.Message, aiClient *ai.Client, dbClient *db.Client) {
	content := getMessageContent(msg)
	if content == "" {
		return
	}

	// Check for commands
	if msg.IsCommand() {
		switch msg.Command() {
		case "profile":
			handleProfileCommand(bot, msg, dbClient)
			return
		}
	}

	log.Printf("Direct message from %s: %s", msg.From.UserName, content)

	// Fetch user context
	var userCtx string
	// Try by ID first
	profile, err := dbClient.GetUserProfile(context.Background(), fmt.Sprintf("%d", msg.From.ID))
	if err != nil {
		log.Printf("DB error fetching by ID: %v", err)
	}

	// Fallback to username
	if profile == nil && msg.From.UserName != "" {
		profile, err = dbClient.GetUserProfile(context.Background(), msg.From.UserName)
		if err != nil {
			log.Printf("DB error fetching by Username: %v", err)
		}
	}

	if profile != nil {
		userCtx = profile.ContextString()
		log.Printf("Using context for user %s (ID: %d)", profile.UserID, msg.From.ID)
	}

	aiResponse, err := aiClient.Chat(content, userCtx)
	if err != nil {
		log.Printf("AI error: %v", err)
		reply := tgbotapi.NewMessage(msg.Chat.ID, "Sorry, AI service unavailable.")
		bot.Send(reply)
		return
	}

	reply := tgbotapi.NewMessage(msg.Chat.ID, aiResponse)
	reply.ReplyToMessageID = msg.MessageID
	reply.ParseMode = tgbotapi.ModeMarkdown
	bot.Send(reply)
}

func handleProfileCommand(bot *tgbotapi.BotAPI, msg *tgbotapi.Message, dbClient *db.Client) {
	// Try by ID first
	profile, err := dbClient.GetUserProfile(context.Background(), fmt.Sprintf("%d", msg.From.ID))
	if err != nil {
		log.Printf("DB error: %v", err)
	}

	// Fallback to username
	if profile == nil && msg.From.UserName != "" {
		profile, err = dbClient.GetUserProfile(context.Background(), msg.From.UserName)
		if err != nil {
			log.Printf("DB error: %v", err)
		}
	}

	if profile == nil {
		bot.Send(tgbotapi.NewMessage(msg.Chat.ID, "No profile found for you. Use /setup (coming soon) to set one up!"))
		return
	}

	responseText := fmt.Sprintf("*Your Profile:*\n%s", profile.ContextString())
	reply := tgbotapi.NewMessage(msg.Chat.ID, responseText)
	reply.ParseMode = tgbotapi.ModeMarkdown
	bot.Send(reply)
}

func getMessageContent(msg *tgbotapi.Message) string {
	if msg.Text != "" {
		return msg.Text
	}
	if msg.Caption != "" {
		return msg.Caption
	}
	// Handle audio/voice - extract metadata as text
	if msg.Audio != nil {
		return fmt.Sprintf("Audio: %s (%.0fs)",
			msg.Audio.FileName, msg.Audio.Duration)
	}
	if msg.Voice != nil {
		return fmt.Sprintf("Voice: %.0fs", msg.Voice.Duration)
	}
	return ""
}
