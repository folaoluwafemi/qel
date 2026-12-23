package dream

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/folabuilds/qel/server/internal/platform/httpx"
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
	mux.HandleFunc("POST /api/v1/dream/run", h.handleRun)
	mux.HandleFunc("GET /api/v1/dream/runs", h.handleListRuns)
	mux.HandleFunc("GET /api/v1/briefs", h.handleListBriefs)
	mux.HandleFunc("GET /api/v1/briefs/{id}", h.handleGetBrief)
}

func (h *Handler) handleRun(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GenerateBrief bool `json:"generate_brief"`
	}
	// Body is optional for manual trigger.
	if r.ContentLength > 0 {
		if err := httpx.DecodeJSON(r, &req, 1<<20); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
	}

	// A cycle can outlast the edge proxy's 100s limit, so run it detached; clients poll
	// GET /dream/runs and GET /briefs for the result.
	userID := httpx.UserID(r.Context(), h.defaultUserID)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Minute)
	go func() {
		defer cancel()
		if _, _, err := h.svc.RunCycle(ctx, userID, req.GenerateBrief); err != nil {
			h.svc.logger.Warn("manual_dream_cycle_failed", "err", err)
		}
	}()
	httpx.WriteJSON(w, http.StatusAccepted, map[string]string{"status": "started"})
}

func (h *Handler) handleListRuns(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	runs, err := h.svc.ListRuns(r.Context(), httpx.UserID(r.Context(), h.defaultUserID), limit)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if runs == nil {
		runs = []DreamRun{}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"runs": runs})
}

func (h *Handler) handleListBriefs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	briefs, err := h.svc.ListBriefs(r.Context(), httpx.UserID(r.Context(), h.defaultUserID), limit)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if briefs == nil {
		briefs = []Brief{}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"briefs": briefs})
}

func (h *Handler) handleGetBrief(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid brief id")
		return
	}
	brief, err := h.svc.GetBrief(r.Context(), httpx.UserID(r.Context(), h.defaultUserID), id)
	if err != nil {
		if errors.Is(err, ErrBriefNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "brief not found")
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"brief": brief})
}
