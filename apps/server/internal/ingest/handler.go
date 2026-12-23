package ingest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/folabuilds/qel/server/internal/platform/httpx"
	"github.com/folabuilds/qel/server/internal/vault"
)

type Handler struct {
	vaultSvc      *vault.Service
	worker        *Worker
	defaultUserID string
}

func NewHandler(vaultSvc *vault.Service, worker *Worker, defaultUserID string) *Handler {
	return &Handler{
		vaultSvc:      vaultSvc,
		worker:        worker,
		defaultUserID: defaultUserID,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/ingest/import/youtube", h.handleImportYouTube)
	mux.HandleFunc("POST /api/v1/ingest/import/instagram", h.handleImportInstagram)
	mux.HandleFunc("POST /api/v1/ingest/wake", h.handleWake)
}

func (h *Handler) handleImportYouTube(w http.ResponseWriter, r *http.Request) {
	data, err := readPayloadOrFile(r, 80<<20)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	userID := httpx.UserID(r.Context(), h.defaultUserID)
	inputs, err := ParseYouTubeTakeout(userID, data)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	report := ImportBatch(context.WithoutCancel(r.Context()), h.vaultSvc, "youtube_takeout", inputs)
	if h.worker != nil && report.Created > 0 {
		h.worker.Notify()
	}
	httpx.WriteJSON(w, http.StatusOK, report)
}

func (h *Handler) handleImportInstagram(w http.ResponseWriter, r *http.Request) {
	data, err := readPayloadOrFile(r, 80<<20)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	userID := httpx.UserID(r.Context(), h.defaultUserID)
	inputs, err := ParseInstagramSaved(userID, data)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	report := ImportBatch(context.WithoutCancel(r.Context()), h.vaultSvc, "instagram_export", inputs)
	if h.worker != nil && report.Created > 0 {
		h.worker.Notify()
	}
	httpx.WriteJSON(w, http.StatusOK, report)
}

func (h *Handler) handleWake(w http.ResponseWriter, r *http.Request) {
	if h.worker != nil {
		h.worker.Notify()
	}
	httpx.WriteJSON(w, http.StatusAccepted, map[string]string{"status": "woken"})
}

func readPayloadOrFile(r *http.Request, maxBytes int64) ([]byte, error) {
	var src io.Reader = r.Body
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(16 << 20); err != nil {
			return nil, err
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			return nil, err
		}
		defer file.Close()
		src = file
	}
	data, err := io.ReadAll(io.LimitReader(src, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("export is larger than %d MB; split it and import the parts", maxBytes>>20)
	}
	if trimmed := bytes.TrimSpace(data); len(trimmed) > 0 && trimmed[0] == '<' {
		return nil, errors.New("this is an HTML export; request the export again in JSON format")
	}
	return data, nil
}
