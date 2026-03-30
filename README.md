## Архитектура

Проект состоит из двух сервисов:

- **Bot**  Telegram-бот, принимает команды пользователя и отображает уведомления
- **Scrapper**  периодически проверяет зарегистрированные ссылки и уведомляет Bot об изменениях

Сервисы общаются между собой через **HTTP** или **gRPC** (настраивается через `COMMUNICATION_MODE`).


### Переменные окружения

Создайте файл `.env` в корне проекта:

```env
# Telegram
APP_TELEGRAM_TOKEN=your_token_here

# Bot
BOT_MODE=http           # http | grpc | stub
BOT_HTTP_PORT=8080

# Scrapper
SCRAPPER_PORT=8081
BOT_URL=http://127.0.0.1:8080
SCRAPPER_URL=http://127.0.0.1:8081
SCHEDULER_INTERVAL=60s

# Режим связи между сервисами
COMMUNICATION_MODE=http  # http | grpc

# gRPC (если COMMUNICATION_MODE=grpc)
SCRAPPER_GRPC_PORT=9090
BOT_GRPC_PORT=9091
SCRAPPER_GRPC_ADDR=127.0.0.1:9090
BOT_GRPC_ADDR=127.0.0.1:9091

# API ключи (опционально)
GITHUB_TOKEN=your_github_token
STACKOVERFLOW_API_KEY=your_so_key
```

### Сборка бинарников

```bash
go build -o bin/bot ./cmd/bot
go build -o bin/scrapper ./cmd/scrapper
```

## Тесты

```bash
# Юнит-тесты
go test ./...

# Интеграционные тесты (требуется Docker)
go test -tags integration -timeout 10m ./tests/integration/...
```

---

## Команды бота

| Команда | Описание |
|---------|----------|
| `/start` | Регистрация и приветствие |
| `/help` | Список команд |
| `/track` | Добавить ссылку для отслеживания |
| `/untrack` | Удалить ссылку |
| `/list` | Показать отслеживаемые ссылки |
| `/cancel` | Отменить текущее действие |

Поддерживаемые ресурсы: **GitHub** (репозитории, issues) и **StackOverflow** (вопросы).

---

## Стек технологий

- **Go 1.24**
- **go-chi/chi**  HTTP маршрутизатор
- **google.golang.org/grpc**  gRPC
- **go-tg-bot/tgbotapi**  Telegram Bot API
- **testify**  тесты
- **testcontainers-go**  интеграционные тесты
- **mockery**  генерация моков