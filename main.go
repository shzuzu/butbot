// package main

// import (
// 	"context"
// 	"log"
// 	"os"
// 	"os/signal"

// 	"github.com/go-telegram/bot"
// 	"github.com/go-telegram/bot/models"
// )

// func main() {
// 	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
// 	defer cancel()

// 	b, err := bot.New("")
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	// Команда /get — работает и в группе, и в ЛС
// 	b.RegisterHandler(bot.HandlerTypeMessageText, "/get", bot.MatchTypeContains, func(ctx context.Context, b *bot.Bot, update *models.Update) {
// 		log.Printf("Chat ID: %d, Chat Type: %s", update.Message.Chat.ID, update.Message.Chat.Type)
// 		b.SendMessage(ctx, &bot.SendMessageParams{
// 			ChatID: update.Message.Chat.ID,
// 			Text:   "Команда /get получена ✅",
// 		})
// 	})

//		b.Start(ctx)
//	}
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/go-telegram/bot"

	"tg_bot/internal/handlers"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	opts := []bot.Option{}
	// cfg := config.ReadConfig()
	b, err := bot.New(os.Getenv("API_TOKEN"), opts...)
	if err != nil {
		panic(err)
	}

	b.RegisterHandler(bot.HandlerTypeMessageText, "привет", bot.MatchTypeContains, handlers.Hellohandler)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/get", bot.MatchTypePrefix, handlers.Handler)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/cat", bot.MatchTypePrefix, handlers.SendCatHandler)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypePrefix, handlers.SendHelloHandler)

	b.Start(ctx)
}
