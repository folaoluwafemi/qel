package chat

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const memoryDocPrefix = "chat:"

// MemoryDocID names the memories learned from one pass over a conversation. Hindsight replaces
// a document when its id is reused, so each pass needs its own; keying it by where the pass
// started means a retried pass overwrites itself instead of duplicating.
func MemoryDocID(conversationID uuid.UUID, afterSeq int64) string {
	return fmt.Sprintf("%s%s:%d", memoryDocPrefix, conversationID, afterSeq)
}

// conversationFromDoc returns the conversation a memory document came from, or "".
func conversationFromDoc(documentID string) string {
	rest, ok := strings.CutPrefix(documentID, memoryDocPrefix)
	if !ok {
		return ""
	}
	id, _, _ := strings.Cut(rest, ":")
	return id
}

// Unremembered is a finished stretch of conversation nothing has been learned from yet.
type Unremembered struct {
	ConversationID uuid.UUID
	Title          string
	AfterSeq       int64
	Failures       int
	Messages       []Message
}

// NextUnremembered returns the longest-waiting conversation that has gone quiet with new
// words from the user in it, or nil.
func (r *PostgresRepo) NextUnremembered(ctx context.Context, userID string, quietSince time.Time) (*Unremembered, error) {
	var u Unremembered
	err := r.pool.QueryRow(ctx, `
		SELECT c.id, c.title, c.remembered_seq, c.memory_failures
		FROM conversations c
		WHERE c.user_id = $1 AND c.remember
		  AND EXISTS (SELECT 1 FROM messages m WHERE m.conversation_id = c.id AND m.seq > c.remembered_seq AND m.role = 'user')
		  AND NOT EXISTS (SELECT 1 FROM messages m WHERE m.conversation_id = c.id AND m.created_at > $2)
		ORDER BY c.updated_at ASC
		LIMIT 1
	`, userID, quietSince).Scan(&u.ConversationID, &u.Title, &u.AfterSeq, &u.Failures)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find unremembered conversation: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, role, content, created_at, seq
		FROM messages
		WHERE conversation_id = $1 AND seq > $2
		ORDER BY seq ASC
		LIMIT 200
	`, u.ConversationID, u.AfterSeq)
	if err != nil {
		return nil, fmt.Errorf("read unremembered messages: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		m := Message{ConversationID: u.ConversationID}
		if err := rows.Scan(&m.ID, &m.Role, &m.Content, &m.CreatedAt, &m.Seq); err != nil {
			return nil, err
		}
		u.Messages = append(u.Messages, m)
	}
	return &u, rows.Err()
}

// TrackMemoryDoc records a document before it is written, so a crash can't leave one behind
// that opting out would miss.
func (r *PostgresRepo) TrackMemoryDoc(ctx context.Context, id uuid.UUID, documentID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE conversations SET memory_docs = array_append(memory_docs, $2)
		WHERE id = $1 AND NOT ($2 = ANY(memory_docs))
	`, id, documentID)
	if err != nil {
		return fmt.Errorf("track memory document: %w", err)
	}
	return nil
}

// AdvanceMemory moves the cursor. It reports false if the user opted out during the pass, in
// which case whatever the pass wrote must be forgotten.
func (r *PostgresRepo) AdvanceMemory(ctx context.Context, id uuid.UUID, throughSeq int64) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE conversations
		SET remembered_seq = $2, last_dreamed_at = NOW(), memory_failures = 0
		WHERE id = $1 AND remember
	`, id, throughSeq)
	if err != nil {
		return false, fmt.Errorf("advance chat memory: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *PostgresRepo) CountMemoryFailure(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE conversations SET memory_failures = memory_failures + 1 WHERE id = $1`, id)
	return err
}

// SetRemember turns memory on or off. Either way the cursor returns to the start: turning it
// back on should learn from the whole conversation again, since opting out forgot it.
func (r *PostgresRepo) SetRemember(ctx context.Context, userID string, id uuid.UUID, remember bool) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE conversations
		SET remember = $3, memory_failures = 0,
			remembered_seq = CASE WHEN remember = $3 THEN remembered_seq ELSE 0 END,
			last_dreamed_at = CASE WHEN $3 THEN last_dreamed_at ELSE NULL END
		WHERE id = $1 AND user_id = $2
	`, id, userID, remember)
	if err != nil {
		return fmt.Errorf("set conversation memory: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrConversationNotFound
	}
	return nil
}

// DocsToForget maps opted-out conversations to memories that still need deleting.
func (r *PostgresRepo) DocsToForget(ctx context.Context, userID string) (map[uuid.UUID][]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, memory_docs FROM conversations
		WHERE user_id = $1 AND NOT remember AND cardinality(memory_docs) > 0
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list memories to forget: %w", err)
	}
	defer rows.Close()
	out := map[uuid.UUID][]string{}
	for rows.Next() {
		var id uuid.UUID
		var docs []string
		if err := rows.Scan(&id, &docs); err != nil {
			return nil, err
		}
		out[id] = docs
	}
	return out, rows.Err()
}

func (r *PostgresRepo) ForgotDoc(ctx context.Context, id uuid.UUID, documentID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE conversations SET memory_docs = array_remove(memory_docs, $2) WHERE id = $1`, id, documentID)
	return err
}
