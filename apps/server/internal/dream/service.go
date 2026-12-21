package dream

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/folabuilds/qel/server/internal/memory"
	"github.com/folabuilds/qel/server/internal/platform/llm"
	"github.com/folabuilds/qel/server/internal/vault"
	"github.com/google/uuid"
)

// Service orchestrates Supermemory-style Dynamic Dreaming:
// batching processed Vault objects -> distilling durable contextualized facts ->
// retaining into Hindsight -> optionally compiling a readable Brief.
type Service struct {
	repo      Repository
	vaultRepo vault.Repository
	bank      memory.Bank
	llm       llm.Client
	batchSize int
	logger    *slog.Logger
}

func NewService(
	repo Repository,
	vaultRepo vault.Repository,
	bank memory.Bank,
	ai llm.Client,
	batchSize int,
	logger *slog.Logger,
) *Service {
	if batchSize <= 0 {
		batchSize = 20
	}
	return &Service{
		repo:      repo,
		vaultRepo: vaultRepo,
		bank:      bank,
		llm:       ai,
		batchSize: batchSize,
		logger:    logger,
	}
}

func (s *Service) RunCycle(ctx context.Context, userID string, generateBrief bool) (DreamRun, *Brief, error) {
	now := time.Now().UTC()
	run := DreamRun{
		ID:        uuid.New(),
		UserID:    userID,
		Status:    "running",
		StartedAt: now,
	}
	if err := s.repo.CreateRun(ctx, run); err != nil {
		return run, nil, err
	}

	objects, err := s.vaultRepo.ListUndreamedProcessed(ctx, userID, s.batchSize)
	if err != nil {
		return s.failRun(ctx, run, err)
	}
	if len(objects) == 0 {
		finished := time.Now().UTC()
		run.Status = "noop"
		run.FinishedAt = &finished
		_ = s.repo.FinishRun(ctx, run)
		return run, nil, nil
	}

	items := s.distillBatch(ctx, objects)
	if len(items) > 0 {
		if err := s.bank.Retain(ctx, items); err != nil {
			return s.failRun(ctx, run, fmt.Errorf("retain into hindsight: %w", err))
		}
	}

	ids := make([]uuid.UUID, 0, len(objects))
	for _, obj := range objects {
		ids = append(ids, obj.ID)
	}
	if err := s.vaultRepo.MarkDreamed(ctx, ids, vault.DreamDone); err != nil {
		return s.failRun(ctx, run, err)
	}

	var compiledBrief *Brief
	if generateBrief {
		brief, err := s.compileBrief(ctx, userID, objects)
		if err != nil {
			s.logger.Warn("dream_brief_compile_failed", "err", err)
		} else {
			compiledBrief = &brief
			run.BriefID = &brief.ID
		}
	}

	finished := time.Now().UTC()
	run.Status = "completed"
	run.ObjectsProcessed = len(objects)
	run.FactsRetained = len(items)
	run.FinishedAt = &finished
	if err := s.repo.FinishRun(ctx, run); err != nil {
		return run, compiledBrief, err
	}

	s.logger.Info("dream_cycle_completed",
		"run_id", run.ID,
		"objects", run.ObjectsProcessed,
		"facts_retained", run.FactsRetained,
		"brief_created", compiledBrief != nil,
	)
	return run, compiledBrief, nil
}

func (s *Service) ListRuns(ctx context.Context, userID string, limit int) ([]DreamRun, error) {
	return s.repo.ListRuns(ctx, userID, limit)
}

func (s *Service) ListBriefs(ctx context.Context, userID string, limit int) ([]Brief, error) {
	return s.repo.ListBriefs(ctx, userID, limit)
}

func (s *Service) GetBrief(ctx context.Context, userID string, id uuid.UUID) (Brief, error) {
	return s.repo.GetBrief(ctx, userID, id)
}

func (s *Service) failRun(ctx context.Context, run DreamRun, err error) (DreamRun, *Brief, error) {
	finished := time.Now().UTC()
	run.Status = "failed"
	run.Error = err.Error()
	run.FinishedAt = &finished
	_ = s.repo.FinishRun(ctx, run)
	return run, nil, err
}

// distillBatch groups recent Vault captures into durable, non-redundant memory items.
// Falls back to deterministic summaries if LLM_API_KEY isn't configured yet.
func (s *Service) distillBatch(ctx context.Context, objects []vault.Object) []memory.MemoryItem {
	if s.llm != nil {
		if items, err := s.distillWithLLM(ctx, objects); err == nil && len(items) > 0 {
			return items
		} else if err != nil {
			s.logger.Warn("dream_llm_distill_fallback", "err", err)
		}
	}
	return distillDeterministically(objects)
}

