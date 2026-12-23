package vault

import (
	"context"
	"testing"
	"time"

	"github.com/folabuilds/qel/server/internal/platform/storage"
	"github.com/google/uuid"
)

type memRepo struct {
	byHash map[string]Object
}

func (m *memRepo) CreateOrGetByHash(_ context.Context, obj Object) (Object, bool, error) {
	if existing, ok := m.byHash[obj.SHA256]; ok {
		return existing, false, nil
	}
	m.byHash[obj.SHA256] = obj
	return obj, true, nil
}
func (m *memRepo) GetByID(context.Context, string, uuid.UUID) (Object, error) {
	return Object{}, ErrNotFound
}
func (m *memRepo) List(context.Context, ListFilter) ([]Object, error) { return nil, nil }
func (m *memRepo) ClaimPendingForIngest(context.Context, int) ([]Object, error) {
	return nil, nil
}
func (m *memRepo) GetByHash(_ context.Context, _, hash string) (Object, error) {
	if o, ok := m.byHash[hash]; ok {
		return o, nil
	}
	return Object{}, ErrNotFound
}
func (m *memRepo) Delete(context.Context, string, uuid.UUID) error            { return nil }
func (m *memRepo) RequeueInterrupted(context.Context) (int64, error)          { return 0, nil }
func (m *memRepo) Retry(context.Context, string, uuid.UUID) error             { return nil }
func (m *memRepo) MarkProcessed(context.Context, uuid.UUID, Extraction) error { return nil }
func (m *memRepo) MarkFailed(context.Context, uuid.UUID, string) error        { return nil }
func (m *memRepo) ListUndreamed(context.Context, string, bool, int) ([]Object, error) {
	return nil, nil
}
func (m *memRepo) ListDreamedSince(context.Context, string, time.Time, int) ([]Object, error) {
	return nil, nil
}
func (m *memRepo) MarkDreamed(context.Context, []uuid.UUID, DreamStatus) error { return nil }

func TestVaultCaptureDeduplicatesAndSetsStatus(t *testing.T) {
	store, _ := storage.NewS3Store(context.Background(), storage.S3Config{})
	repo := &memRepo{byHash: map[string]Object{}}
	svc := NewService(repo, store, nil)

	// Plain note should be immediately marked processed.
	obj1, created1, err := svc.Capture(context.Background(), CaptureInput{
		UserID:  "owner",
		RawText: "Warm cream canvas with Qel orange accent.",
	})
	if err != nil {
		t.Fatalf("capture note failed: %v", err)
	}
	if !created1 || obj1.ProcessingStatus != StatusProcessed || obj1.Modality != ModalityNote {
		t.Fatalf("unexpected note capture: created=%v status=%s mod=%s", created1, obj1.ProcessingStatus, obj1.Modality)
	}

	// Duplicate note must return created=false and same ID.
	obj2, created2, err := svc.Capture(context.Background(), CaptureInput{
		UserID:  "owner",
		RawText: "Warm cream canvas with Qel orange accent.",
	})
	if err != nil {
		t.Fatalf("duplicate capture failed: %v", err)
	}
	if created2 || obj2.ID != obj1.ID {
		t.Fatalf("expected deduplicated object, created=%v id1=%s id2=%s", created2, obj1.ID, obj2.ID)
	}

	// YouTube URL should infer modality=youtube and stay pending for headless extraction.
	yt, _, err := svc.Capture(context.Background(), CaptureInput{
		UserID:    "owner",
		SourceURL: "https://www.youtube.com/watch?v=fs2GpXHE3Os",
	})
	if err != nil {
		t.Fatalf("capture youtube failed: %v", err)
	}
	if yt.Modality != ModalityYouTube || yt.ProcessingStatus != StatusPending {
		t.Fatalf("expected pending youtube object, got mod=%s status=%s", yt.Modality, yt.ProcessingStatus)
	}
}

func TestFileTypeInference(t *testing.T) {
	for _, tc := range []struct {
		ct, name string
		want     Modality
	}{
		{"application/octet-stream", "memo.M4A", ModalityVoiceMemo},
		{"audio/webm;codecs=opus", "memo.webm", ModalityVoiceMemo},
		{"", "scan.pdf", ModalityPDF},
		{"application/zip", "x.zip", ModalityOther},
	} {
		if got := inferModality("", resolveContentType(tc.ct, tc.name)); got != tc.want {
			t.Errorf("%s %s: got %s want %s", tc.ct, tc.name, got, tc.want)
		}
	}
}
