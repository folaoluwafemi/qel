package vault

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/folabuilds/qel/server/internal/platform/storage"
	"github.com/folabuilds/qel/server/internal/platform/textx"
	"github.com/google/uuid"
)

var unsafeFilenameRe = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

// MaxUploadBytes sits under Cloudflare's 100 MB proxied request limit.
const MaxUploadBytes = 95 << 20

// Forgetter removes everything the memory bank derived from a Vault object.
type Forgetter interface {
	Forget(ctx context.Context, documentID string) error
}

type Service struct {
	repo   Repository
	store  storage.ObjectStore
	memory Forgetter
}

func NewService(repo Repository, store storage.ObjectStore, memory Forgetter) *Service {
	return &Service{repo: repo, store: store, memory: memory}
}

func (s *Service) Capture(ctx context.Context, in CaptureInput) (Object, bool, error) {
	if in.UserID == "" {
		return Object{}, false, fmt.Errorf("%w: user_id is required", ErrInvalidInput)
	}
	in.Title, in.RawText, in.ExtractedText = textx.Clean(in.Title), textx.Clean(in.RawText), textx.Clean(in.ExtractedText)
	if in.Modality == "" {
		in.Modality = inferModality(in.SourceURL, in.ContentType)
	}
	if strings.TrimSpace(in.RawText) == "" && strings.TrimSpace(in.SourceURL) == "" && strings.TrimSpace(in.StorageKey) == "" {
		return Object{}, false, fmt.Errorf("%w: one of raw_text, source_url, or storage_key is required", ErrInvalidInput)
	}

	now := time.Now().UTC()
	recordedAt := now
	if in.RecordedAt != nil && !in.RecordedAt.IsZero() {
		recordedAt = in.RecordedAt.UTC()
	}
	occurredAt := recordedAt
	if in.OccurredAt != nil && !in.OccurredAt.IsZero() {
		occurredAt = in.OccurredAt.UTC()
	}

	hash := strings.TrimSpace(in.SHA256)
	if hash == "" {
		hash = ComputeContentHash(in.Modality, in.SourceURL, in.StorageKey, in.RawText)
	}

	origin := strings.TrimSpace(in.OriginSurface)
	if origin == "" {
		origin = "api"
	}

	// Plain text notes without external URLs/files are immediately ready for search & Dreaming.
	status := StatusPending
	if !needsAsyncExtraction(in.Modality, in.SourceURL, in.StorageKey, in.ExtractedText) {
		status = StatusProcessed
	}

	obj := Object{
		ID:               uuid.New(),
		UserID:           in.UserID,
		SHA256:           hash,
		Modality:         in.Modality,
		OriginSurface:    origin,
		Title:            strings.TrimSpace(in.Title),
		RawText:          in.RawText,
		ExtractedText:    in.ExtractedText,
		SourceURL:        strings.TrimSpace(in.SourceURL),
		StorageKey:       strings.TrimSpace(in.StorageKey),
		ContentType:      strings.TrimSpace(in.ContentType),
		SizeBytes:        in.SizeBytes,
		Metadata:         nonNilMap(in.Metadata),
		ProcessingStatus: status,
		DreamStatus:      DreamPending,
		IngestedAt:       now,
		RecordedAt:       recordedAt,
		OccurredAt:       occurredAt,
	}

	saved, created, err := s.repo.CreateOrGetByHash(ctx, obj)
	if err != nil {
		return Object{}, false, err
	}
	return s.attachMediaURL(ctx, saved), created, nil
}

type PresignedUpload struct {
	StorageKey string `json:"storage_key"`
	UploadURL  string `json:"upload_url"`
}

func (s *Service) PresignUpload(ctx context.Context, userID, filename, contentType string, modality Modality) (PresignedUpload, error) {
	if !s.store.Enabled() {
		return PresignedUpload{}, storage.ErrStorageNotConfigured
	}
	key := BuildStorageKey(userID, modality, filename)
	url, err := s.store.PresignPut(ctx, key, contentType, 30*time.Minute)
	if err != nil {
		return PresignedUpload{}, err
	}
	return PresignedUpload{
		StorageKey: key,
		UploadURL:  url,
	}, nil
}

// DirectUpload hashes the file, stores it in S3/R2, and creates the Vault object atomically.
func (s *Service) DirectUpload(
	ctx context.Context,
	userID, filename, contentType, title, originSurface string,
	modality Modality,
	recordedAt *time.Time,
	body io.Reader,
) (Object, bool, error) {
	if !s.store.Enabled() {
		return Object{}, false, storage.ErrStorageNotConfigured
	}
	data, err := io.ReadAll(io.LimitReader(body, MaxUploadBytes+1))
	if err != nil {
		return Object{}, false, fmt.Errorf("read upload body: %w", err)
	}
	if len(data) > MaxUploadBytes {
		return Object{}, false, ErrTooLarge // never store a silently truncated original
	}
	if len(data) == 0 {
		return Object{}, false, fmt.Errorf("%w: uploaded file is empty", ErrInvalidInput)
	}

	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])

	if existing, err := s.repo.GetByHash(ctx, userID, hash); err == nil {
		return s.attachMediaURL(ctx, existing), false, nil
	} else if !errors.Is(err, ErrNotFound) {
		return Object{}, false, err
	}

	contentType = resolveContentType(contentType, filename)
	if modality == "" || modality == ModalityOther {
		modality = inferModality("", contentType)
	}
	key := BuildStorageKey(userID, modality, filename)
	if err := s.store.Put(ctx, key, contentType, bytes.NewReader(data)); err != nil {
		return Object{}, false, err
	}

	if strings.TrimSpace(title) == "" {
		title = strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	}

	// Text files are readable as they are, so keep their contents searchable too.
	rawText := ""
	if strings.HasPrefix(strings.ToLower(contentType), "text/") && len(data) <= 2<<20 {
		rawText = string(data)
	}

	return s.Capture(ctx, CaptureInput{
		UserID:        userID,
		RawText:       rawText,
		Modality:      modality,
		OriginSurface: originSurface,
		Title:         title,
		StorageKey:    key,
		ContentType:   contentType,
		SizeBytes:     int64(len(data)),
		SHA256:        hash,
		RecordedAt:    recordedAt,
		Metadata: map[string]any{
			"original_filename": filepath.Base(filename),
		},
	})
}

