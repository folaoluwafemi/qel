package dream

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrBriefNotFound = errors.New("brief not found")

type Brief struct {
	ID              uuid.UUID   `json:"id"`
	UserID          string      `json:"user_id"`
	Kind            string      `json:"kind"`
	Title           string      `json:"title"`
	Summary         string      `json:"summary"`
	BodyMarkdown    string      `json:"body_markdown"`
	SourceObjectIDs []uuid.UUID `json:"source_object_ids"`
	CreatedAt       time.Time   `json:"created_at"`
}

type DreamRun struct {
	ID               uuid.UUID  `json:"id"`
	UserID           string     `json:"user_id"`
	Status           string     `json:"status"`
	ObjectsProcessed int        `json:"objects_processed"`
	FactsRetained    int        `json:"facts_retained"`
	BriefID          *uuid.UUID `json:"brief_id,omitempty"`
	Error            string     `json:"error,omitempty"`
	StartedAt        time.Time  `json:"started_at"`
	FinishedAt       *time.Time `json:"finished_at,omitempty"`
}

type Repository interface {
	CreateRun(ctx context.Context, run DreamRun) error
	FinishRun(ctx context.Context, run DreamRun) error
	ListRuns(ctx context.Context, userID string, limit int) ([]DreamRun, error)
	CreateBrief(ctx context.Context, brief Brief) error
	ListBriefs(ctx context.Context, userID string, limit int) ([]Brief, error)
	GetBrief(ctx context.Context, userID string, id uuid.UUID) (Brief, error)
}
