package vault

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/folabuilds/qel/server/internal/platform/httpx"
	"github.com/folabuilds/qel/server/internal/platform/storage"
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
	mux.HandleFunc("POST /api/v1/vault/objects", h.handleCapture)
	mux.HandleFunc("GET /api/v1/vault/objects", h.handleList)
	mux.HandleFunc("GET /api/v1/vault/search", h.handleList)
	mux.HandleFunc("GET /api/v1/vault/objects/{id}", h.handleGet)
	mux.HandleFunc("DELETE /api/v1/vault/objects/{id}", h.handleDelete)
	mux.HandleFunc("POST /api/v1/vault/objects/{id}/retry", h.handleRetry)
	mux.HandleFunc("POST /api/v1/vault/upload-url", h.handlePresignUpload)
	mux.HandleFunc("POST /api/v1/vault/upload", h.handleDirectUpload)
}

func (h *Handler) handleCapture(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Modality      string         `json:"modality"`
		OriginSurface string         `json:"origin_surface"`
		Title         string         `json:"title"`
		RawText       string         `json:"raw_text"`
		SourceURL     string         `json:"source_url"`
		StorageKey    string         `json:"storage_key"`
		ContentType   string         `json:"content_type"`
		SizeBytes     int64          `json:"size_bytes"`
		Metadata      map[string]any `json:"metadata"`
		RecordedAt    *time.Time     `json:"recorded_at"`
		OccurredAt    *time.Time     `json:"occurred_at"`
	}
	if err := httpx.DecodeJSON(r, &req, 4<<20); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	var mod Modality
	if strings.TrimSpace(req.Modality) != "" {
		mod = ParseModality(req.Modality)
	}

	obj, created, err := h.svc.Capture(r.Context(), CaptureInput{
		UserID:        httpx.UserID(r.Context(), h.defaultUserID),
		Modality:      mod,
		OriginSurface: req.OriginSurface,
		Title:         req.Title,
		RawText:       req.RawText,
		SourceURL:     req.SourceURL,
		StorageKey:    req.StorageKey,
		ContentType:   req.ContentType,
		SizeBytes:     req.SizeBytes,
		Metadata:      req.Metadata,
		RecordedAt:    req.RecordedAt,
		OccurredAt:    req.OccurredAt,
	})
	if err != nil {
		if errors.Is(err, ErrInvalidInput) {
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, map[string]any{
		"object":  obj,
		"created": created,
	})
}

func (h *Handler) handleList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	var mod Modality
	if rawMod := strings.TrimSpace(q.Get("modality")); rawMod != "" {
		mod = ParseModality(rawMod)
	}

	items, err := h.svc.List(r.Context(), ListFilter{
		UserID:   httpx.UserID(r.Context(), h.defaultUserID),
		Modality: mod,
		Query:    q.Get("q"),
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []Object{}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"objects": items,
		"count":   len(items),
	})
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid object id")
		return
	}
	obj, err := h.svc.GetByID(r.Context(), httpx.UserID(r.Context(), h.defaultUserID), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "object not found")
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"object": obj})
}

func (h *Handler) handleDelete(w http.ResponseWriter, r *http.Request) {
	h.byID(w, r, h.svc.Delete)
}

func (h *Handler) handleRetry(w http.ResponseWriter, r *http.Request) {
	h.byID(w, r, h.svc.Retry)
}

func (h *Handler) byID(w http.ResponseWriter, r *http.Request, do func(context.Context, string, uuid.UUID) error) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid object id")
		return
	}
	if err := do(r.Context(), httpx.UserID(r.Context(), h.defaultUserID), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "object not found")
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handlePresignUpload(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FileName    string `json:"file_name"`
		ContentType string `json:"content_type"`
		Modality    string `json:"modality"`
	}
	if err := httpx.DecodeJSON(r, &req, 1<<20); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	if strings.TrimSpace(req.FileName) == "" {
		httpx.WriteError(w, http.StatusBadRequest, "file_name is required")
		return
	}

	mod := ParseModality(req.Modality)
	if strings.TrimSpace(req.Modality) == "" {
		mod = inferModality("", req.ContentType)
	}

	res, err := h.svc.PresignUpload(r.Context(), httpx.UserID(r.Context(), h.defaultUserID), req.FileName, req.ContentType, mod)
	if err != nil {
		if errors.Is(err, storage.ErrStorageNotConfigured) {
			httpx.WriteError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) handleDirectUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadBytes+(1<<20))
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			httpx.WriteError(w, http.StatusRequestEntityTooLarge, ErrTooLarge.Error())
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, "invalid multipart form: "+err.Error())
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	contentType := header.Header.Get("Content-Type")
	if ct := strings.TrimSpace(r.FormValue("content_type")); ct != "" {
		contentType = ct
	}
	var mod Modality
	if m := strings.TrimSpace(r.FormValue("modality")); m != "" {
		mod = ParseModality(m)
	}
	var recordedAt *time.Time
	if rawTime := strings.TrimSpace(r.FormValue("recorded_at")); rawTime != "" {
		if parsed, err := time.Parse(time.RFC3339, rawTime); err == nil {
			recordedAt = &parsed
		}
	}

	obj, created, err := h.svc.DirectUpload(
		r.Context(),
		httpx.UserID(r.Context(), h.defaultUserID),
		header.Filename,
		contentType,
		r.FormValue("title"),
		r.FormValue("origin_surface"),
		mod,
		recordedAt,
		file,
	)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrStorageNotConfigured):
			httpx.WriteError(w, http.StatusServiceUnavailable, err.Error())
		case errors.Is(err, ErrTooLarge):
			httpx.WriteError(w, http.StatusRequestEntityTooLarge, err.Error())
		case errors.Is(err, ErrInvalidInput):
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, map[string]any{
		"object":  obj,
		"created": created,
	})
}
