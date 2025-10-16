package botx

import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "os"

    "github.com/ahoora/hermes/bot/command"
    "github.com/ahoora/hermes/bot/handlers"
    "github.com/ahoora/hermes/bot/router"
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
    for c, desc := range command.All() {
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

    r := router.New(
        router.Route{Command: command.AddLink, Handle: handlers.AddLink},
        router.Route{Command: command.GetLinks, Handle: handlers.GetLinks},
    )
    if r.Dispatch(ctx, router.Params{Bot: b, ChatID: chatID, Text: text, Store: h.Store}) {
        return
    }

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   "Unknown command.",
	})
}

func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}
