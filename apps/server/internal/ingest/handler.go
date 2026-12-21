package ingest

import (
	"io"
	"net/http"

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
	data, err := readPayloadOrFile(r, 50<<20)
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
	report := ImportBatch(r.Context(), h.vaultSvc, "youtube_takeout", inputs)
	if h.worker != nil && report.Created > 0 {
		h.worker.Notify()
	}
	httpx.WriteJSON(w, http.StatusOK, report)
}

func (h *Handler) handleImportInstagram(w http.ResponseWriter, r *http.Request) {
	data, err := readPayloadOrFile(r, 50<<20)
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
	report := ImportBatch(r.Context(), h.vaultSvc, "instagram_export", inputs)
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
	if r.Header.Get("Content-Type") != "" && len(r.Header.Get("Content-Type")) >= 19 && r.Header.Get("Content-Type")[:19] == "multipart/form-data" {
		if err := r.ParseMultipartForm(maxBytes); err != nil {
			return nil, err
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			return nil, err
		}
		defer file.Close()
		return io.ReadAll(io.LimitReader(file, maxBytes))
	}
	return io.ReadAll(io.LimitReader(r.Body, maxBytes))
}
