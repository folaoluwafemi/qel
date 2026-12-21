package dream

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/folabuilds/qel/server/internal/memory"
	"github.com/folabuilds/qel/server/internal/vault"
	"github.com/google/uuid"
)

type fakeVaultRepo struct {
	undreamed []vault.Object
	markedIDs []uuid.UUID
}

func (f *fakeVaultRepo) CreateOrGetByHash(context.Context, vault.Object) (vault.Object, bool, error) {
	return vault.Object{}, false, nil
}
func (f *fakeVaultRepo) GetByID(context.Context, string, uuid.UUID) (vault.Object, error) {
	return vault.Object{}, nil
}
func (f *fakeVaultRepo) List(context.Context, vault.ListFilter) ([]vault.Object, error) { return nil, nil }
func (f *fakeVaultRepo) ClaimPendingForIngest(context.Context, int) ([]vault.Object, error) {
	return nil, nil
}
func (f *fakeVaultRepo) MarkProcessed(context.Context, uuid.UUID, string, string, map[string]any) error {
	return nil
}
func (f *fakeVaultRepo) MarkFailed(context.Context, uuid.UUID, string) error { return nil }
func (f *fakeVaultRepo) ListUndreamedProcessed(context.Context, string, int) ([]vault.Object, error) {
	return f.undreamed, nil
}
func (f *fakeVaultRepo) MarkDreamed(_ context.Context, ids []uuid.UUID, _ vault.DreamStatus) error {
	f.markedIDs = append(f.markedIDs, ids...)
	return nil
}

type fakeBank struct {
	retained []memory.MemoryItem
	reflect  string
}

func (b *fakeBank) Health(context.Context) error { return nil }
func (b *fakeBank) Retain(_ context.Context, items []memory.MemoryItem) error {
	b.retained = append(b.retained, items...)
	return nil
}
func (b *fakeBank) Recall(context.Context, string, int) ([]memory.RecalledMemory, error) {
	return nil, nil
}
func (b *fakeBank) Reflect(context.Context, string) (memory.Reflection, error) {
	return memory.Reflection{Text: b.reflect}, nil
}
func (b *fakeBank) MCPEndpoint() string { return "http://localhost:8888/mcp/qel/" }

type fakeDreamRepo struct {
	runs   []DreamRun
	briefs []Brief
}

func (r *fakeDreamRepo) CreateRun(_ context.Context, run DreamRun) error {
	r.runs = append(r.runs, run)
	return nil
}
func (r *fakeDreamRepo) FinishRun(_ context.Context, run DreamRun) error {
	r.runs[len(r.runs)-1] = run
	return nil
}
func (r *fakeDreamRepo) ListRuns(context.Context, string, int) ([]DreamRun, error) {
	return r.runs, nil
}
func (r *fakeDreamRepo) CreateBrief(_ context.Context, brief Brief) error {
	r.briefs = append(r.briefs, brief)
	return nil
}
func (r *fakeDreamRepo) ListBriefs(context.Context, string, int) ([]Brief, error) {
	return r.briefs, nil
}
func (r *fakeDreamRepo) GetBrief(context.Context, string, uuid.UUID) (Brief, error) {
	return Brief{}, ErrBriefNotFound
}

func TestDreamCycleNoopWhenEmpty(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	vRepo := &fakeVaultRepo{}
	bank := &fakeBank{}
	dRepo := &fakeDreamRepo{}

	svc := NewService(dRepo, vRepo, bank, nil, 10, logger)
	run, brief, err := svc.RunCycle(context.Background(), "owner", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if run.Status != "noop" || brief != nil || len(bank.retained) != 0 {
		t.Fatalf("expected noop run with zero retains, got status=%s retained=%d", run.Status, len(bank.retained))
	}
}

func TestDreamCycleRetainsBatchAndCreatesBrief(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	objID := uuid.New()
	vRepo := &fakeVaultRepo{
		undreamed: []vault.Object{{
			ID:         objID,
			UserID:     "owner",
			Modality:   vault.ModalityNote,
			Title:      "Architecture Note",
			RawText:    "Using Go + Hindsight + R2 for Qel v1.",
			RecordedAt: time.Now().UTC(),
			OccurredAt: time.Now().UTC(),
		}},
	}
	bank := &fakeBank{reflect: "Key thread: Qel v1 is converging on Go + Hindsight."}
	dRepo := &fakeDreamRepo{}

	svc := NewService(dRepo, vRepo, bank, nil, 10, logger)
	run, brief, err := svc.RunCycle(context.Background(), "owner", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if run.Status != "completed" || run.ObjectsProcessed != 1 || run.FactsRetained != 1 {
		t.Fatalf("unexpected run summary: %+v", run)
	}
	if len(vRepo.markedIDs) != 1 || vRepo.markedIDs[0] != objID {
		t.Fatalf("expected object %s marked dreamed, got %v", objID, vRepo.markedIDs)
	}
	if len(bank.retained) != 1 || bank.retained[0].DocumentID != objID.String() {
		t.Fatalf("expected document_id linked back to vault object, got %+v", bank.retained)
	}
	if brief == nil || brief.BodyMarkdown != bank.reflect {
		t.Fatalf("expected compiled brief, got %+v", brief)
	}
}
