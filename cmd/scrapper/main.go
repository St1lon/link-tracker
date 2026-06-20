package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"
	"go.uber.org/fx"

	infraapp "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure"
	infradb "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/db"
)

func main() {
	_ = godotenv.Load()

	app := fx.New(
		infrastructure.Module,
		infraapp.Module,

		fx.Provide(infradb.ProvideConfig),
		fx.Provide(infradb.ProvideLogger),
		fx.Invoke(infradb.ProvideMigrations),
	)

	if err := app.Start(context.Background()); err != nil {
		log.Fatal("application start failed:", err)
	}

	<-app.Done()

	if err := app.Stop(context.Background()); err != nil {
		log.Fatal("application stop failed:", err)
	}

}
