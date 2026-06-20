package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"
	"go.uber.org/fx"

	agent "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent"
)

func main() {
	_ = godotenv.Load()

	app := fx.New(
		agent.Module,
	)

	if err := app.Start(context.Background()); err != nil {
		log.Fatal("ai-agent: start failed:", err)
	}

	<-app.Done()

	if err := app.Stop(context.Background()); err != nil {
		log.Fatal("ai-agent: stop failed:", err)
	}
}
