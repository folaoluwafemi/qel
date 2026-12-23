package chat

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/folabuilds/qel/server/internal/platform/httpx"
	"github.com/folabuilds/qel/server/internal/platform/llm"
	"github.com/google/uuid"
)

type Handler struct {
	svc           *Service
	defaultUserID string
}

func NewHandler(svc *Service, defaultUserID string) *Handler {
	return &Handler{svc: svc, defaultUserID: defaultUserID}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/conversations", h.handleCreate)
	mux.HandleFunc("GET /api/v1/conversations", h.handleList)
	mux.HandleFunc("GET /api/v1/conversations/{id}", h.handleGet)
	mux.HandleFunc("POST /api/v1/conversations/{id}/messages", h.handleSendMessage)
	mux.HandleFunc("PATCH /api/v1/conversations/{id}", h.handleUpdate)
}

func (h *Handler) handleCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
	}
	if r.ContentLength > 0 {
		if err := httpx.DecodeJSON(r, &req, 1<<20); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
	}
	conv, err := h.svc.CreateConversation(r.Context(), httpx.UserID(r.Context(), h.defaultUserID), req.Title)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"conversation": conv})
}

func (h *Handler) handleList(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	convs, err := h.svc.ListConversations(r.Context(), httpx.UserID(r.Context(), h.defaultUserID), limit)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if convs == nil {
		convs = []Conversation{}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"conversations": convs})
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid conversation id")
		return
	}
	conv, msgs, err := h.svc.GetConversationWithMessages(r.Context(), httpx.UserID(r.Context(), h.defaultUserID), id)
	if err != nil {
		if errors.Is(err, ErrConversationNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "conversation not found")
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if msgs == nil {
		msgs = []Message{}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"conversation": conv,
		"messages":     msgs,
	})
}

func (h *Handler) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid conversation id")
		return
	}
	var req struct {
		Content string `json:"content"`
	}
	if err := httpx.DecodeJSON(r, &req, 2<<20); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	turn, err := h.svc.SendMessage(r.Context(), httpx.UserID(r.Context(), h.defaultUserID), id, req.Content)
	if err != nil {
		writeTurnError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, turn)
}

// writeTurnError keeps provider problems distinguishable, so the client can say what to do.
func writeTurnError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrConversationNotFound):
		httpx.WriteError(w, http.StatusNotFound, "conversation not found")
	case errors.Is(err, ErrEmptyMessage):
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, llm.ErrLLMNotConfigured):
		httpx.WriteError(w, http.StatusServiceUnavailable, err.Error())
	case llm.IsRateLimited(err):
		httpx.WriteError(w, http.StatusTooManyRequests, "the model provider's rate limit was reached; try again shortly")
	default:
		httpx.WriteError(w, http.StatusBadGateway, err.Error())
	}
}

func (h *Handler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid conversation id")
		return
	}
	var req struct {
		Remember *bool `json:"remember"`
	}
	if err := httpx.DecodeJSON(r, &req, 1<<16); err != nil || req.Remember == nil {
		httpx.WriteError(w, http.StatusBadRequest, "remember must be true or false")
		return
	}
	conv, err := h.svc.SetRemember(r.Context(), httpx.UserID(r.Context(), h.defaultUserID), id, *req.Remember)
	if err != nil {
		if errors.Is(err, ErrConversationNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "conversation not found")
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"conversation": conv})
}
