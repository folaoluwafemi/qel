package chat

import (
	"context"
	"encoding/json"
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

func (r *PostgresRepo) CreateConversation(ctx context.Context, c Conversation) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO conversations (id, user_id, title, last_message_preview, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, c.ID, c.UserID, c.Title, c.LastMessagePreview, c.CreatedAt, c.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create conversation: %w", err)
	}
	return nil
}

func (r *PostgresRepo) GetConversation(ctx context.Context, userID string, id uuid.UUID) (Conversation, error) {
	var c Conversation
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, title, last_message_preview, last_dreamed_at, created_at, updated_at
		FROM conversations
		WHERE id = $1 AND user_id = $2
	`, id, userID).Scan(
		&c.ID, &c.UserID, &c.Title, &c.LastMessagePreview, &c.LastDreamedAt, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Conversation{}, ErrConversationNotFound
		}
		return Conversation{}, fmt.Errorf("get conversation: %w", err)
	}
	return c, nil
}

func (r *PostgresRepo) ListConversations(ctx context.Context, userID string, limit int) ([]Conversation, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, title, last_message_preview, last_dreamed_at, created_at, updated_at
		FROM conversations
		WHERE user_id = $1
		ORDER BY updated_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
	}
	defer rows.Close()

	var out []Conversation
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(
			&c.ID, &c.UserID, &c.Title, &c.LastMessagePreview, &c.LastDreamedAt, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *PostgresRepo) TouchConversation(ctx context.Context, id uuid.UUID, title, preview string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE conversations
		SET
			title = CASE WHEN $2 <> '' AND title = 'New conversation' THEN $2 ELSE title END,
			last_message_preview = $3,
			updated_at = NOW()
		WHERE id = $1
	`, id, title, preview)
	if err != nil {
		return fmt.Errorf("touch conversation: %w", err)
	}
	return nil
}

func (r *PostgresRepo) MarkConversationWrapped(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE conversations
		SET last_dreamed_at = NOW()
		WHERE id = $1
	`, id)
	if err != nil {
		return fmt.Errorf("mark conversation wrapped: %w", err)
	}
	return nil
}

func (r *PostgresRepo) AddMessage(ctx context.Context, m Message) error {
	citBytes, err := json.Marshal(m.Citations)
	if err != nil {
		return fmt.Errorf("marshal citations: %w", err)
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO messages (id, conversation_id, role, content, citations, recalled_count, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, m.ID, m.ConversationID, m.Role, m.Content, citBytes, m.RecalledCount, m.CreatedAt)
	if err != nil {
		return fmt.Errorf("add message: %w", err)
	}
	return nil
}

// ListMessages returns the most recent messages in chronological order.
func (r *PostgresRepo) ListMessages(ctx context.Context, conversationID uuid.UUID, limit int) ([]Message, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
		SELECT * FROM (
			SELECT id, conversation_id, role, content, citations, recalled_count, created_at
			FROM messages
			WHERE conversation_id = $1
			ORDER BY created_at DESC
			LIMIT $2
		) latest
		ORDER BY created_at ASC
	`, conversationID, limit)
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()

	var out []Message
	for rows.Next() {
		var m Message
		var citRaw []byte
		if err := rows.Scan(
			&m.ID, &m.ConversationID, &m.Role, &m.Content, &citRaw, &m.RecalledCount, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		m.Citations = []Citation{}
		if len(citRaw) > 0 {
			_ = json.Unmarshal(citRaw, &m.Citations)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
