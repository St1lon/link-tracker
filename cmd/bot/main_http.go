package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/controller"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/adapter/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/adapter/telegram"
	infraclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/client"
)

func mainHTTP() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("запуск бота в HTTP-режиме")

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

	botHandler := controller.NewBotHandler(botAdapter, logger)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Post("/updates", botHandler.HandleUpdate)
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, err = w.Write([]byte("OK"))
		if err != nil {
			logger.Error("ошибка записи ответа на /health", slog.String("error", err.Error()))
		}
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("HTTP сервер запущен", slog.String("port", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("ошибка HTTP сервера", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()
	go func() {
		logger.Info("запуск Telegram polling")
		updates := botAdapter.GetUpdates()
		for update := range updates {
			update := update
			go telegramController.HandleUpdate(update)
		}
	}()

	logger.Info("бот готов к работе", slog.String("scrapper_url", cfg.ScrapperURL))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("завершение работы бота...")
	func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := srv.Shutdown(ctx)
		if err != nil {
			logger.Error("ошибка при завершении работы HTTP сервера", slog.String("error", err.Error()))
		}
	}()
}
