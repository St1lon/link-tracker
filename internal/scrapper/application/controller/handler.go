package delivery

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	registerchat "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/chat/register"
	unregisterchat "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/chat/unregister"
	addlink "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/add"
	getlinks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/get"
	removelink "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/remove"
	createsubtag "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/create"
	deletesubtag "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/delete"
	listsubtag "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/listing"
	updatesubtag "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/update"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/httpx"
)

type ScrapperHandler struct {
	registerChatUC   *registerchat.Usecase
	unregisterChatUC *unregisterchat.Usecase
	addLinkUC        *addlink.Usecase
	removeLinkUC     *removelink.Usecase
	getLinksUC       *getlinks.Usecase
	listSubTagUC     *listsubtag.Usecase
	createSubTagUC   *createsubtag.Usecase
	updateSubTagUC   *updatesubtag.Usecase
	deleteSubTagUC   *deletesubtag.Usecase
	logger           *slog.Logger
}

func NewScrapperHandler(
	registerChatUC *registerchat.Usecase,
	unregisterChatUC *unregisterchat.Usecase,
	addLinkUC *addlink.Usecase,
	removeLinkUC *removelink.Usecase,
	getLinksUC *getlinks.Usecase,
	listSubTagUC *listsubtag.Usecase,
	createSubTagUC *createsubtag.Usecase,
	updateSubTagUC *updatesubtag.Usecase,
	deleteSubTagUC *deletesubtag.Usecase,
	logger *slog.Logger,
) *ScrapperHandler {
	return &ScrapperHandler{
		registerChatUC:   registerChatUC,
		unregisterChatUC: unregisterChatUC,
		addLinkUC:        addLinkUC,
		removeLinkUC:     removeLinkUC,
		getLinksUC:       getLinksUC,
		listSubTagUC:     listSubTagUC,
		createSubTagUC:   createSubTagUC,
		updateSubTagUC:   updateSubTagUC,
		deleteSubTagUC:   deleteSubTagUC,
		logger:           logger,
	}
}

func (h *ScrapperHandler) RegisterRoutes(r chi.Router) {
	r.Post("/tg-chat/{id}", h.RegisterChat)
	r.Delete("/tg-chat/{id}", h.UnregisterChat)
	r.Get("/links", h.GetLinks)
	r.Post("/links", h.AddLink)
	r.Delete("/links", h.RemoveLink)
	r.Get("/subscription-tags", h.ListSubscriptionTags)
	r.Post("/subscription-tags", h.CreateSubscriptionTag)
	r.Patch("/subscription-tags", h.UpdateSubscriptionTag)
	r.Delete("/subscription-tags", h.DeleteSubscriptionTag)
}

