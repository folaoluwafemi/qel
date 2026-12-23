package chat

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrConversationNotFound = errors.New("conversation not found")
	ErrEmptyMessage         = errors.New("nothing to send or save yet")
)

type Citation struct {
	Index      int    `json:"index"`                 // the [n] marker used in the reply
	Source     string `json:"source"`                // "hindsight" | "vault"
	DocumentID string `json:"document_id,omitempty"` // vault_object_id if linked
	Title      string `json:"title,omitempty"`
	Snippet    string `json:"snippet"`
	URL        string `json:"url,omitempty"`
}

type Conversation struct {
	ID                 uuid.UUID  `json:"id"`
	UserID             string     `json:"user_id"`
	Title              string     `json:"title"`
	LastMessagePreview string     `json:"last_message_preview"`
	LastDreamedAt      *time.Time `json:"last_dreamed_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type Message struct {
	ID             uuid.UUID  `json:"id"`
	ConversationID uuid.UUID  `json:"conversation_id"`
	Role           string     `json:"role"` // "user" | "assistant"
	Content        string     `json:"content"`
	Citations      []Citation `json:"citations"`
	RecalledCount  int        `json:"recalled_count"`
	CreatedAt      time.Time  `json:"created_at"`
}

type Repository interface {
	CreateConversation(ctx context.Context, c Conversation) error
	GetConversation(ctx context.Context, userID string, id uuid.UUID) (Conversation, error)
	ListConversations(ctx context.Context, userID string, limit int) ([]Conversation, error)
	TouchConversation(ctx context.Context, id uuid.UUID, title, preview string) error
	MarkConversationWrapped(ctx context.Context, id uuid.UUID) error
	AddMessage(ctx context.Context, m Message) error
	ListMessages(ctx context.Context, conversationID uuid.UUID, limit int) ([]Message, error)
}
