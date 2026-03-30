package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/httputil"
)

type ScrapperHandler struct {
	uc     *usecase.ScrapperUseCase
	logger *slog.Logger
}

func NewScrapperHandler(uc *usecase.ScrapperUseCase, logger *slog.Logger) *ScrapperHandler {
	return &ScrapperHandler{uc: uc, logger: logger}
}

func (h *ScrapperHandler) RegisterRoutes(r chi.Router) {
	r.Post("/tg-chat/{id}", h.RegisterChat)
	r.Delete("/tg-chat/{id}", h.UnregisterChat)
	r.Get("/links", h.GetLinks)
	r.Post("/links", h.AddLink)
	r.Delete("/links", h.RemoveLink)
}

func (h *ScrapperHandler) RegisterChat(w http.ResponseWriter, r *http.Request) {
	chatID, err := parseChatIDFromPath(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), "INVALID_CHAT_ID")
		return
	}
	if err := h.uc.RegisterChat(chatID); err != nil {
		h.sendError(w, http.StatusConflict, err.Error(), "CHAT_ALREADY_EXISTS")
		return
	}
	w.WriteHeader(http.StatusOK)
}
func (h *ScrapperHandler) UnregisterChat(w http.ResponseWriter, r *http.Request) {
	chatID, err := parseChatIDFromPath(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), "INVALID_CHAT_ID")
		return
	}
	if err := h.uc.UnregisterChat(chatID); err != nil {
		h.sendError(w, http.StatusNotFound, err.Error(), "CHAT_NOT_FOUND")
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *ScrapperHandler) GetLinks(w http.ResponseWriter, r *http.Request) {
	chatID, err := parseChatIDFromHeader(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), "INVALID_CHAT_ID")
		return
	}

	links, err := h.uc.GetLinks(chatID)
	if err != nil {
		h.sendError(w, http.StatusNotFound, err.Error(), "CHAT_NOT_FOUND")
		return
	}
	resp := ListLinksResponse{Links: make([]LinkResponse, 0, len(links))}
	for _, l := range links {
		resp.Links = append(resp.Links, domainLinkToResponse(l))
	}
	resp.Size = int32(len(resp.Links))
	writeJSON(w, http.StatusOK, resp)
}

func (h *ScrapperHandler) AddLink(w http.ResponseWriter, r *http.Request) {
	chatID, err := parseChatIDFromHeader(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), "INVALID_CHAT_ID")
		return
	}
	var req AddLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid JSON", "INVALID_JSON")
		return
	}
	defer r.Body.Close()
	if req.URL == "" {
		h.sendError(w, http.StatusBadRequest, "url is required", "MISSING_URL")
		return
	}
	link, err := h.uc.AddLink(chatID, req.URL, req.Tags)
	if err != nil {
		switch {
		case errors.Is(err, pkgerror.ErrChatNotFound):
			h.sendError(w, http.StatusNotFound, err.Error(), "CHAT_NOT_FOUND")
		case errors.Is(err, pkgerror.ErrAddLinkAlreadyExists):
			h.sendError(w, http.StatusConflict, err.Error(), "LINK_ALREADY_EXISTS")
		default:
			h.sendError(w, http.StatusBadRequest, err.Error(), "ADD_LINK_FAILED")
		}
		return
	}
	writeJSON(w, http.StatusOK, domainLinkToResponse(link))
}

func (h *ScrapperHandler) RemoveLink(w http.ResponseWriter, r *http.Request) {
	chatID, err := parseChatIDFromHeader(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), "INVALID_CHAT_ID")
		return
	}
	var req RemoveLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid JSON", "INVALID_JSON")
		return
	}
	defer r.Body.Close()
	if req.URL == "" {
		h.sendError(w, http.StatusBadRequest, "url is required", "MISSING_URL")
		return
	}
	link, err := h.uc.RemoveLink(chatID, req.URL)
	if err != nil {
		switch {
		case errors.Is(err, pkgerror.ErrChatNotFound),
			errors.Is(err, pkgerror.ErrLinkNotFound),
			errors.Is(err, pkgerror.ErrRemoveLinkDoesntExistOnChat):
			h.sendError(w, http.StatusNotFound, err.Error(), "LINK_NOT_FOUND")
		default:
			h.sendError(w, http.StatusBadRequest, err.Error(), "REMOVE_LINK_FAILED")
		}
		return
	}
	writeJSON(w, http.StatusOK, domainLinkToResponse(link))
}

func parseChatIDFromPath(r *http.Request) (domain.ChatId, error) {
	raw := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("chat id must be an integer, got %q", raw)
	}
	return domain.ChatId(id), nil
}

func parseChatIDFromHeader(r *http.Request) (domain.ChatId, error) {
	raw := r.Header.Get("Tg-Chat-Id")
	if raw == "" {
		return 0, fmt.Errorf("Tg-Chat-Id header is required")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("Tg-Chat-Id must be an integer, got %q", raw)
	}
	return domain.ChatId(id), nil
}

func domainLinkToResponse(l *domain.TrackedLink) LinkResponse {
	return LinkResponse{
		URL:     string(l.URL),
		Tags:    l.Tags,
		Filters: l.Filters,
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (h *ScrapperHandler) sendError(w http.ResponseWriter, status int, description, code string) {
	exceptionName := http.StatusText(status)
	exceptionMessage := fmt.Sprintf("HTTP %d: %s", status, description)

	h.logger.Error("API error",
		slog.Int("status", status),
		slog.String("code", code),
		slog.String("description", description),
		slog.Any("stacktrace", httputil.GetStackTrace()))

	writeJSON(w, status, ApiErrorResponse{
		Description:      description,
		Code:             code,
		ExceptionName:    &exceptionName,
		ExceptionMessage: &exceptionMessage,
	})
}
