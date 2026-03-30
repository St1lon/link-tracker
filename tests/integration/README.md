# Интеграционные (e2e) тесты — Link Tracker

Тесты поднимают реальные Docker-контейнеры через testcontainers и проверяют работу сервисов без моков.

---

## Требования

- Docker запущен и доступен (`docker info`)
- Go 1.24+
- Vendor-директория актуальна (`go mod vendor`)

---

## Запуск

```bash
# Все интеграционные тесты
go test -tags integration -v -timeout 15m ./tests/integration/...

# Один тест
go test -tags integration -v -timeout 15m -run TestScrapperAPI ./tests/integration/...

# Unit-тесты (без интеграционных)
go test ./...
```

> Первый запуск медленнее (~2–5 мин) из-за сборки Docker-образов.

### Docker Desktop (нестандартный сокет)

Если Docker использует нестандартный сокет (например, `~/.docker/desktop/docker.sock`), установите переменную:

```bash
export DOCKER_HOST=unix:///home/$USER/.docker/desktop/docker.sock
```

Либо пропишите в `.vscode/settings.json`:

```json
{
    "go.testTags": "integration",
    "go.testTimeout": "300s",
    "go.testEnvVars": {
        "DOCKER_HOST": "unix:///home/<user>/.docker/desktop/docker.sock"
    }
}
