package botx

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/ahoora/hermes/db"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type Handler struct {
	Store *db.Store
}

func Start(ctx context.Context, store *db.Store) error {
	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		return fmt.Errorf("BOT_TOKEN not found in environment")
	}

	h := &Handler{Store: store}
	opts := []bot.Option{
		bot.WithDefaultHandler(h.defaultHandler),
	}

	b, err := bot.New(token, opts...)
	if err != nil {
		return err
	}

	commands := []models.BotCommand{}
	for c, desc := range AllCommands() {
		commands = append(commands, models.BotCommand{Command: string(c), Description: desc})
	}
	_, _ = b.SetMyCommands(ctx, &bot.SetMyCommandsParams{Commands: commands})

	b.Start(ctx)
	return nil
}

func (h *Handler) defaultHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	text := update.Message.Text
	chatID := update.Message.Chat.ID

	from := update.Message.From
	var user *db.User

	if from != nil {
		user = &db.User{
			TelegramID:   from.ID,
			Username:     toNullString(from.Username),
			FirstName:    toNullString(from.FirstName),
			LastName:     toNullString(from.LastName),
			IsBot:        from.IsBot,
			LanguageCode: toNullString(from.LanguageCode),
		}
		err := h.Store.UpsertUser(ctx, user)
		if err != nil {
			log.Fatal("could not create/identify user: ", err)
			return
		}
	}

	checks := []handleIfParams{
		{
			Text:    text,
			Command: CommandAddLink,
			Invoke: func() {
				h.handleAddLink(ctx, addLinkParams{Bot: b, ChatID: chatID, Text: text})
			},
		},
		{
			Text:    text,
			Command: CommandGetLinks,
			Invoke: func() {
				h.handleGetLinks(ctx, getLinksParams{Bot: b, ChatID: chatID})
			},
		},
	}

	for _, c := range checks {
		if handleIfCommand(c) {
			return
		}
	}

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   "Unknown command.",
	})
}

type handleIfParams struct {
    Text    string
    Command Command
    Invoke  func()
}

func handleIfCommand(p handleIfParams) bool {
    if strings.HasPrefix(p.Text, Prefix(p.Command)) {
        p.Invoke()
        return true
    }
    return false
}

func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}

type addLinkParams struct {
    Bot    *bot.Bot
    ChatID int64
    Text   string
}

func (h *Handler) handleAddLink(ctx context.Context, p addLinkParams) {
    parts := strings.Fields(p.Text)
    if len(parts) < 2 {
        p.Bot.SendMessage(ctx, &bot.SendMessageParams{ChatID: p.ChatID, Text: "Usage: /addlink <url>"})
        return
    }

    link := parts[1]
    p.Bot.SendMessage(ctx, &bot.SendMessageParams{ChatID: p.ChatID, Text: fmt.Sprintf("✅ Link added: %s", link)})
}

type getLinksParams struct {
    Bot    *bot.Bot
    ChatID int64
}

func (h *Handler) handleGetLinks(ctx context.Context, p getLinksParams) {
    msg := "🔗 Saved links:\n"
    p.Bot.SendMessage(ctx, &bot.SendMessageParams{ChatID: p.ChatID, Text: msg})
}
