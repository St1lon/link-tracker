package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/controller"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/adapter/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/adapter/telegram"
	infraclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/client"
)

func main() {
	_ = godotenv.Load()
	mode := os.Getenv("BOT_MODE")
	switch mode {
	case "http":
		mainHTTP()
		return
	case "stub":
		mainStub()
		return
	case "grpc":
		mainGRPC()
		return
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("запуск бота")

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("ошибка загрузки конфигурации:", err)
	}

	botAdapter, err := telegram.NewBotAdapter(cfg.TelegramToken, logger)
	if err != nil {
		log.Fatal("ошибка инициализации бота:", err)
	}

	if err := botAdapter.RegisterAllCommands(); err != nil {
		logger.Warn("не удалось зарегистрировать команды",
			slog.String("error", err.Error()))
	}

	scrapperService := infraclient.NewScrapperClient(cfg.ScrapperURL, logger)
	botUseCase := usecase.NewBotUseCase(botAdapter, scrapperService)
	telegramController := controller.NewTelegramController(botUseCase, logger)

	logger.Info("бот готов к работе", slog.String("scrapper_url", cfg.ScrapperURL))

	updates := botAdapter.GetUpdates()
	for update := range updates {
		telegramController.HandleUpdate(update)
	}
}
