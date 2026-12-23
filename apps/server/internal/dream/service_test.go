package dream

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/folabuilds/qel/server/internal/memory"
	"github.com/folabuilds/qel/server/internal/platform/llm"
	"github.com/folabuilds/qel/server/internal/vault"
	"github.com/google/uuid"
)

type fakeVaultRepo struct {
	undreamed []vault.Object
	imported  []vault.Object
	markedIDs []uuid.UUID
	status    vault.DreamStatus
}

func (f *fakeVaultRepo) GetByHash(context.Context, string, string) (vault.Object, error) {
	return vault.Object{}, vault.ErrNotFound
}
func (f *fakeVaultRepo) Delete(context.Context, string, uuid.UUID) error   { return nil }
func (f *fakeVaultRepo) RequeueInterrupted(context.Context) (int64, error) { return 0, nil }
func (f *fakeVaultRepo) Retry(context.Context, string, uuid.UUID) error    { return nil }
func (f *fakeVaultRepo) ListDreamedSince(context.Context, string, time.Time, int) ([]vault.Object, error) {
	return f.undreamed, nil
}

type scriptedLLM struct {
	replies []string
	errs    []error
	prompts []string
}

func (l *scriptedLLM) Complete(_ context.Context, req llm.CompletionRequest) (string, error) {
	l.prompts = append(l.prompts, req.Messages[len(req.Messages)-1].Content)
	i := len(l.prompts) - 1
	if i < len(l.errs) && l.errs[i] != nil {
		return "", l.errs[i]
	}
	return l.replies[min(i, len(l.replies)-1)], nil
}
func (l *scriptedLLM) TranscribeAudio(context.Context, string, io.Reader) (string, error) {
	return "", nil
}
func (l *scriptedLLM) DescribeImage(context.Context, string, string, []byte) (string, error) {
	return "", nil
}
func (l *scriptedLLM) ChatModel() string  { return "chat" }
func (l *scriptedLLM) DreamModel() string { return "dream" }

func (f *fakeVaultRepo) CreateOrGetByHash(context.Context, vault.Object) (vault.Object, bool, error) {
	return vault.Object{}, false, nil
}
func (f *fakeVaultRepo) GetByID(context.Context, string, uuid.UUID) (vault.Object, error) {
	return vault.Object{}, nil
}
func (f *fakeVaultRepo) List(context.Context, vault.ListFilter) ([]vault.Object, error) {
	return nil, nil
}
func (f *fakeVaultRepo) ClaimPendingForIngest(context.Context, int) ([]vault.Object, error) {
	return nil, nil
}
func (f *fakeVaultRepo) MarkProcessed(context.Context, uuid.UUID, vault.Extraction) error {
	return nil
}
func (f *fakeVaultRepo) MarkFailed(context.Context, uuid.UUID, string) error { return nil }
func (f *fakeVaultRepo) ListUndreamed(_ context.Context, _ string, imported bool, limit int) ([]vault.Object, error) {
	src := f.undreamed
	if imported {
		src = f.imported
	}
	return src[:min(limit, len(src))], nil
}
func (f *fakeVaultRepo) MarkDreamed(_ context.Context, ids []uuid.UUID, status vault.DreamStatus) error {
	f.status = status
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
func (b *fakeBank) Forget(context.Context, string) error { return nil }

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

	svc := NewService(dRepo, vRepo, bank, nil, nil, 10, logger)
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

	svc := NewService(dRepo, vRepo, bank, nil, nil, 10, logger)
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

func notes(n int) []vault.Object {
	out := make([]vault.Object, n)
	for i := range out {
		out[i] = vault.Object{ID: uuid.New(), Modality: vault.ModalityNote, RawText: "note", OccurredAt: time.Now()}
	}
	return out
}

func newTestService(v *fakeVaultRepo, bank *fakeBank, ai llm.Client) *Service {
	return NewService(&fakeDreamRepo{}, v, bank, nil, ai, 8, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestProviderFailureLeavesObjectsQueued(t *testing.T) {
	v, bank := &fakeVaultRepo{undreamed: notes(2)}, &fakeBank{}
	ai := &scriptedLLM{errs: []error{&llm.StatusError{Code: 404, Body: "model_not_found"}}}
	if _, _, err := newTestService(v, bank, ai).RunCycle(context.Background(), "owner", false); err == nil {
		t.Fatal("expected the provider error to surface")
	}
	if len(v.markedIDs) != 0 || len(bank.retained) != 0 {
		t.Fatalf("a provider outage must not consume captures: marked=%d retained=%d", len(v.markedIDs), len(bank.retained))
	}
}

func TestNothingDurableIsAValidResult(t *testing.T) {
	v, bank := &fakeVaultRepo{undreamed: notes(1)}, &fakeBank{}
	run, _, err := newTestService(v, bank, &scriptedLLM{replies: []string{`{"facts":[]}`}}).RunCycle(context.Background(), "owner", false)
	if err != nil || run.Status != "completed" || len(bank.retained) != 0 || v.status != vault.DreamDone {
		t.Fatalf("run=%+v err=%v retained=%d status=%s", run, err, len(bank.retained), v.status)
	}
}

func TestPoisonousObjectIsIsolatedThenSkipped(t *testing.T) {
	v, bank := &fakeVaultRepo{undreamed: notes(8)}, &fakeBank{}
	svc := newTestService(v, bank, &scriptedLLM{replies: []string{"not json"}})
	for range 3 { // 8, 4, 2
		if _, _, err := svc.RunCycle(context.Background(), "owner", false); err == nil {
			t.Fatal("expected bad output to fail the batch")
		}
	}
	if _, _, err := svc.RunCycle(context.Background(), "owner", false); err != nil {
		t.Fatalf("single bad object should be skipped, got %v", err)
	}
	if len(v.markedIDs) != 1 || v.status != vault.DreamSkipped {
		t.Fatalf("marked=%d status=%s", len(v.markedIDs), v.status)
	}
}

func TestCapturesGoBeforeImportsAndImportsAreCompact(t *testing.T) {
	imported := notes(150)
	for i := range imported {
		imported[i].Title, imported[i].RawText = "A video title", strings.Repeat("long ", 500)
	}
	v, bank := &fakeVaultRepo{undreamed: notes(1), imported: imported}, &fakeBank{}
	ai := &scriptedLLM{replies: []string{`{"facts":[{"content":"x","context":"taste:x","source":1}]}`}}
	svc := newTestService(v, bank, ai)
	_, _, _ = svc.RunCycle(context.Background(), "owner", false)
	if len(v.markedIDs) != 1 {
		t.Fatalf("expected the capture first, marked %d", len(v.markedIDs))
	}
	v.undreamed = nil
	_, _, _ = svc.RunCycle(context.Background(), "owner", false)
	if len(v.markedIDs) != 151 || len(ai.prompts[1]) > 24000 {
		t.Fatalf("marked=%d prompt=%d chars", len(v.markedIDs), len(ai.prompts[1]))
	}
}
