package chat

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/folabuilds/qel/server/internal/memory"
	"github.com/folabuilds/qel/server/internal/platform/llm"
	"github.com/folabuilds/qel/server/internal/vault"
	"github.com/google/uuid"
)

type Service struct {
	repo      Repository
	vaultRepo vault.Repository
	bank      memory.Bank
	llm       llm.Client
	logger    *slog.Logger
}

func NewService(repo Repository, vaultRepo vault.Repository, bank memory.Bank, ai llm.Client, logger *slog.Logger) *Service {
	return &Service{
		repo:      repo,
		vaultRepo: vaultRepo,
		bank:      bank,
		llm:       ai,
		logger:    logger,
	}
}

func (s *Service) CreateConversation(ctx context.Context, userID, title string) (Conversation, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "New conversation"
	}
	now := time.Now().UTC()
	conv := Conversation{
		ID:        uuid.New(),
		UserID:    userID,
		Title:     title,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.CreateConversation(ctx, conv); err != nil {
		return Conversation{}, err
	}
	return conv, nil
}

func (s *Service) ListConversations(ctx context.Context, userID string, limit int) ([]Conversation, error) {
	return s.repo.ListConversations(ctx, userID, limit)
}

func (s *Service) GetConversationWithMessages(ctx context.Context, userID string, id uuid.UUID) (Conversation, []Message, error) {
	conv, err := s.repo.GetConversation(ctx, userID, id)
	if err != nil {
		return Conversation{}, nil, err
	}
	msgs, err := s.repo.ListMessages(ctx, conv.ID, 100)
	if err != nil {
		return Conversation{}, nil, err
	}
	return conv, msgs, nil
}

type TurnResult struct {
	UserMessage      Message `json:"user_message"`
	AssistantMessage Message `json:"assistant_message"`
}

// SendMessage runs hybrid fast retrieval (Hindsight recall + instant Vault full-text search)
// and generates a grounded reply without spamming automatic memory writes on every turn.
func (s *Service) SendMessage(ctx context.Context, userID string, conversationID uuid.UUID, content string) (TurnResult, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return TurnResult{}, fmt.Errorf("message content is required")
	}

	conv, err := s.repo.GetConversation(ctx, userID, conversationID)
	if err != nil {
		return TurnResult{}, err
	}

	history, err := s.repo.ListMessages(ctx, conv.ID, 20)
	if err != nil {
		return TurnResult{}, err
	}

	now := time.Now().UTC()
	userMsg := Message{
		ID:             uuid.New(),
		ConversationID: conv.ID,
		Role:           "user",
		Content:        content,
		Citations:      []Citation{},
		CreatedAt:      now,
	}
	if err := s.repo.AddMessage(ctx, userMsg); err != nil {
		return TurnResult{}, err
	}

	// 1. Fast Hindsight Recall (never slow Reflect during interactive chat).
	var citations []Citation
	var contextBlock strings.Builder

	if s.bank != nil {
		recalled, err := s.bank.Recall(ctx, content, 3072)
		if err != nil {
			s.logger.Warn("chat_hindsight_recall_failed", "err", err)
		} else if len(recalled) > 0 {
			contextBlock.WriteString("### Recalled From Qel Memory Bank\n")
			for _, m := range recalled {
				fmt.Fprintf(&contextBlock, "- [%s] %s\n", m.Context, m.Text)
				citations = append(citations, Citation{
					Source:     "hindsight",
					DocumentID: m.DocumentID,
					Title:      m.Context,
					Snippet:    clip(m.Text, 200),
				})
			}
			contextBlock.WriteString("\n")
		}
	}

	// 2. Hybrid Instant Vault Search (covers brand-new captures not dreamed yet).
	if s.vaultRepo != nil {
		matches, err := s.vaultRepo.List(ctx, vault.ListFilter{
			UserID: userID,
			Query:  content,
			Limit:  5,
		})
		if err == nil && len(matches) > 0 {
			contextBlock.WriteString("### Recent Direct Vault Matches\n")
			for _, obj := range matches {
				title := obj.Title
				if title == "" {
					title = string(obj.Modality)
				}
				snippet := clip(obj.EffectiveText(), 280)
				fmt.Fprintf(&contextBlock, "- [%s | %s | id:%s] %s\n", obj.Modality, title, obj.ID.String(), snippet)
				citations = append(citations, Citation{
					Source:     "vault",
					DocumentID: obj.ID.String(),
					Title:      title,
					Snippet:    clip(snippet, 200),
					URL:        obj.SourceURL,
				})
			}
		}
	}

	// 3. Build grounded prompt.
	systemPrompt := `You are Qel, a calm, sharp personal cognitive partner.
You have access to the user's Memory Bank (recalled durable facts) and recent Vault references below.
Ground your response in their actual references, taste, and history when relevant.
If a memory conflicts with what the user is saying right now, surface the tension honestly instead of guessing silently.
Keep responses clear, direct, and thoughtfully structured.`

	if contextBlock.Len() > 0 {
		systemPrompt += "\n\n" + contextBlock.String()
	}

	llmMessages := make([]llm.Message, 0, len(history)+2)
	llmMessages = append(llmMessages, llm.Message{Role: "system", Content: systemPrompt})
	for _, h := range history {
		llmMessages = append(llmMessages, llm.Message{Role: h.Role, Content: h.Content})
	}
	llmMessages = append(llmMessages, llm.Message{Role: "user", Content: content})

	replyText, err := s.llm.Complete(ctx, llm.CompletionRequest{
		Model:       s.llm.ChatModel(),
		Messages:    llmMessages,
		Temperature: 0.4,
	})
	if err != nil {
		return TurnResult{}, fmt.Errorf("generate chat reply: %w", err)
	}

	assistantMsg := Message{
		ID:             uuid.New(),
		ConversationID: conv.ID,
		Role:           "assistant",
		Content:        replyText,
		Citations:      citations,
		RecalledCount:  len(citations),
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.repo.AddMessage(ctx, assistantMsg); err != nil {
		return TurnResult{}, err
	}

	autoTitle := ""
	if conv.Title == "New conversation" {
		autoTitle = clip(content, 56)
	}
	_ = s.repo.TouchConversation(ctx, conv.ID, autoTitle, clip(replyText, 120))

	return TurnResult{
		UserMessage:      userMsg,
		AssistantMessage: assistantMsg,
	}, nil
}

