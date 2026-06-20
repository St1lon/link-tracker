package config

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
)

const (
	defaultPageSize  = 100
	minPageSize      = 50
	maxPageSize      = 500
	defaultWorkers   = 10
	maxWorkers       = 64
	defaultMegaBatch = 1000
	minMegaBatch     = 100
	maxMegaBatch     = 5000

	defaultBotRetryAttempts          = 3
	defaultBotCBFailureThreshold     = 50
	defaultRateLimitRPS              = 100.0
	defaultRateLimitBurst            = 200
	defaultCheckerRetryAttempts      = 3
	defaultCheckerCBFailureThreshold = 50
)

type Config struct {
	BotURL               string
	GithubToken          string
	StackOverflowAPIKey  string
	Port                 string
	MetricsPort          string
	PushgatewayURL       string
	SchedulerInterval    string
	EventTransport       string
	KafkaBrokers         string
	KafkaTopicUpdates    string
	KafkaTopicFailures   string
	KafkaTopicRawUpdates string // KAFKA_TOPIC_RAW_UPDATES — when set, scrapper routes updates through AI Agent
	SchemaRegistryURL    string
	// Режим взаимодействия с Bot: "http" (по умолчанию) или "grpc".
	CommunicationMode string
	// Порт gRPC-сервера Scrapper (используется, если CommunicationMode=grpc).
	GrpcPort string
	// Адрес gRPC-сервера Bot (используется, если CommunicationMode=grpc).
	BotGrpcAddr string
	DBDSN       string
	AccessType  string
	// SchedulerLinkPageSize — сколько ссылок за один запрос к БД в цикле планировщика (50–500).
	SchedulerLinkPageSize int
	// SchedulerLinkWorkers — параллельные проверки ссылок внутри одной страницы (≥1).
	SchedulerLinkWorkers int
	// SchedulerMegaBatchSize — сколько ссылок накапливаем из БД перед параллельной обработкой (размер батча).
	SchedulerMegaBatchSize int
	ValkeyTTL              string
	// ValkeyAddrs — адреса Valkey/Redis (через запятую), для go-redis Universal (один узел или кластер).
	ValkeyAddrs string
	// ValkeyPassword — пароль; для compose обычно совпадает с VALKEY_PASSWORD / REDIS_PASSWORD в .env.
	ValkeyPassword string

	// Bot HTTP resilience.
	BotTimeout              string
	BotRetryAttempts        int
	BotRetryBackoff         string
	BotRetryBackoffStrategy string
	BotRetryCodes           []int
	BotCBFailureThreshold   int
	BotCBWaitDuration       string
	BotCBInterval           string

	// Rate limiting.
	RateLimitRPS             float64
	RateLimitBurst           int
	RateLimitIPTTL           string
	RateLimitCleanupInterval string

	// Checker HTTP resilience (общие для GitHub и StackOverflow).
	CheckerHTTPTimeout          string
	CheckerRetryAttempts        int
	CheckerRetryBackoff         string
	CheckerRetryBackoffStrategy string
	CheckerRetryCodes           []int
	CheckerCBFailureThreshold   int
	CheckerCBWaitDuration       string
	CheckerCBInterval           string
}

type fileValkeySection struct {
	Addrs    []string `json:"addrs"`
	Password string   `json:"password"`
	CacheTTL string   `json:"cache_ttl"`
}

type scrapperFileConfig struct {
	Valkey *fileValkeySection `json:"valkey"`
}

func loadValkeyFromConfigFile() (addrs, password, ttl string) {
	path := strings.TrimSpace(os.Getenv("SCRAPPER_CONFIG_FILE"))
	if path == "" {
		path = "configs/scrapper.json"
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", "", ""
	}
	var fc scrapperFileConfig
	if unmarshalErr := json.Unmarshal(b, &fc); unmarshalErr != nil || fc.Valkey == nil {
		return "", "", ""
	}
	v := fc.Valkey
	if len(v.Addrs) > 0 {
		addrs = strings.Join(v.Addrs, ",")
	}
	return addrs, v.Password, strings.TrimSpace(v.CacheTTL)
}

func getEnvWithDefault(key, defaultValue string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}
	return val
}

func getEnvIntWithDefault(key string, defaultValue int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return defaultValue
	}
	return n
}

func getEnvFloatWithDefault(key string, defaultValue float64) float64 {
	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}
	f, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return defaultValue
	}
	return f
}

