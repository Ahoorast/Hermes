package main

import (
    "context"
    "fmt"
    "os"
    "os/signal"

    botx "github.com/ahoora/hermes/bot"
    "github.com/ahoora/hermes/db"
    "github.com/joho/godotenv"
)

func main() {
    if err := godotenv.Load(); err != nil {
        fmt.Println("warning: could not load .env file:", err)
    }

    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
    defer cancel()

    store, err := db.Connect(ctx)
    if err != nil {
        panic(err)
    }

    if err := botx.Start(ctx, store); err != nil {
        panic(err)
    }
}

