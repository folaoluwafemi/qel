package vault

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/folabuilds/qel/server/internal/platform/storage"
	"github.com/google/uuid"
)

var unsafeFilenameRe = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

type Service struct {
	repo  Repository
	store storage.ObjectStore
}

func NewService(repo Repository, store storage.ObjectStore) *Service {
	return &Service{repo: repo, store: store}
}

func (s *Service) Capture(ctx context.Context, in CaptureInput) (Object, bool, error) {
	if in.UserID == "" {
		return Object{}, false, fmt.Errorf("%w: user_id is required", ErrInvalidInput)
	}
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
	PublicURL  string `json:"public_url,omitempty"`
}

func (s *Service) PresignUpload(ctx context.Context, userID, filename, contentType string, modality Modality) (PresignedUpload, error) {
	if !s.store.Enabled() {
		return PresignedUpload{}, storage.ErrStorageNotConfigured
	}
	key := buildStorageKey(userID, modality, filename)
	url, err := s.store.PresignPut(ctx, key, contentType, 30*time.Minute)
	if err != nil {
		return PresignedUpload{}, err
	}
	return PresignedUpload{
		StorageKey: key,
		UploadURL:  url,
		PublicURL:  s.store.PublicURL(key),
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
	data, err := io.ReadAll(io.LimitReader(body, 100<<20)) // 100 MiB guard
	if err != nil {
		return Object{}, false, fmt.Errorf("read upload body: %w", err)
	}
	if len(data) == 0 {
		return Object{}, false, fmt.Errorf("%w: uploaded file is empty", ErrInvalidInput)
	}

	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])

	if modality == "" || modality == ModalityOther {
		modality = inferModality("", contentType)
	}
	key := buildStorageKey(userID, modality, filename)
	if err := s.store.Put(ctx, key, contentType, bytes.NewReader(data)); err != nil {
		return Object{}, false, err
	}

	if strings.TrimSpace(title) == "" {
		title = strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	}

	return s.Capture(ctx, CaptureInput{
		UserID:        userID,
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

func (s *Service) GetByID(ctx context.Context, userID string, id uuid.UUID) (Object, error) {
	obj, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return Object{}, err
	}
	return s.attachMediaURL(ctx, obj), nil
}

func (s *Service) List(ctx context.Context, filter ListFilter) ([]Object, error) {
	items, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i] = s.attachMediaURL(ctx, items[i])
	}
	return items, nil
}

func (s *Service) attachMediaURL(ctx context.Context, obj Object) Object {
	if obj.StorageKey == "" || !s.store.Enabled() {
		return obj
	}
	if pub := s.store.PublicURL(obj.StorageKey); pub != "" {
		obj.MediaURL = pub
		return obj
	}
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
	default:
		return ModalityNote
	}
}

func buildStorageKey(userID string, modality Modality, filename string) string {
	clean := unsafeFilenameRe.ReplaceAllString(filepath.Base(filename), "_")
	if clean == "" || clean == "." || clean == "_" {
		clean = "file"
	}
	now := time.Now().UTC()
	return fmt.Sprintf("%s/%s/%04d/%02d/%s-%s",
		userID, string(modality), now.Year(), now.Month(), uuid.NewString()[:8], clean)
}
