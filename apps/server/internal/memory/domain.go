package memory

import (
	"context"
	"strings"
	"time"
)

// MemoryItem is a single distilled, contextualized fact or synthesis retained into Hindsight.
// Per operational rules, Context must be specific and never empty or "general".
type MemoryItem struct {
	Content    string    `json:"content"`
	Context    string    `json:"context"`
	Timestamp  time.Time `json:"timestamp,omitempty"`
	DocumentID string    `json:"document_id,omitempty"`
	Tags       []string  `json:"tags,omitempty"`
}

// NormalizeContext enforces the rule that memories are never filed under empty or "general".
func NormalizeContext(ctxLabel, fallback string) string {
	trimmed := strings.TrimSpace(ctxLabel)
	if trimmed == "" || strings.EqualFold(trimmed, "general") {
		trimmed = strings.TrimSpace(fallback)
	}
	if trimmed == "" || strings.EqualFold(trimmed, "general") {
		return "qel:personal-vault"
	}
	return trimmed
}

type RecalledMemory struct {
	ID         string  `json:"id,omitempty"`
	Text       string  `json:"text"`
	Type       string  `json:"type,omitempty"`
	Context    string  `json:"context,omitempty"`
	Timestamp  string  `json:"timestamp,omitempty"`
	DocumentID string  `json:"document_id,omitempty"`
	Score      float64 `json:"score,omitempty"`
}

type Reflection struct {
	Text    string           `json:"text"`
	BasedOn []RecalledMemory `json:"based_on,omitempty"`
}

// Bank is the clean domain boundary around the Hindsight memory server.
type Bank interface {
	Health(ctx context.Context) error
	Retain(ctx context.Context, items []MemoryItem) error
	Recall(ctx context.Context, query string, maxTokens int) ([]RecalledMemory, error)
	Reflect(ctx context.Context, query string) (Reflection, error)
	MCPEndpoint() string
}
