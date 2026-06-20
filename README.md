## Архитектура

Проект состоит из двух сервисов:

- **Bot**  Telegram-бот, принимает команды пользователя и отображает уведомления
- **Scrapper**  периодически проверяет зарегистрированные ссылки и уведомляет Bot об изменениях

Сервисы общаются между собой через **HTTP** или **gRPC** (настраивается через `COMMUNICATION_MODE`).


### Переменные окружения

Создайте файл `.env` в корне проекта (полный актуальный шаблон — **`.env.example`**):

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

# Kafka + Avro
KAFKA_BROKERS=127.0.0.1:9095,127.0.0.1:9096,127.0.0.1:9097
KAFKA_TOPIC_UPDATES=linktracker.updates.v1
KAFKA_TOPIC_FAILURES=linktracker.updates.dlq.v1
SCHEMA_REGISTRY_URL=http://127.0.0.1:8088

# API ключи (опционально)
GITHUB_TOKEN=your_github_token
STACKOVERFLOW_API_KEY=your_so_key

# Scrapper → PostgreSQL
# Предпочтительно 127.0.0.1 вместо localhost (избегает проблем с IPv6 ::1 на Windows)
DB_DSN=postgres://linktracker:linktracker@127.0.0.1:5432/linktracker?sslmode=disable
# Репозитории ссылок и тегов: SQL (pgx) или ORM (GORM)
ACCESS_TYPE=SQL
# Путь к SQL-миграциям от рабочей директории процесса (для scrapper)
MIGRATIONS_PATH=migrations
```

### PostgreSQL для локальной разработки

```bash
docker compose up -d postgres
```

Строка подключения по умолчанию совпадает с `DB_DSN` в примере выше (`linktracker` / `linktracker` / БД `linktracker`).

### HTTP API Scrapper: теги подписки (отдельно от `/links`)

Заголовок `Tg-Chat-Id` обязателен, как и для `/links`.

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/subscription-tags?url=...` | Список тегов/фильтров подписки |
| POST | `/subscription-tags` | Создать (`url`, `name`, `kind`: `tag` или `filter`) |
| PATCH | `/subscription-tags` | Переименовать (`url`, `old_name`, `new_name`, `kind`) |
| DELETE | `/subscription-tags` | Удалить (`url`, `name`, `kind`) |

### Сборка бинарников

```bash
go build -o bin/bot ./cmd/bot
go build -o bin/scrapper ./cmd/scrapper
```

## Тесты

```bash
# Юнит-тесты + интеграционные тесты репозиториев (tests/integration/repository_test.go, нужен Docker)
go test ./...

# Дополнительные e2e (тег integration)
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
| `/addtag` | Добавить теги
| `/deltag` | Добавить теги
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
