package router

import (
    "context"
    "strings"

    "github.com/ahoora/hermes/bot/command"
    "github.com/ahoora/hermes/db"
    "github.com/go-telegram/bot"
)

// Params bundles common data passed to handlers.
type Params struct {
    Bot    *bot.Bot
    ChatID int64
    Text   string
    Store  *db.Store
}

// Route binds a command to a handler function.
type Route struct {
    Command command.Command
    Handle  func(ctx context.Context, p Params)
}

// Router matches incoming messages to registered routes.
type Router struct {
    routes []Route
}

func New(routes ...Route) *Router {
    return &Router{routes: routes}
}

// Dispatch finds the first matching route and invokes it. Returns true if handled.
func (r *Router) Dispatch(ctx context.Context, p Params) bool {
    for _, rt := range r.routes {
        if strings.HasPrefix(p.Text, command.Prefix(rt.Command)) {
            rt.Handle(ctx, p)
            return true
        }
    }
    return false
}


