package vault

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/folabuilds/qel/server/internal/platform/textx"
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

const selectColumns = `
	id, user_id, sha256, modality, origin_surface,
	title, raw_text, extracted_text, source_url,
	storage_key, content_type, size_bytes, metadata,
	processing_status, processing_error, dream_status, dreamed_at,
	ingested_at, recorded_at, occurred_at
`

func (r *PostgresRepo) CreateOrGetByHash(ctx context.Context, obj Object) (Object, bool, error) {
	metaJSON, err := json.Marshal(nonNilMap(obj.Metadata))
	if err != nil {
		return Object{}, false, fmt.Errorf("marshal metadata: %w", err)
	}

	var inserted Object
	row := r.pool.QueryRow(ctx, `
		INSERT INTO vault_objects (
			id, user_id, sha256, modality, origin_surface,
			title, raw_text, extracted_text, source_url,
			storage_key, content_type, size_bytes, metadata,
			processing_status, processing_error, dream_status,
			ingested_at, recorded_at, occurred_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, $13,
			$14, $15, $16,
			$17, $18, $19
		)
		ON CONFLICT (user_id, sha256) DO NOTHING
		RETURNING `+selectColumns,
		obj.ID, obj.UserID, obj.SHA256, string(obj.Modality), obj.OriginSurface,
		obj.Title, obj.RawText, obj.ExtractedText, obj.SourceURL,
		obj.StorageKey, obj.ContentType, obj.SizeBytes, metaJSON,
		string(obj.ProcessingStatus), obj.ProcessingError, string(obj.DreamStatus),
		obj.IngestedAt, obj.RecordedAt, obj.OccurredAt,
	)

	if err := scanObject(row, &inserted); err == nil {
		return inserted, true, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Object{}, false, fmt.Errorf("insert vault object: %w", err)
	}

	var existing Object
	existingRow := r.pool.QueryRow(ctx, `
		SELECT `+selectColumns+`
		FROM vault_objects
		WHERE user_id = $1 AND sha256 = $2
	`, obj.UserID, obj.SHA256)
	if err := scanObject(existingRow, &existing); err != nil {
		return Object{}, false, fmt.Errorf("fetch deduplicated vault object: %w", err)
	}
	return existing, false, nil
}

func (r *PostgresRepo) GetByID(ctx context.Context, userID string, id uuid.UUID) (Object, error) {
	var obj Object
	row := r.pool.QueryRow(ctx, `
		SELECT `+selectColumns+`
		FROM vault_objects
		WHERE id = $1 AND user_id = $2
	`, id, userID)
	if err := scanObject(row, &obj); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Object{}, ErrNotFound
		}
		return Object{}, fmt.Errorf("get vault object: %w", err)
	}
	return obj, nil
}

func (r *PostgresRepo) GetByHash(ctx context.Context, userID, sha256 string) (Object, error) {
	var obj Object
	row := r.pool.QueryRow(ctx, `
		SELECT `+selectColumns+`
		FROM vault_objects
		WHERE user_id = $1 AND sha256 = $2
	`, userID, sha256)
	if err := scanObject(row, &obj); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Object{}, ErrNotFound
		}
		return Object{}, fmt.Errorf("get vault object by hash: %w", err)
	}
	return obj, nil
}