func parseCodes(envVal string, defaultCodes []int) []int {
	if envVal == "" {
		return defaultCodes
	}
	var codes []int
	for _, s := range strings.Split(envVal, ",") {
		if code, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
			codes = append(codes, code)
		}
	}
	if len(codes) == 0 {
		return defaultCodes
	}
	return codes
}

func loadValkeyConfig(fileAddrs, filePwd, fileTTL string) (string, string, string) {
	valkeyAddrs := strings.TrimSpace(os.Getenv("REDIS_ADDRS"))
	if valkeyAddrs == "" {
		valkeyAddrs = strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	}
	if valkeyAddrs == "" {
		valkeyAddrs = strings.TrimSpace(fileAddrs)
	}
	if valkeyAddrs == "" {
		valkeyAddrs = "127.0.0.1:6379"
	}

	valkeyPassword := strings.TrimSpace(os.Getenv("REDIS_PASSWORD"))
	if valkeyPassword == "" {
		valkeyPassword = strings.TrimSpace(os.Getenv("PASSWORD"))
	}
	if valkeyPassword == "" {
		valkeyPassword = strings.TrimSpace(filePwd)
	}

	valkeyTTL := strings.TrimSpace(os.Getenv("VALKEY_CACHE_TTL"))
	if valkeyTTL == "" {
		valkeyTTL = strings.TrimSpace(fileTTL)
	}
	if valkeyTTL == "" {
		valkeyTTL = "60s"
	}
	return valkeyAddrs, valkeyPassword, valkeyTTL
}

func (c *Config) populateBotConfig() {
	c.BotTimeout = getEnvWithDefault("BOT_HTTP_TIMEOUT", "5s")
	c.BotRetryAttempts = getEnvIntWithDefault("BOT_RETRY_ATTEMPTS", defaultBotRetryAttempts)
	c.BotRetryBackoff = getEnvWithDefault("BOT_RETRY_BACKOFF", "1s")
	c.BotRetryBackoffStrategy = strings.ToLower(getEnvWithDefault("BOT_RETRY_BACKOFF_STRATEGY", "constant"))
	c.BotRetryCodes = parseCodes(os.Getenv("BOT_RETRY_CODES"), []int{502, 503, 504})
	c.BotCBFailureThreshold = getEnvIntWithDefault("BOT_CB_FAILURE_THRESHOLD", defaultBotCBFailureThreshold)
	c.BotCBInterval = getEnvWithDefault("BOT_CB_INTERVAL", "10s")
	c.BotCBWaitDuration = getEnvWithDefault("BOT_CB_WAIT_DURATION", "30s")
}

func (c *Config) populateRateLimiterConfig() {
	c.RateLimitRPS = getEnvFloatWithDefault("RATE_LIMIT_RPS", defaultRateLimitRPS)
	c.RateLimitBurst = getEnvIntWithDefault("RATE_LIMIT_BURST", defaultRateLimitBurst)
	c.RateLimitIPTTL = getEnvWithDefault("RATE_LIMIT_IP_TTL", "5m")
	c.RateLimitCleanupInterval = getEnvWithDefault("RATE_LIMIT_CLEANUP_INTERVAL", "2m")
}

func (c *Config) populateCheckerConfig() {
	c.CheckerHTTPTimeout = getEnvWithDefault("CHECKER_HTTP_TIMEOUT", "10s")
	c.CheckerRetryAttempts = getEnvIntWithDefault("CHECKER_RETRY_ATTEMPTS", defaultCheckerRetryAttempts)
	c.CheckerRetryBackoff = getEnvWithDefault("CHECKER_RETRY_BACKOFF", "1s")
	c.CheckerRetryBackoffStrategy = strings.ToLower(getEnvWithDefault("CHECKER_RETRY_BACKOFF_STRATEGY", "constant"))
	c.CheckerRetryCodes = parseCodes(os.Getenv("CHECKER_RETRY_CODES"), []int{429, 500, 502, 503, 504})
	c.CheckerCBFailureThreshold = getEnvIntWithDefault("CHECKER_CB_FAILURE_THRESHOLD", defaultCheckerCBFailureThreshold)
	c.CheckerCBInterval = getEnvWithDefault("CHECKER_CB_INTERVAL", "10s")
	c.CheckerCBWaitDuration = getEnvWithDefault("CHECKER_CB_WAIT_DURATION", "30s")
}