// WrapConversation explicitly distills a finished conversation into 1 durable status fact
// in Hindsight (following the "save one short fact at wrap-up, never auto-capture every turn" rule).
func (s *Service) WrapConversation(ctx context.Context, userID string, conversationID uuid.UUID) (string, error) {
	conv, msgs, err := s.GetConversationWithMessages(ctx, userID, conversationID)
	if err != nil {
		return "", err
	}
	if len(msgs) == 0 {
		return "", fmt.Errorf("conversation has no messages to wrap up")
	}

	var transcript strings.Builder
	for _, m := range msgs {
		fmt.Fprintf(&transcript, "%s: %s\n", strings.ToUpper(m.Role), clip(m.Content, 800))
	}

	summary, err := s.llm.Complete(ctx, llm.CompletionRequest{
		Model: s.llm.DreamModel(),
		Messages: []llm.Message{
			{
				Role:    "system",
				Content: "Distill this conversation into ONE concise durable memory note (2 to 4 sentences) capturing concrete decisions, shifts in thinking, preferences, or next steps. Skip filler.",
			},
			{
				Role:    "user",
				Content: transcript.String(),
			},
		},
		Temperature: 0.2,
	})
	if err != nil {
		return "", fmt.Errorf("summarize conversation for wrap-up: %w", err)
	}

	ctxLabel := memory.NormalizeContext("conversation:"+conv.Title, "conversation:qel-chat")
	if err := s.bank.Retain(ctx, []memory.MemoryItem{{
		Content:    summary,
		Context:    ctxLabel,
		Timestamp:  time.Now().UTC(),
		DocumentID: conv.ID.String(),
		Tags:       []string{"conversation_wrap"},
	}}); err != nil {
		return "", fmt.Errorf("retain wrap-up fact: %w", err)
	}

	_ = s.repo.MarkConversationWrapped(ctx, conv.ID)
	return summary, nil
}

func clip(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return strings.TrimSpace(s[:max]) + "..."
}