func (s *Service) distillWithLLM(ctx context.Context, objects []vault.Object) ([]memory.MemoryItem, error) {
	var batchText strings.Builder
	byID := make(map[string]vault.Object, len(objects))
	for _, obj := range objects {
		byID[obj.ID.String()] = obj
		body := truncate(obj.EffectiveText(), 1400)
		fmt.Fprintf(&batchText, "ITEM id=%s modality=%s recorded=%s title=%q url=%q\n%s\n\n",
			obj.ID.String(), obj.Modality, obj.RecordedAt.Format(time.RFC3339), obj.Title, obj.SourceURL, body)
	}

	systemPrompt := `You are Qel's Dreaming Consolidator.
Given a batch of raw captures (notes, voice transcripts, YouTube/Instagram saves, web links), distill ONLY durable facts, evolving beliefs, personal taste signals, project decisions, and cross-item connections.
Rules:
1. Keep each fact concise (2 to 4 sentences). Never copy raw transcripts verbatim.
2. Give every fact a specific, descriptive context string (e.g. "project:qel-architecture" or "taste:visual-design"). NEVER use "general".
3. Merge redundant items within the batch and connect dots across items when relevant.
4. Preserve the primary source_object_id so the memory links back to the immutable Vault.
Return valid JSON: {"facts":[{"content":"...","context":"...","source_object_id":"...","tags":["..."]}]}`

	raw, err := s.llm.Complete(ctx, llm.CompletionRequest{
		Model: s.llm.DreamModel(),
		Messages: []llm.Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: batchText.String()},
		},
		Temperature: 0.2,
		JSONMode:    true,
	})
	if err != nil {
		return nil, err
	}

	var parsed struct {
		Facts []struct {
			Content        string   `json:"content"`
			Context        string   `json:"context"`
			SourceObjectID string   `json:"source_object_id"`
			Tags           []string `json:"tags"`
		} `json:"facts"`
	}
	if err := json.Unmarshal([]byte(stripCodeFence(raw)), &parsed); err != nil {
		return nil, fmt.Errorf("parse dream json: %w", err)
	}

	items := make([]memory.MemoryItem, 0, len(parsed.Facts))
	for _, f := range parsed.Facts {
		content := strings.TrimSpace(f.Content)
		if content == "" {
			continue
		}
		ts := time.Now().UTC()
		fallbackCtx := "qel:dream-consolidation"
		if src, ok := byID[f.SourceObjectID]; ok {
			ts = src.OccurredAt
			fallbackCtx = fmt.Sprintf("source:%s", src.Modality)
		}
		items = append(items, memory.MemoryItem{
			Content:    content,
			Context:    memory.NormalizeContext(f.Context, fallbackCtx),
			Timestamp:  ts,
			DocumentID: f.SourceObjectID,
			Tags:       f.Tags,
		})
	}
	return items, nil
}

func distillDeterministically(objects []vault.Object) []memory.MemoryItem {
	items := make([]memory.MemoryItem, 0, len(objects))
	for _, obj := range objects {
		text := truncate(obj.EffectiveText(), 900)
		if text == "" {
			continue
		}
		ctxLabel := fmt.Sprintf("source:%s", obj.Modality)
		if obj.Title != "" {
			ctxLabel = fmt.Sprintf("source:%s | %s", obj.Modality, truncate(obj.Title, 60))
		}
		items = append(items, memory.MemoryItem{
			Content:    text,
			Context:    memory.NormalizeContext(ctxLabel, "qel:vault-capture"),
			Timestamp:  obj.OccurredAt,
			DocumentID: obj.ID.String(),
			Tags:       []string{string(obj.Modality), obj.OriginSurface},
		})
	}
	return items
}

func (s *Service) compileBrief(ctx context.Context, userID string, objects []vault.Object) (Brief, error) {
	ids := make([]uuid.UUID, 0, len(objects))
	var titles []string
	for _, obj := range objects {
		ids = append(ids, obj.ID)
		if obj.Title != "" {
			titles = append(titles, obj.Title)
		}
	}

	prompt := fmt.Sprintf(
		"Synthesize a calm, structured personal recall brief connecting the user's latest captures (%s) with their ongoing projects, evolving beliefs, and recurring tastes. Highlight key themes, unresolved tensions or questions, and concrete next threads.",
		truncate(strings.Join(titles, "; "), 500),
	)

	var body string
	if refl, err := s.bank.Reflect(ctx, prompt); err == nil && strings.TrimSpace(refl.Text) != "" {
		body = refl.Text
	} else {
		// Graceful fallback if Hindsight reflect is offline or warming up.
		var sb strings.Builder
		sb.WriteString("## Consolidated Captures\n\n")
		for _, obj := range objects {
			label := obj.Title
			if label == "" {
				label = string(obj.Modality)
			}
			fmt.Fprintf(&sb, "- **%s** (%s): %s\n", label, obj.RecordedAt.Format("2006-01-02"), truncate(obj.EffectiveText(), 180))
		}
		body = sb.String()
	}

	now := time.Now().UTC()
	brief := Brief{
		ID:              uuid.New(),
		UserID:          userID,
		Kind:            "dream_brief",
		Title:           fmt.Sprintf("Dream Brief · %s", now.Format("Jan 2, 2006")),
		Summary:         truncate(strings.ReplaceAll(body, "\n", " "), 180),
		BodyMarkdown:    body,
		SourceObjectIDs: ids,
		CreatedAt:       now,
	}
	if err := s.repo.CreateBrief(ctx, brief); err != nil {
		return Brief{}, err
	}
	return brief, nil
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return strings.TrimSpace(s[:max]) + "..."
}

func stripCodeFence(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}
