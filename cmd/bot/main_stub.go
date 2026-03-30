package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/controller"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/adapter/telegram"
	botgrpc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/grpc"
	botv1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/botv1"
	"google.golang.org/grpc"
)

func mainStub() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("запуск бота в stub-режиме (без Telegram)")

	port := os.Getenv("BOT_HTTP_PORT")
	if port == "" {
		port = "8080"
	}

	communicationMode := os.Getenv("COMMUNICATION_MODE")
	if communicationMode == "" {
		communicationMode = "http"
	}

	sender := &telegram.NullMessageSender{}
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	if communicationMode == "grpc" {
		grpcPort := os.Getenv("BOT_GRPC_PORT")
		if grpcPort == "" {
			grpcPort = "9090"
		}
		grpcAddr := fmt.Sprintf(":%s", grpcPort)
		grpcLn, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			log.Fatal("ошибка запуска gRPC-сервера Bot stub:", err)
		}
		grpcSrv := grpc.NewServer()
		botv1.RegisterBotServiceServer(grpcSrv, botgrpc.NewBotGrpcServer(sender, logger))
		go func() {
			logger.Info("bot stub gRPC-сервер запущен", slog.String("addr", grpcAddr))
			if err := grpcSrv.Serve(grpcLn); err != nil {
				logger.Error("ошибка gRPC-сервера Bot stub", slog.String("err", err.Error()))
			}
		}()
		<-quit
		logger.Info("завершение работы bot stub gRPC...")
		grpcSrv.GracefulStop()
		return
	}

	botHandler := controller.NewBotHandler(sender, logger)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Post("/updates", botHandler.HandleUpdate)
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	addr := fmt.Sprintf(":%s", port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal("ошибка запуска HTTP-сервера:", err)
	}
	logger.Info("bot stub HTTP-сервер запущен", slog.String("addr", addr))

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Fatal("ошибка HTTP-сервера:", err)
		}
	}()

	<-quit
	logger.Info("завершение работы bot stub...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = srv.Shutdown(ctx)
	if err != nil {
		logger.Error("ошибка при завершении работы bot stub", slog.String("error", err.Error()))
	}
}
