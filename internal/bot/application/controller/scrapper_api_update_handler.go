package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/httpx"
)

type NotificationUseCase interface {
	NotifyUpdate(ctx context.Context, update botapi.LinkUpdate) (*usecase.NotifyUpdateResult, error)
	NotifyFailures(ctx context.Context, report botapi.CheckFailuresReport) error
}

type BotHandler struct {
	notifier NotificationUseCase
	logger   *slog.Logger
}

func NewBotHandler(notifier NotificationUseCase, logger *slog.Logger) *BotHandler {
	return &BotHandler{
		notifier: notifier,
		logger:   logger,
	}
}

func (h *BotHandler) HandleUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	defer func() { _ = r.Body.Close() }()
	var update LinkUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		h.logger.Error("failed to decode JSON", slog.String("error", err.Error()))
		h.sendError(w, http.StatusBadRequest, "Invalid JSON format", "INVALID_JSON")
		return
	}

	if update.URL == "" {
		h.sendError(w, http.StatusBadRequest, "URL is required", "MISSING_URL")
		return
	}

	if len(update.TgChatIDs) == 0 {
		h.sendError(w, http.StatusBadRequest, "At least one chat ID is required", "MISSING_CHAT_IDS")
		return
	}

	result, err := h.notifier.NotifyUpdate(r.Context(), update)
	if err != nil {
		h.logger.Warn("failed to send notifications", slog.String("error", err.Error()))
		h.sendError(w, http.StatusInternalServerError, "Failed to send notifications", "SEND_FAILED")
		return
	}

	if result == nil {
		result = &usecase.NotifyUpdateResult{}
	}

	h.logger.Info("update processed",
		slog.Int("sent", result.SuccessCount),
		slog.Int("failed", len(result.FailedChats)),
		slog.String("url", update.URL))

	if len(result.FailedChats) > 0 {
		response := map[string]interface{}{
			"status":       "partial_success",
			"sent":         result.SuccessCount,
			"failed":       len(result.FailedChats),
			"failed_chats": result.FailedChats,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(response)
	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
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
		slog.Any("stacktrace", httpx.GetStackTrace()))

	errorResp := APIErrorResponse{
		Description:      description,
		Code:             code,
		ExceptionName:    &exceptionName,
		ExceptionMessage: &exceptionMessage,
	}

	_ = json.NewEncoder(w).Encode(errorResp)
}
