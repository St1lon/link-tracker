package config

import (
	"os"

	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
)

type Config struct {
	TelegramToken     string
	ScrapperURL       string
	Port              string
	CommunicationMode string
	ScrapperGrpcAddr  string
	GrpcPort          string
}

func Load() (*Config, error) {
	token := os.Getenv("APP_TELEGRAM_TOKEN")
	if token == "" {
		return nil, pkgerrors.New("Load", "APP_TELEGRAM_TOKEN не установлен")
	}

	scrapperURL := os.Getenv("SCRAPPER_URL")
	if scrapperURL == "" {
		scrapperURL = "http://localhost:8081"
	}

	port := os.Getenv("BOT_HTTP_PORT")
	if port == "" {
		port = "8080"
	}

	communicationMode := os.Getenv("COMMUNICATION_MODE")
	if communicationMode == "" {
		communicationMode = "http"
	}

	scrapperGrpcAddr := os.Getenv("SCRAPPER_GRPC_ADDR")
	if scrapperGrpcAddr == "" {
		scrapperGrpcAddr = "localhost:9091"
	}

	grpcPort := os.Getenv("BOT_GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "9090"
	}

	return &Config{
		TelegramToken:     token,
		ScrapperURL:       scrapperURL,
		Port:              port,
		CommunicationMode: communicationMode,
		ScrapperGrpcAddr:  scrapperGrpcAddr,
		GrpcPort:          grpcPort,
	}, nil
}
