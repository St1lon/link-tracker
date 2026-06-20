package controller

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

func (h *BotHandler) HandleCheckFailures(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	defer func() { _ = r.Body.Close() }()
	var report botapi.CheckFailuresReport
	if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
		h.logger.Error("failed to decode JSON (check-failures)", slog.String("error", err.Error()))
		h.sendError(w, http.StatusBadRequest, "Invalid JSON format", "INVALID_JSON")
		return
	}
	if report.TgChatID == 0 {
		h.sendError(w, http.StatusBadRequest, "tgChatID is required", "MISSING_CHAT_ID")
		return
	}
	if len(report.Failures) == 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		return
	}

	if err := h.notifier.NotifyFailures(r.Context(), report); err != nil {
		h.logger.Warn("failed to send check failure report",
			slog.Int64("chat_id", report.TgChatID),
			slog.String("error", err.Error()))
		h.sendError(w, http.StatusInternalServerError, "Failed to send failure report", "SEND_FAILED")
		return
	}

	h.logger.Info("check failure report sent",
		slog.Int64("chat_id", report.TgChatID),
		slog.Int("failures", len(report.Failures)))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
