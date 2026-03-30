package config

import (
	"os"
)

type Config struct {
	BotURL              string
	GithubToken         string
	StackOverflowAPIKey string
	Port                string
	SchedulerInterval   string
	// Режим взаимодействия с Bot: "http" (по умолчанию) или "grpc".
	CommunicationMode string
	// Порт gRPC-сервера Scrapper (используется, если CommunicationMode=grpc).
	GrpcPort string
	// Адрес gRPC-сервера Bot (используется, если CommunicationMode=grpc).
	BotGrpcAddr string
}

func Load() (*Config, error) {
	botURL := os.Getenv("BOT_URL")
	if botURL == "" {
		botURL = "http://localhost:8080"
	}

	port := os.Getenv("SCRAPPER_PORT")
	if port == "" {
		port = "8081"
	}

	interval := os.Getenv("SCHEDULER_INTERVAL")
	if interval == "" {
		interval = "1m"
	}

	communicationMode := os.Getenv("COMMUNICATION_MODE")
	if communicationMode == "" {
		communicationMode = "http"
	}

	grpcPort := os.Getenv("SCRAPPER_GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "9091"
	}

	botGrpcAddr := os.Getenv("BOT_GRPC_ADDR")
	if botGrpcAddr == "" {
		botGrpcAddr = "localhost:9090"
	}

	githubToken := os.Getenv("GITHUB_TOKEN")
	stackOverFlowAPIKey := os.Getenv("STACKOVERFLOW_API_KEY")

	return &Config{
		BotURL:              botURL,
		GithubToken:         githubToken,
		Port:                port,
		SchedulerInterval:   interval,
		StackOverflowAPIKey: stackOverFlowAPIKey,
		CommunicationMode:   communicationMode,
		GrpcPort:            grpcPort,
		BotGrpcAddr:         botGrpcAddr,
	}, nil
}
