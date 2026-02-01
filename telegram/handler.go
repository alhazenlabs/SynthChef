package telegram

import (
    "log"
    "fmt"
    
    "github.com/alhazenlabs/SynthChef/ai"
    tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Start(bot *tgbotapi.BotAPI, aiClient *ai.Client) {
    u := tgbotapi.NewUpdate(0)
    u.Timeout = 60
    updates := bot.GetUpdatesChan(u)

    for update := range updates {
        // Handle channel posts
        if update.ChannelPost != nil {
            go handleChannelPost(bot, update.ChannelPost, aiClient)
        }
        // Handle direct messages to bot
        if update.Message != nil {
            go handleMessage(bot, update.Message, aiClient)
        }
    }
}

func handleChannelPost(bot *tgbotapi.BotAPI, msg *tgbotapi.Message, aiClient *ai.Client) {
    content := getMessageContent(msg)
    if content == "" {
        return
    }

    log.Printf("Channel post: %s", content)
    
    // Send to AI and respond
    aiResponse, err := aiClient.Chat(content)
    if err != nil {
        log.Printf("AI error: %v", err)
        return
    }

    sendMsg := tgbotapi.NewMessage(msg.Chat.ID, aiResponse)
    sendMsg.ReplyToMessageID = msg.MessageID
    sendMsg.ParseMode = tgbotapi.ModeMarkdown
    bot.Send(sendMsg)
}

func handleMessage(bot *tgbotapi.BotAPI, msg *tgbotapi.Message, aiClient *ai.Client) {
    content := getMessageContent(msg)
    if content == "" {
        return
    }

    log.Printf("Direct message from %s: %s", msg.From.UserName, content)
    
    aiResponse, err := aiClient.Chat(content)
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
