package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
)

func main() {
	// region Bot Setup
	ctx := context.Background()
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		log.Fatal("Необходимая переменная окружения отстутствует. ", "BOT_TOKEN=", botToken)
		os.Exit(1)
	}
	log.Printf("Переменная окружения загружена %s", botToken)

	bot, err := telego.NewBot(botToken, telego.WithDefaultDebugLogger())
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	botUser, err := bot.GetMe(ctx)
	if err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Printf("Bot user: %+v\n", botUser)
	updates, _ := bot.UpdatesViaLongPolling(ctx, nil)
	botHandler, _ := th.NewBotHandler(bot, updates)
	// endregion

	// region HelloWorld handler
	botHandler.Handle(func(ctx *th.Context, update telego.Update) error {
		// Send message
		_, _ = bot.SendMessage(ctx, tu.Messagef(
			tu.ID(update.Message.Chat.ID),
			"Hello %s!", update.Message.From.FirstName,
		))
		return nil
	}, th.CommandEqual("greeting"))
	// endregion
	defer func() { _ = botHandler.Stop() }()
	_ = botHandler.Start()
}
