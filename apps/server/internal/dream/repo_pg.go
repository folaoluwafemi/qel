package dream

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepo(pool *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{pool: pool}
}

func (r *PostgresRepo) CreateRun(ctx context.Context, run DreamRun) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO dream_runs (id, user_id, status, objects_processed, facts_retained, brief_id, error, started_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, run.ID, run.UserID, run.Status, run.ObjectsProcessed, run.FactsRetained, run.BriefID, run.Error, run.StartedAt)
	if err != nil {
		return fmt.Errorf("create dream run: %w", err)
	}
	return nil
}

func (r *PostgresRepo) FinishRun(ctx context.Context, run DreamRun) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE dream_runs
		SET status = $2, objects_processed = $3, facts_retained = $4, brief_id = $5, error = $6, finished_at = $7
		WHERE id = $1
	`, run.ID, run.Status, run.ObjectsProcessed, run.FactsRetained, run.BriefID, run.Error, run.FinishedAt)
	if err != nil {
		return fmt.Errorf("finish dream run: %w", err)
	}
	return nil
}

func (r *PostgresRepo) ListRuns(ctx context.Context, userID string, limit int) ([]DreamRun, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, status, objects_processed, facts_retained, brief_id, error, started_at, finished_at
		FROM dream_runs
		WHERE user_id = $1
		ORDER BY started_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list dream runs: %w", err)
	}
	defer rows.Close()

	var out []DreamRun
	for rows.Next() {
		var run DreamRun
		if err := rows.Scan(
			&run.ID, &run.UserID, &run.Status, &run.ObjectsProcessed,
			&run.FactsRetained, &run.BriefID, &run.Error, &run.StartedAt, &run.FinishedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, run)
	}
	return out, rows.Err()
}

func (r *PostgresRepo) CreateBrief(ctx context.Context, brief Brief) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO briefs (id, user_id, kind, title, summary, body_markdown, source_object_ids, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, brief.ID, brief.UserID, brief.Kind, brief.Title, brief.Summary, brief.BodyMarkdown, brief.SourceObjectIDs, brief.CreatedAt)
	if err != nil {
		return fmt.Errorf("create brief: %w", err)
	}
	return nil
}

func (r *PostgresRepo) ListBriefs(ctx context.Context, userID string, limit int) ([]Brief, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, kind, title, summary, body_markdown, source_object_ids, created_at
		FROM briefs
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list briefs: %w", err)
	}
	defer rows.Close()

	var out []Brief
	for rows.Next() {
		var b Brief
		if err := rows.Scan(
			&b.ID, &b.UserID, &b.Kind, &b.Title, &b.Summary,
			&b.BodyMarkdown, &b.SourceObjectIDs, &b.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *PostgresRepo) GetBrief(ctx context.Context, userID string, id uuid.UUID) (Brief, error) {
	var b Brief
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, kind, title, summary, body_markdown, source_object_ids, created_at
		FROM briefs
		WHERE id = $1 AND user_id = $2
	`, id, userID).Scan(
		&b.ID, &b.UserID, &b.Kind, &b.Title, &b.Summary,
		&b.BodyMarkdown, &b.SourceObjectIDs, &b.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Brief{}, ErrBriefNotFound
		}
		return Brief{}, fmt.Errorf("get brief: %w", err)
	}
	return b, nil
}
