package controller

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/httputil"
)

type BotHandler struct {
	telegramBot domain.MessageSender
	logger      *slog.Logger
}

func NewBotHandler(bot domain.MessageSender, logger *slog.Logger) *BotHandler {
	return &BotHandler{
		telegramBot: bot,
		logger:      logger,
	}
}

func (h *BotHandler) HandleUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	var update LinkUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		h.logger.Error("ошибка декодирования JSON", slog.String("error", err.Error()))
		h.sendError(w, http.StatusBadRequest, "Invalid JSON format", "INVALID_JSON")
		return
	}
	defer r.Body.Close()

	if update.URL == "" {
		h.sendError(w, http.StatusBadRequest, "URL is required", "MISSING_URL")
		return
	}

	if len(update.TgChatIds) == 0 {
		h.sendError(w, http.StatusBadRequest, "At least one chat ID is required", "MISSING_CHAT_IDS")
		return
	}

	message := h.formatUpdateMessage(update)

	successCount := 0
	failedChats := []int64{}

	for _, chatID := range update.TgChatIds {
		err := h.telegramBot.Send(chatID, message)
		if err != nil {
			h.logger.Warn("не удалось отправить уведомление",
				slog.Int64("chat_id", chatID),
				slog.String("error", err.Error()))
			failedChats = append(failedChats, chatID)
		} else {
			successCount++
		}
	}

	if successCount == 0 {
		h.sendError(w, http.StatusInternalServerError, "Failed to send notifications to all chats", "SEND_FAILED")
		return
	}

	h.logger.Info("обновление обработано",
		slog.Int("sent", successCount),
		slog.Int("failed", len(failedChats)),
		slog.String("url", update.URL))

	if len(failedChats) > 0 {
		response := map[string]interface{}{
			"status":       "partial_success",
			"sent":         successCount,
			"failed":       len(failedChats),
			"failed_chats": failedChats,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}

func (h *BotHandler) formatUpdateMessage(update LinkUpdate) string {
	message := "🔔 Обновление ссылки!\n\n"
	message += fmt.Sprintf("🔗 Ссылка: %s\n", update.URL)
	if update.Description != nil && *update.Description != "" {
		message += fmt.Sprintf("📝 %s\n", *update.Description)
	}

	if update.ID != nil {
		message += fmt.Sprintf("\n#link_%d", *update.ID)
	}

	return message
}

func (h *BotHandler) sendError(w http.ResponseWriter, status int, description, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	exceptionName := http.StatusText(status)
	exceptionMessage := fmt.Sprintf("HTTP %d: %s", status, description)

	h.logger.Error("API error",
		slog.Int("status", status),
		slog.String("code", code),
		slog.String("description", description),
		slog.Any("stacktrace", httputil.GetStackTrace()))

	errorResp := ApiErrorResponse{
		Description:      description,
		Code:             code,
		ExceptionName:    &exceptionName,
		ExceptionMessage: &exceptionMessage,
	}

	json.NewEncoder(w).Encode(errorResp)
}

