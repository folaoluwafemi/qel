package vault

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound     = errors.New("vault object not found")
	ErrInvalidInput = errors.New("invalid vault input")
	ErrTooLarge     = errors.New("file is larger than the upload limit")
)

type Modality string

const (
	ModalityNote      Modality = "note"
	ModalityVoiceMemo Modality = "voice_memo"
	ModalityLink      Modality = "link"
	ModalityYouTube   Modality = "youtube"
	ModalityInstagram Modality = "instagram"
	ModalityImage     Modality = "image"
	ModalityPDF       Modality = "pdf"
	ModalityBoard     Modality = "board"
	ModalityOther     Modality = "other"
)

func ParseModality(s string) Modality {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "note", "raw_note", "text", "journal":
		return ModalityNote
	case "voice_memo", "audio", "voice":
		return ModalityVoiceMemo
	case "link", "url", "web_clipping", "article":
		return ModalityLink
	case "youtube", "yt":
		return ModalityYouTube
	case "instagram", "ig":
		return ModalityInstagram
	case "image", "photo", "visual_pin", "raw_image":
		return ModalityImage
	case "pdf", "pdf_document", "document":
		return ModalityPDF
	case "board", "canvas_board":
		return ModalityBoard
	default:
		return ModalityOther
	}
}

type ProcessingStatus string

const (
	StatusPending    ProcessingStatus = "pending"
	StatusProcessing ProcessingStatus = "processing"
	StatusProcessed  ProcessingStatus = "processed"
	StatusFailed     ProcessingStatus = "failed"
)

type DreamStatus string

const (
	DreamPending DreamStatus = "pending"
	DreamDone    DreamStatus = "dreamed"
	DreamSkipped DreamStatus = "skipped"
)

// Object is an immutable raw capture in Qel's Vault.
// RawText is never mutated; headless AI workers write derived text to ExtractedText.
type Object struct {
	ID               uuid.UUID        `json:"id"`
	UserID           string           `json:"user_id"`
	SHA256           string           `json:"sha256"`
	Modality         Modality         `json:"modality"`
	OriginSurface    string           `json:"origin_surface"`
	Title            string           `json:"title"`
	RawText          string           `json:"raw_text"`
	ExtractedText    string           `json:"extracted_text"`
	SourceURL        string           `json:"source_url"`
	StorageKey       string           `json:"storage_key"`
	MediaURL         string           `json:"media_url,omitempty"`
	ContentType      string           `json:"content_type"`
	SizeBytes        int64            `json:"size_bytes"`
	Metadata         map[string]any   `json:"metadata"`
	ProcessingStatus ProcessingStatus `json:"processing_status"`
	ProcessingError  string           `json:"processing_error,omitempty"`
	DreamStatus      DreamStatus      `json:"dream_status"`
	DreamedAt        *time.Time       `json:"dreamed_at,omitempty"`

	// Three distinct timestamps:
	// IngestedAt = when Qel received it
	// RecordedAt = when the artifact/memo/save was originally created
	// OccurredAt = when the underlying life event happened
	IngestedAt time.Time `json:"ingested_at"`
	RecordedAt time.Time `json:"recorded_at"`
	OccurredAt time.Time `json:"occurred_at"`
}

// EffectiveText returns the richest textual representation without overwriting RawText.
func (o Object) EffectiveText() string {
	raw := strings.TrimSpace(o.RawText)
	ext := strings.TrimSpace(o.ExtractedText)
	switch {
	case raw != "" && ext != "":
		return raw + "\n\n---\nExtracted:\n" + ext
	case ext != "":
		return ext
	default:
		return raw
	}
}

type CaptureInput struct {
	UserID        string
	Modality      Modality
	OriginSurface string
	Title         string
	RawText       string
	ExtractedText string
	SourceURL     string
	StorageKey    string
	ContentType   string
	SizeBytes     int64
	SHA256        string
	Metadata      map[string]any
	RecordedAt    *time.Time
	OccurredAt    *time.Time
}

type ListFilter struct {
	UserID   string
	Modality Modality
	Query    string
	// MatchAny ranks objects sharing any word with Query (for natural-language questions)
	// instead of requiring every word (for the search box).
	MatchAny bool
	Limit    int
	Offset   int
}

// Extraction is the derived data a worker attaches to an object after processing.
type Extraction struct {
	Title       string
	Text        string
	Metadata    map[string]any
	StorageKey  string // set only when the worker archived a remote file into the Vault
	ContentType string
	SizeBytes   int64
}

// MaxIngestAttempts is how many times extraction is tried before an object is marked failed.
const MaxIngestAttempts = 4

type Repository interface {
	CreateOrGetByHash(ctx context.Context, obj Object) (Object, bool, error)
	GetByID(ctx context.Context, userID string, id uuid.UUID) (Object, error)
	GetByHash(ctx context.Context, userID, sha256 string) (Object, error)
	Delete(ctx context.Context, userID string, id uuid.UUID) error
	List(ctx context.Context, filter ListFilter) ([]Object, error)
	RequeueInterrupted(ctx context.Context) (int64, error)
	Retry(ctx context.Context, userID string, id uuid.UUID) error
	ClaimPendingForIngest(ctx context.Context, limit int) ([]Object, error)
	MarkProcessed(ctx context.Context, id uuid.UUID, ext Extraction) error
	MarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error
	// ListUndreamed returns processed objects awaiting dreaming. Bulk imports are queued
	// separately from things the user deliberately captured.
	ListUndreamed(ctx context.Context, userID string, imported bool, limit int) ([]Object, error)
	ListDreamedSince(ctx context.Context, userID string, since time.Time, limit int) ([]Object, error)
	MarkDreamed(ctx context.Context, ids []uuid.UUID, status DreamStatus) error
}

// ComputeContentHash creates a stable SHA-256 fingerprint for idempotent capture and backfill imports.
func ComputeContentHash(modality Modality, sourceURL, storageKey, rawText string) string {
	h := sha256.New()
	h.Write([]byte(string(modality)))
	h.Write([]byte("|"))
	h.Write([]byte(strings.TrimSpace(sourceURL)))
	h.Write([]byte("|"))
	h.Write([]byte(strings.TrimSpace(storageKey)))
	h.Write([]byte("|"))
	h.Write([]byte(strings.TrimSpace(rawText)))
	return hex.EncodeToString(h.Sum(nil))
}