func (r *PostgresRepo) Delete(ctx context.Context, userID string, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM vault_objects WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("delete vault object: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// RequeueInterrupted returns objects a previous process claimed but never finished.
// Safe because exactly one server process runs the ingest worker.
func (r *PostgresRepo) RequeueInterrupted(ctx context.Context) (int64, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE vault_objects SET processing_status = 'pending', next_attempt_at = NOW()
		WHERE processing_status = 'processing'
	`)
	if err != nil {
		return 0, fmt.Errorf("requeue interrupted objects: %w", err)
	}
	return tag.RowsAffected(), nil
}

func (r *PostgresRepo) Retry(ctx context.Context, userID string, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE vault_objects
		SET processing_status = 'pending', processing_error = '', attempts = 0, next_attempt_at = NOW()
		WHERE id = $1 AND user_id = $2 AND processing_status = 'failed'
	`, id, userID)
	if err != nil {
		return fmt.Errorf("retry vault object: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepo) List(ctx context.Context, filter ListFilter) ([]Object, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	conds := []string{"user_id = $1"}
	args := []any{filter.UserID}
	argIdx := 2

	if filter.Modality != "" {
		conds = append(conds, fmt.Sprintf("modality = $%d", argIdx))
		args = append(args, string(filter.Modality))
		argIdx++
	}

	orderBy := "recorded_at DESC, ingested_at DESC"
	if q := strings.TrimSpace(filter.Query); q != "" {
		tsquery := fmt.Sprintf("websearch_to_tsquery('english', $%d)", argIdx)
		if filter.MatchAny {
			// plainto_tsquery drops stopwords and ANDs the rest; swap to OR. NULL (no match) if empty.
			tsquery = fmt.Sprintf("NULLIF(replace(plainto_tsquery('english', $%d)::text, ' & ', ' | '), '')::tsquery", argIdx)
		}
		conds = append(conds, "search_vector @@ "+tsquery)
		orderBy = "ts_rank(search_vector, " + tsquery + ") DESC, recorded_at DESC"
		args = append(args, q)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM vault_objects
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, selectColumns, strings.Join(conds, " AND "), orderBy, argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list vault objects: %w", err)
	}
	defer rows.Close()

	var out []Object
	for rows.Next() {
		var obj Object
		if err := scanObject(rows, &obj); err != nil {
			return nil, fmt.Errorf("scan vault object: %w", err)
		}
		out = append(out, obj)
	}
	return out, rows.Err()
}

func (r *PostgresRepo) ClaimPendingForIngest(ctx context.Context, limit int) ([]Object, error) {
	if limit <= 0 {
		limit = 5
	}
	rows, err := r.pool.Query(ctx, `
		WITH next_jobs AS (
			SELECT id
			FROM vault_objects
			WHERE processing_status = 'pending' AND next_attempt_at <= NOW()
			ORDER BY (origin_surface LIKE 'import\_%') ASC, ingested_at ASC
			FOR UPDATE SKIP LOCKED
			LIMIT $1
		)
		UPDATE vault_objects v
		SET processing_status = 'processing', processing_error = ''
		FROM next_jobs
		WHERE v.id = next_jobs.id
		RETURNING `+prefixColumns("v."),
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("claim pending vault objects: %w", err)
	}
	defer rows.Close()

	var out []Object
	for rows.Next() {
		var obj Object
		if err := scanObject(rows, &obj); err != nil {
			return nil, fmt.Errorf("scan claimed vault object: %w", err)
		}
		out = append(out, obj)
	}
	return out, rows.Err()
}

func (r *PostgresRepo) MarkProcessed(ctx context.Context, id uuid.UUID, ext Extraction) error {
	patchJSON, err := json.Marshal(nonNilMap(ext.Metadata))
	if err != nil {
		return fmt.Errorf("marshal metadata patch: %w", err)
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE vault_objects
		SET
			title = CASE WHEN $2 <> '' AND title = '' THEN $2 ELSE title END,
			extracted_text = CASE WHEN $3 <> '' THEN $3 ELSE extracted_text END,
			metadata = metadata || $4::jsonb,
			storage_key = CASE WHEN storage_key = '' THEN $5 ELSE storage_key END,
			content_type = CASE WHEN content_type = '' THEN $6 ELSE content_type END,
			size_bytes = CASE WHEN size_bytes = 0 THEN $7 ELSE size_bytes END,
			processing_status = 'processed',
			processing_error = ''
		WHERE id = $1
	`, id, textx.Clean(strings.TrimSpace(ext.Title)), textx.Clean(strings.TrimSpace(ext.Text)), patchJSON,
		ext.StorageKey, ext.ContentType, ext.SizeBytes)
	if err != nil {
		return fmt.Errorf("mark vault object processed: %w", err)
	}
	return nil
}

// MarkFailed schedules another attempt with exponential backoff (1m, 4m, 16m) and only
// marks the object failed once MaxIngestAttempts is reached.
func (r *PostgresRepo) MarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE vault_objects
		SET attempts = attempts + 1,
			processing_status = CASE WHEN attempts + 1 >= $3 THEN 'failed' ELSE 'pending' END,
			next_attempt_at = NOW() + INTERVAL '1 minute' * power(4, attempts),
			processing_error = $2
		WHERE id = $1
	`, id, textx.Clean(textx.Truncate(errMsg, 1000)), MaxIngestAttempts)
	if err != nil {
		return fmt.Errorf("mark vault object failed: %w", err)
	}
	return nil
}

func (r *PostgresRepo) ListUndreamed(ctx context.Context, userID string, imported bool, limit int) ([]Object, error) {
	return r.queryObjects(ctx, `
		SELECT `+selectColumns+`
		FROM vault_objects
		WHERE user_id = $1
		  AND processing_status = 'processed'
		  AND dream_status = 'pending'
		  AND (origin_surface LIKE 'import\_%') = $2
		ORDER BY recorded_at DESC
		LIMIT $3
	`, userID, imported, limit)
}

func (r *PostgresRepo) ListDreamedSince(ctx context.Context, userID string, since time.Time, limit int) ([]Object, error) {
	return r.queryObjects(ctx, `
		SELECT `+selectColumns+`
		FROM vault_objects
		WHERE user_id = $1 AND dream_status = 'dreamed' AND dreamed_at > $2
		  AND origin_surface NOT LIKE 'import\_%'
		ORDER BY recorded_at DESC
		LIMIT $3
	`, userID, since, limit)
}

func (r *PostgresRepo) queryObjects(ctx context.Context, query string, args ...any) ([]Object, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query vault objects: %w", err)
	}
	defer rows.Close()

	var out []Object
	for rows.Next() {
		var obj Object
		if err := scanObject(rows, &obj); err != nil {
			return nil, fmt.Errorf("scan vault object: %w", err)
		}
		out = append(out, obj)
	}
	return out, rows.Err()
}

func (r *PostgresRepo) MarkDreamed(ctx context.Context, ids []uuid.UUID, status DreamStatus) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE vault_objects
		SET dream_status = $2, dreamed_at = NOW()
		WHERE id = ANY($1)
	`, ids, string(status))
	if err != nil {
		return fmt.Errorf("mark objects dreamed: %w", err)
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanObject(row scanner, obj *Object) error {
	var (
		modality   string
		procStatus string
		drmStatus  string
		metaRaw    []byte
	)
	err := row.Scan(
		&obj.ID, &obj.UserID, &obj.SHA256, &modality, &obj.OriginSurface,
		&obj.Title, &obj.RawText, &obj.ExtractedText, &obj.SourceURL,
		&obj.StorageKey, &obj.ContentType, &obj.SizeBytes, &metaRaw,
		&procStatus, &obj.ProcessingError, &drmStatus, &obj.DreamedAt,
		&obj.IngestedAt, &obj.RecordedAt, &obj.OccurredAt,
	)
	if err != nil {
		return err
	}
	obj.Modality = Modality(modality)
	obj.ProcessingStatus = ProcessingStatus(procStatus)
	obj.DreamStatus = DreamStatus(drmStatus)
	obj.Metadata = map[string]any{}
	if len(metaRaw) > 0 {
		_ = json.Unmarshal(metaRaw, &obj.Metadata)
	}
	return nil
}

func prefixColumns(prefix string) string {
	cols := []string{
		"id", "user_id", "sha256", "modality", "origin_surface",
		"title", "raw_text", "extracted_text", "source_url",
		"storage_key", "content_type", "size_bytes", "metadata",
		"processing_status", "processing_error", "dream_status", "dreamed_at",
		"ingested_at", "recorded_at", "occurred_at",
	}
	for i, c := range cols {
		cols[i] = prefix + c
	}
	return strings.Join(cols, ", ")
}

func nonNilMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}