func Load() (*Config, error) {
	botURL := getEnvWithDefault("BOT_URL", "http://localhost:8080")
	dbDSN := getEnvWithDefault("DB_DSN", "postgres://linktracker:linktracker@localhost:5432/linktracker?sslmode=disable")
	accessType := getEnvWithDefault("ACCESS_TYPE", "SQL")
	port := getEnvWithDefault("SCRAPPER_PORT", "8081")
	metricsPort := getEnvWithDefault("SCRAPPER_METRICS_PORT", "8012")
	pushgatewayURL := strings.TrimSpace(os.Getenv("PROMETHEUS_PUSHGATEWAY_URL"))
	interval := getEnvWithDefault("SCHEDULER_INTERVAL", "1m")
	communicationMode := getEnvWithDefault("COMMUNICATION_MODE", "http")
	eventTransport := getEnvWithDefault("EVENT_TRANSPORT", "kafka")
	kafkaBrokers := getEnvWithDefault("KAFKA_BROKERS", "127.0.0.1:9095")
	kafkaTopicUpdates := getEnvWithDefault("KAFKA_TOPIC_UPDATES", "linktracker.updates.v1")
	kafkaTopicFailures := getEnvWithDefault("KAFKA_TOPIC_FAILURES", "linktracker.updates.dlq.v1")
	kafkaTopicRawUpdates := strings.TrimSpace(os.Getenv("KAFKA_TOPIC_RAW_UPDATES"))
	schemaRegistryURL := getEnvWithDefault("SCHEMA_REGISTRY_URL", "http://127.0.0.1:8088")
	grpcPort := getEnvWithDefault("SCRAPPER_GRPC_PORT", "9091")
	botGrpcAddr := getEnvWithDefault("BOT_GRPC_ADDR", "localhost:9090")
	githubToken := os.Getenv("GITHUB_TOKEN")
	stackOverFlowAPIKey := os.Getenv("STACKOVERFLOW_API_KEY")

	pageSize := getEnvIntWithDefault("SCHEDULER_LINK_PAGE_SIZE", defaultPageSize)
	switch {
	case pageSize < minPageSize:
		pageSize = minPageSize
	case pageSize > maxPageSize:
		pageSize = maxPageSize
	}

	workers := getEnvIntWithDefault("SCHEDULER_LINK_WORKERS", defaultWorkers)
	if workers > maxWorkers {
		workers = maxWorkers
	}

	megaBatch := getEnvIntWithDefault("SCHEDULER_MEGA_BATCH_SIZE", defaultMegaBatch)
	switch {
	case megaBatch < minMegaBatch:
		megaBatch = minMegaBatch
	case megaBatch > maxMegaBatch:
		megaBatch = maxMegaBatch
	}

	fileAddrs, filePwd, fileTTL := loadValkeyFromConfigFile()
	valkeyAddrs, valkeyPassword, valkeyTTL := loadValkeyConfig(fileAddrs, filePwd, fileTTL)

	c := &Config{
		BotURL:                 botURL,
		GithubToken:            githubToken,
		Port:                   port,
		MetricsPort:            metricsPort,
		PushgatewayURL:         pushgatewayURL,
		SchedulerInterval:      interval,
		EventTransport:         eventTransport,
		KafkaBrokers:           kafkaBrokers,
		KafkaTopicUpdates:      kafkaTopicUpdates,
		KafkaTopicFailures:     kafkaTopicFailures,
		KafkaTopicRawUpdates:   kafkaTopicRawUpdates,
		SchemaRegistryURL:      schemaRegistryURL,
		StackOverflowAPIKey:    stackOverFlowAPIKey,
		CommunicationMode:      communicationMode,
		GrpcPort:               grpcPort,
		BotGrpcAddr:            botGrpcAddr,
		DBDSN:                  dbDSN,
		AccessType:             accessType,
		SchedulerLinkPageSize:  pageSize,
		SchedulerLinkWorkers:   workers,
		SchedulerMegaBatchSize: megaBatch,
		ValkeyTTL:              valkeyTTL,
		ValkeyAddrs:            valkeyAddrs,
		ValkeyPassword:         valkeyPassword,
	}

	c.populateBotConfig()
	c.populateRateLimiterConfig()
	c.populateCheckerConfig()

	return c, nil
}
