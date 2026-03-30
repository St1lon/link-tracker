package main

import (
	"fmt"
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/controller"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/adapter/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/adapter/telegram"
	botgrpc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/grpc"
	botv1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/botv1"
	"google.golang.org/grpc"
)

func mainGRPC() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("запуск бота в gRPC-режиме")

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

	scrapperService, err := botgrpc.NewScrapperGrpcClient(cfg.ScrapperGrpcAddr)
	if err != nil {
		log.Fatal("ошибка создания gRPC-клиента Scrapper:", err)
	}
	logger.Info("gRPC-клиент Scrapper создан", slog.String("addr", cfg.ScrapperGrpcAddr))

	botUseCase := usecase.NewBotUseCase(botAdapter, scrapperService)
	telegramController := controller.NewTelegramController(botUseCase, logger)

	grpcAddr := fmt.Sprintf(":%s", cfg.GrpcPort)
	grpcLn, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatal("ошибка запуска gRPC-сервера Bot:", err)
	}
	grpcSrv := grpc.NewServer()
	botv1.RegisterBotServiceServer(grpcSrv, botgrpc.NewBotGrpcServer(botAdapter, logger))
	go func() {
		logger.Info("bot gRPC-сервер запущен", slog.String("addr", grpcAddr))
		if err := grpcSrv.Serve(grpcLn); err != nil {
			logger.Error("ошибка gRPC-сервера Bot", slog.String("err", err.Error()))
		}
	}()

	go func() {
		logger.Info("запуск Telegram polling")
		updates := botAdapter.GetUpdates()
		for update := range updates {
			telegramController.HandleUpdate(update)
		}
	}()

	logger.Info("бот готов к работе")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("завершение работы бота (gRPC)...")
	grpcSrv.GracefulStop()
}
