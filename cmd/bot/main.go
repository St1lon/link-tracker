package main

import (
	"log"

	"context"
	"os"

	"github.com/joho/godotenv"

	"go.uber.org/fx"

	botapp "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application"
	botinfra "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure"
)

func main() {
	_ = godotenv.Load()
	if os.Getenv("BOT_MODE") == "stub" {
		startStub()
		return
	}

	app := fx.New(
		botinfra.Module,
		botapp.Module,
	)

	if err := app.Start(context.Background()); err != nil {
		log.Fatal("application start failed:", err)
	}

	<-app.Done()

	if err := app.Stop(context.Background()); err != nil {
		log.Fatal("application stop failed:", err)
	}
}