// Delete forgets an object everywhere: memories first, then the file, then the row.
// The row goes last so a partial failure can simply be retried.
func (s *Service) Delete(ctx context.Context, userID string, id uuid.UUID) error {
	obj, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return err
	}
	if s.memory != nil && obj.DreamStatus == DreamDone {
		if err := s.memory.Forget(ctx, obj.ID.String()); err != nil {
			return fmt.Errorf("forget memories: %w", err)
		}
	}
	if obj.StorageKey != "" && s.store.Enabled() {
		if err := s.store.Delete(ctx, obj.StorageKey); err != nil {
			return err
		}
	}
	return s.repo.Delete(ctx, userID, id)
}

func (s *Service) Retry(ctx context.Context, userID string, id uuid.UUID) error {
	return s.repo.Retry(ctx, userID, id)
}

func (s *Service) GetByID(ctx context.Context, userID string, id uuid.UUID) (Object, error) {
	obj, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return Object{}, err
	}
	return s.attachMediaURL(ctx, obj), nil
}

const listTextChars = 400

// List returns objects with text cut to a preview; GetByID returns the full text.
func (s *Service) List(ctx context.Context, filter ListFilter) ([]Object, error) {
	items, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i] = s.attachMediaURL(ctx, items[i])
		items[i].RawText = textx.Truncate(items[i].RawText, listTextChars)
		items[i].ExtractedText = textx.Truncate(items[i].ExtractedText, listTextChars)
	}
	return items, nil
}

func (s *Service) attachMediaURL(ctx context.Context, obj Object) Object {
	if obj.StorageKey == "" || !s.store.Enabled() {
		return obj
	}
	// Always a short-lived signed URL: vault media is private and must not have public links.
	if signed, err := s.store.PresignGet(ctx, obj.StorageKey, 2*time.Hour); err == nil {
		obj.MediaURL = signed
	}
	return obj
}

func needsAsyncExtraction(modality Modality, sourceURL, storageKey, extractedText string) bool {
	if strings.TrimSpace(extractedText) != "" {
		return false
	}
	switch modality {
	case ModalityVoiceMemo:
		return storageKey != ""
	case ModalityLink, ModalityYouTube, ModalityInstagram:
		return sourceURL != ""
	case ModalityPDF, ModalityImage:
		return storageKey != "" || sourceURL != ""
	default:
		return false
	}
}

// Clients often send no type, or a generic one, for perfectly recognisable files.
var typeByExt = map[string]string{
	".m4a": "audio/mp4", ".mp3": "audio/mpeg", ".wav": "audio/wav", ".ogg": "audio/ogg", ".opus": "audio/ogg",
	".flac": "audio/flac", ".aac": "audio/aac", ".pdf": "application/pdf", ".png": "image/png", ".jpg": "image/jpeg",
	".jpeg": "image/jpeg", ".webp": "image/webp", ".gif": "image/gif", ".heic": "image/heic", ".avif": "image/avif",
	".txt": "text/plain", ".md": "text/markdown",
}

func resolveContentType(contentType, filename string) string {
	ct := strings.ToLower(strings.TrimSpace(strings.SplitN(contentType, ";", 2)[0]))
	if ct == "" || ct == "application/octet-stream" {
		if known, ok := typeByExt[strings.ToLower(filepath.Ext(filename))]; ok {
			return known
		}
	}
	return ct
}

func inferModality(sourceURL, contentType string) Modality {
	u := strings.ToLower(sourceURL)
	switch {
	case strings.Contains(u, "youtube.com") || strings.Contains(u, "youtu.be"):
		return ModalityYouTube
	case strings.Contains(u, "instagram.com"):
		return ModalityInstagram
	case u != "":
		return ModalityLink
	}
	ct := strings.ToLower(contentType)
	switch {
	case strings.HasPrefix(ct, "audio/"):
		return ModalityVoiceMemo
	case strings.HasPrefix(ct, "image/"):
		return ModalityImage
	case ct == "application/pdf":
		return ModalityPDF
	case ct == "" || strings.HasPrefix(ct, "text/"):
		return ModalityNote
	default:
		return ModalityOther
	}
}

// BuildStorageKey returns a unique private object key for a Vault file.
func BuildStorageKey(userID string, modality Modality, filename string) string {
	clean := unsafeFilenameRe.ReplaceAllString(filepath.Base(filename), "_")
	if clean == "" || clean == "." || clean == "_" {
		clean = "file"
	}
	now := time.Now().UTC()
	return fmt.Sprintf("%s/%s/%04d/%02d/%s-%s",
		userID, string(modality), now.Year(), now.Month(), uuid.NewString(), clean)
}
