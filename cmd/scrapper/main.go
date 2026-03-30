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
	"github.com/joho/godotenv"
	appport "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase"
	scrapperconfig "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/adapter/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/controller"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/checker"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/client"
	infragrpc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/grpc"
	repository_chat "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/chat"
	repository_link "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/link"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/scheduler"
	scrapperv1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
	"google.golang.org/grpc"
)

func main() {
	_ = godotenv.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("запуск scrapper-сервиса")

	cfg, err := scrapperconfig.Load()
	if err != nil {
		log.Fatal("ошибка загрузки конфигурации:", err)
	}
	if cfg.GithubToken == "" {
		logger.Warn("GITHUB_TOKEN не установлен — лимиты GitHub API ограничены (60 req/h)")
	}

	linkRepo := repository_link.NewMemoryLinkRepository()
	chatRepo := repository_chat.NewMemoryChatRepository()

	var botClient appport.BotNotifier
	if cfg.CommunicationMode == "grpc" {
		grpcBotClient, err := infragrpc.NewBotGrpcClient(cfg.BotGrpcAddr, logger)
		if err != nil {
			log.Fatal("ошибка создания gRPC-клиента Bot:", err)
		}
		botClient = grpcBotClient
		logger.Info("режим общения с Bot: gRPC", slog.String("bot_grpc_addr", cfg.BotGrpcAddr))
	} else {
		botClient = client.NewBotClient(cfg.BotURL, logger)
		logger.Info("режим общения с Bot: HTTP", slog.String("bot_url", cfg.BotURL))
	}

	uc := usecase.NewScrapperUseCase(linkRepo, chatRepo, botClient, logger)

	handler := api.NewScrapperHandler(uc, logger)

	githubChecker := checker.NewGithubChecker(cfg.GithubToken, logger)
	stackoverflowChecker := checker.NewStackOverflowChecker(cfg.StackOverflowAPIKey, logger)

	sched, err := scheduler.NewLinkScheduler(linkRepo, botClient, []scheduler.LinkChecker{githubChecker, stackoverflowChecker}, logger)
	if err != nil {
		log.Fatal("ошибка создания планировщика:", err)
	}

	interval, err := time.ParseDuration(cfg.SchedulerInterval)
	if err != nil {
		logger.Warn("неверный формат SCHEDULER_INTERVAL, используем 1m",
			slog.String("value", cfg.SchedulerInterval))
		interval = time.Minute
	}

	if err := sched.Start(interval); err != nil {
		log.Fatal("ошибка запуска планировщика:", err)
	}
	defer sched.Stop()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	handler.RegisterRoutes(r)

	if cfg.CommunicationMode == "grpc" {
		grpcAddr := ":" + cfg.GrpcPort
		grpcLn, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			log.Fatal("ошибка запуска gRPC-сервера Scrapper:", err)
		}
		grpcSrv := grpc.NewServer()
		scrapperv1.RegisterScrapperServiceServer(grpcSrv, infragrpc.NewScrapperGrpcServer(uc, logger))
		go func() {
			logger.Info("scrapper gRPC-сервер запущен", slog.String("addr", grpcAddr))
			if err := grpcSrv.Serve(grpcLn); err != nil {
				logger.Error("ошибка gRPC-сервера", slog.String("err", err.Error()))
			}
		}()
		defer grpcSrv.GracefulStop()
	}

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	addr := fmt.Sprintf(":%s", cfg.Port)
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
	logger.Info("scrapper HTTP-сервер запущен", slog.String("addr", addr))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Fatal("ошибка HTTP-сервера:", err)
		}
	}()

	<-quit
	logger.Info("завершение работы scrapper...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("ошибка graceful shutdown", slog.String("error", err.Error()))
	}

	logger.Info("scrapper остановлен")
}
