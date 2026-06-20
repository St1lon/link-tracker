package linklist

import (
	"strconv"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

// Key — ключ кеша списка ссылок: значение заголовка Tg-Chat-Id (как в ДЗ).
func Key(chatID domain.ChatID) string {
	return strconv.FormatInt(int64(chatID), 10)
}
