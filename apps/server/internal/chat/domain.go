package chat

import (
	"context"
	"errors"
	"time"

	"github.com/folabuilds/qel/server/internal/memory"
	"github.com/google/uuid"
)

var (
	ErrConversationNotFound = errors.New("conversation not found")
	ErrEmptyMessage         = errors.New("message is empty")
)

type Citation struct {
	Index      int    `json:"index"`                 // the [n] marker used in the reply
	Source     string `json:"source"`                // "hindsight" | "vault"
	DocumentID string `json:"document_id,omitempty"` // vault_object_id if linked
	Title      string `json:"title,omitempty"`
	Snippet    string `json:"snippet"`
	URL        string `json:"url,omitempty"`
	// ConversationID is set instead of DocumentID when the memory came from a chat.
	ConversationID string           `json:"conversation_id,omitempty"`
	Certainty      memory.Certainty `json:"certainty,omitempty"`
	ProofCount     int              `json:"proof_count,omitempty"`
}

type Conversation struct {
	ID                 uuid.UUID  `json:"id"`
	UserID             string     `json:"user_id"`
	Title              string     `json:"title"`
	LastMessagePreview string     `json:"last_message_preview"`
	LastDreamedAt      *time.Time `json:"last_dreamed_at,omitempty"`
	Remember           bool       `json:"remember"`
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
	Seq            int64      `json:"-"` // insert order; the chat memory cursor
}

type Repository interface {
	CreateConversation(ctx context.Context, c Conversation) error
	GetConversation(ctx context.Context, userID string, id uuid.UUID) (Conversation, error)
	ListConversations(ctx context.Context, userID string, limit int) ([]Conversation, error)
	TouchConversation(ctx context.Context, id uuid.UUID, title, preview string) error
	SetRemember(ctx context.Context, userID string, id uuid.UUID, remember bool) error
	DocsToForget(ctx context.Context, userID string) (map[uuid.UUID][]string, error)
	ForgotDoc(ctx context.Context, id uuid.UUID, documentID string) error
	AddMessage(ctx context.Context, m Message) error
	ListMessages(ctx context.Context, conversationID uuid.UUID, limit int) ([]Message, error)
}