func (h *ScrapperHandler) RegisterChat(w http.ResponseWriter, r *http.Request) {
	chatID, err := parseChatIDFromPath(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), "INVALID_CHAT_ID")
		return
	}
	err = h.registerChatUC.Execute(r.Context(), &registerchat.Request{ChatID: chatID})
	if err != nil {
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
	err = h.unregisterChatUC.Execute(r.Context(), &unregisterchat.Request{ChatID: chatID})
	if err != nil {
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

	links, err := h.getLinksUC.Execute(r.Context(), &getlinks.Request{ChatID: chatID})
	if err != nil {
		switch {
		case errors.Is(err, pkgerror.ErrChatNotFound):
			h.sendError(w, http.StatusNotFound, err.Error(), "CHAT_NOT_FOUND")
		default:
			h.sendError(w, http.StatusInternalServerError, err.Error(), "GET_LINKS_FAILED")
		}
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
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid JSON", "INVALID_JSON")
		return
	}
	defer func() { _ = r.Body.Close() }()
	if req.URL == "" {
		h.sendError(w, http.StatusBadRequest, "url is required", "MISSING_URL")
		return
	}
	link, err := h.addLinkUC.Execute(r.Context(), &addlink.Request{ChatID: chatID, RawURL: req.URL, Labels: req.Tags})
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

func (h *ScrapperHandler) ListSubscriptionTags(w http.ResponseWriter, r *http.Request) {
	chatID, err := parseChatIDFromHeader(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), "INVALID_CHAT_ID")
		return
	}
	rawURL := r.URL.Query().Get("url")
	if rawURL == "" {
		h.sendError(w, http.StatusBadRequest, "url query parameter is required", "MISSING_URL")
		return
	}
	tags, err := h.listSubTagUC.Execute(r.Context(), &listsubtag.Request{ChatID: chatID, RawURL: rawURL})
	if err != nil {
		switch {
		case errors.Is(err, pkgerror.ErrChatNotFound):
			h.sendError(w, http.StatusNotFound, err.Error(), "CHAT_NOT_FOUND")
		default:
			h.sendError(w, http.StatusBadRequest, err.Error(), "LIST_TAGS_FAILED")
		}
		return
	}
	resp := ListSubscriptionTagsResponse{Tags: make([]SubscriptionTagResponse, 0, len(tags))}
	for _, t := range tags {
		resp.Tags = append(resp.Tags, SubscriptionTagResponse{ID: t.ID, Name: t.Name, Kind: t.Kind})
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *ScrapperHandler) CreateSubscriptionTag(w http.ResponseWriter, r *http.Request) {
	chatID, err := parseChatIDFromHeader(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), "INVALID_CHAT_ID")
		return
	}
	var req CreateSubscriptionTagRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		h.sendError(w, http.StatusBadRequest, "invalid JSON", "INVALID_JSON")
		return
	}
	defer func() { _ = r.Body.Close() }()
	if req.URL == "" || req.Name == "" || req.Kind == "" {
		h.sendError(w, http.StatusBadRequest, "url, name and kind are required", "MISSING_FIELDS")
		return
	}
	executeRequest := &createsubtag.Request{
		ChatID: chatID,
		RawURL: req.URL,
		Name:   req.Name,
		Kind:   req.Kind,
	}
	err = h.createSubTagUC.Execute(r.Context(), executeRequest)
	if err != nil {
		h.handleSubTagError(w, err, "CREATE_TAG_FAILED")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ScrapperHandler) UpdateSubscriptionTag(w http.ResponseWriter, r *http.Request) {
	chatID, err := parseChatIDFromHeader(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), "INVALID_CHAT_ID")
		return
	}
	var req UpdateSubscriptionTagRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid JSON", "INVALID_JSON")
		return
	}
	defer func() { _ = r.Body.Close() }()
	if req.URL == "" || req.OldName == "" || req.NewName == "" || req.Kind == "" {
		h.sendError(w, http.StatusBadRequest, "url, old_name, new_name and kind are required", "MISSING_FIELDS")
		return
	}
	err = h.updateSubTagUC.Execute(r.Context(), &updatesubtag.Request{ChatID: chatID, RawURL: req.URL, OldName: req.OldName, NewName: req.NewName, Kind: req.Kind})
	if err != nil {
		h.handleSubTagError(w, err, "UPDATE_TAG_FAILED")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ScrapperHandler) DeleteSubscriptionTag(w http.ResponseWriter, r *http.Request) {
	id, err := parseChatIDFromHeader(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), "INVALID_CHAT_ID")
		return
	}
	var body DeleteSubscriptionTagRequest
	dec := json.NewDecoder(r.Body)
	err = dec.Decode(&body)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid JSON", "INVALID_JSON")
		return
	}
	defer func() {
		_ = r.Body.Close()
	}()
	if body.URL == "" || body.Name == "" || body.Kind == "" {
		h.sendError(w, http.StatusBadRequest, "url, name and kind are required", "MISSING_FIELDS")
		return
	}
	delReq := &deletesubtag.Request{
		ChatID: id,
		RawURL: body.URL,
		Name:   body.Name,
		Kind:   body.Kind,
	}
	execErr := h.deleteSubTagUC.Execute(r.Context(), delReq)
	if execErr != nil {
		h.handleSubTagError(w, execErr, "DELETE_TAG_FAILED")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ScrapperHandler) RemoveLink(w http.ResponseWriter, r *http.Request) {
	chatID, err := parseChatIDFromHeader(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), "INVALID_CHAT_ID")
		return
	}
	var req RemoveLinkRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid JSON", "INVALID_JSON")
		return
	}
	defer func() { _ = r.Body.Close() }()
	if req.URL == "" {
		h.sendError(w, http.StatusBadRequest, "url is required", "MISSING_URL")
		return
	}
	var link *domain.TrackedLink
	link, err = h.removeLinkUC.Execute(r.Context(), &removelink.Request{ChatID: chatID, RawURL: req.URL})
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

func parseChatIDFromPath(r *http.Request) (domain.ChatID, error) {
	raw := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("chat id must be an integer, got %q", raw)
	}
	return domain.ChatID(id), nil
}

func parseChatIDFromHeader(r *http.Request) (domain.ChatID, error) {
	raw := r.Header.Get("Tg-Chat-Id")
	if raw == "" {
		return 0, errors.New("Tg-Chat-Id header is required")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("Tg-Chat-Id must be an integer, got %q", raw)
	}
	return domain.ChatID(id), nil
}

func domainLinkToResponse(l *domain.TrackedLink) LinkResponse {
	return LinkResponse{
		ID:      l.ID,
		URL:     string(l.URL),
		Tags:    l.Tags,
		Filters: l.Filters,
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *ScrapperHandler) sendError(w http.ResponseWriter, status int, description, code string) {
	exceptionName := http.StatusText(status)
	exceptionMessage := fmt.Sprintf("HTTP %d: %s", status, description)

	h.logger.Error("API error",
		slog.Int("status", status),
		slog.String("code", code),
		slog.String("description", description),
		slog.Any("stacktrace", httpx.GetStackTrace()))

	writeJSON(w, status, ErrorResponse{
		Description:      description,
		Code:             code,
		ExceptionName:    &exceptionName,
		ExceptionMessage: &exceptionMessage,
	})
}

func (h *ScrapperHandler) handleSubTagError(w http.ResponseWriter, err error, defaultCode string) {
	switch {
	case errors.Is(err, pkgerror.ErrChatNotFound):
		h.sendError(w, http.StatusNotFound, err.Error(), "CHAT_NOT_FOUND")
	case errors.Is(err, pkgerror.ErrSubscriptionNotFound):
		h.sendError(w, http.StatusNotFound, err.Error(), "SUBSCRIPTION_NOT_FOUND")
	case errors.Is(err, pkgerror.ErrSubscriptionTagAlreadyExists):
		h.sendError(w, http.StatusConflict, err.Error(), "TAG_ALREADY_EXISTS")
	case errors.Is(err, pkgerror.ErrSubscriptionTagNotFound):
		h.sendError(w, http.StatusNotFound, err.Error(), "TAG_NOT_FOUND")
	case errors.Is(err, pkgerror.ErrSubscriptionTagInvalidKind):
		h.sendError(w, http.StatusBadRequest, err.Error(), "INVALID_KIND")
	default:
		h.sendError(w, http.StatusBadRequest, err.Error(), defaultCode)
	}
}
