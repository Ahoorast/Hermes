package handlers

import (
    "context"
    "fmt"
    "strings"

    "github.com/ahoora/hermes/bot/router"
    "github.com/go-telegram/bot"
)

// AddLink handles the /addlink command.
func AddLink(ctx context.Context, p router.Params) {
    parts := strings.Fields(p.Text)
    if len(parts) < 2 {
        p.Bot.SendMessage(ctx, &bot.SendMessageParams{ChatID: p.ChatID, Text: "Usage: /addlink <url>"})
        return
    }
    link := parts[1]
    p.Bot.SendMessage(ctx, &bot.SendMessageParams{ChatID: p.ChatID, Text: fmt.Sprintf("✅ Link added: %s", link)})
}

// GetLinks handles the /getlinks command.
func GetLinks(ctx context.Context, p router.Params) {
    msg := "🔗 Saved links:\n"
    p.Bot.SendMessage(ctx, &bot.SendMessageParams{ChatID: p.ChatID, Text: msg})
}


