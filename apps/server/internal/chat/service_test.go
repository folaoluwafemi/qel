package chat

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/folabuilds/qel/server/internal/memory"
	"github.com/folabuilds/qel/server/internal/platform/llm"
	"github.com/folabuilds/qel/server/internal/vault"
	"github.com/google/uuid"
)

type fakeChatRepo struct {
	convs   map[uuid.UUID]Conversation
	msgs    map[uuid.UUID][]Message
	wrapped bool
}

func (f *fakeChatRepo) CreateConversation(_ context.Context, c Conversation) error {
	f.convs[c.ID] = c
	return nil
}
func (f *fakeChatRepo) GetConversation(_ context.Context, _ string, id uuid.UUID) (Conversation, error) {
	c, ok := f.convs[id]
	if !ok {
		return Conversation{}, ErrConversationNotFound
	}
	return c, nil
}
func (f *fakeChatRepo) ListConversations(context.Context, string, int) ([]Conversation, error) {
	return nil, nil
}
func (f *fakeChatRepo) TouchConversation(context.Context, uuid.UUID, string, string) error {
	return nil
}
func (f *fakeChatRepo) MarkConversationWrapped(context.Context, uuid.UUID) error {
	f.wrapped = true
	return nil
}
func (f *fakeChatRepo) AddMessage(_ context.Context, m Message) error {
	f.msgs[m.ConversationID] = append(f.msgs[m.ConversationID], m)
	return nil
}
func (f *fakeChatRepo) ListMessages(_ context.Context, id uuid.UUID, _ int) ([]Message, error) {
	return f.msgs[id], nil
}

type stubBank struct {
	recalled []memory.RecalledMemory
	retained []memory.MemoryItem
}

func (s *stubBank) Health(context.Context) error { return nil }
func (s *stubBank) Retain(_ context.Context, items []memory.MemoryItem) error {
	s.retained = append(s.retained, items...)
	return nil
}
func (s *stubBank) Recall(context.Context, string, int) ([]memory.RecalledMemory, error) {
	return s.recalled, nil
}
func (s *stubBank) Reflect(context.Context, string) (memory.Reflection, error) {
	return memory.Reflection{}, nil
}
func (s *stubBank) Forget(context.Context, string) error { return nil }

type stubLLM struct {
	reply        string
	lastMessages []llm.Message
}

func (s *stubLLM) Complete(_ context.Context, req llm.CompletionRequest) (string, error) {
	s.lastMessages = req.Messages
	return s.reply, nil
}
func (s *stubLLM) TranscribeAudio(context.Context, string, io.Reader) (string, error) {
	return "", nil
}
func (s *stubLLM) DescribeImage(context.Context, string, string, []byte) (string, error) {
	return "", nil
}
func (s *stubLLM) ChatModel() string  { return "test-chat" }
func (s *stubLLM) DreamModel() string { return "test-dream" }

func TestSendMessageGroundsInRecallAndDoesNotAutoRetain(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := &fakeChatRepo{convs: map[uuid.UUID]Conversation{}, msgs: map[uuid.UUID][]Message{}}
	bank := &stubBank{
		recalled: []memory.RecalledMemory{{
			Text:       "User is deploying Qel to Oracle OCI with R2 storage.",
			Context:    "project:qel-infra",
			DocumentID: "obj-1",
		}},
	}
	ai := &stubLLM{reply: "Your OCI + R2 plan is cleanly portable 【1†source】."}

	svc := NewService(repo, nil, bank, ai, logger)
	conv, err := svc.CreateConversation(context.Background(), "owner", "Infra check")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}

	turn, err := svc.SendMessage(context.Background(), "owner", conv.ID, "Where are we hosting Qel?")
	if err != nil {
		t.Fatalf("send message: %v", err)
	}
	if turn.AssistantMessage.RecalledCount != 1 || len(turn.AssistantMessage.Citations) != 1 {
		t.Fatalf("expected 1 citation from recall, got %+v", turn.AssistantMessage)
	}
	if len(bank.retained) != 0 {
		t.Fatalf("expected zero auto-retain calls on normal chat turn, got %d", len(bank.retained))
	}
	if !strings.Contains(ai.lastMessages[0].Content, "Oracle OCI") {
		t.Fatalf("expected recalled memory injected into system prompt")
	}

	// Explicit wrap-up retains one distilled fact.
	summary, err := svc.WrapConversation(context.Background(), "owner", conv.ID)
	if err != nil {
		t.Fatalf("wrap conversation: %v", err)
	}
	if summary == "" || len(bank.retained) != 1 || !repo.wrapped {
		t.Fatalf("expected explicit wrap to retain 1 fact, retained=%d wrapped=%v", len(bank.retained), repo.wrapped)
	}
	_ = vault.ModalityNote
}

func TestOnlyCitedSourcesAreReturned(t *testing.T) {
	sources := []Citation{{Index: 1}, {Index: 2}, {Index: 3}}
	reply, cited := citedSources("Yes [2]. Also 【3†L1】 and [9].", sources)
	if reply != "Yes [2]. Also [3] and [9]." || len(cited) != 2 || cited[0].Index != 2 || cited[1].Index != 3 {
		t.Fatalf("reply=%q cited=%+v", reply, cited)
	}
}

func TestGroupedCitationsAreSplit(t *testing.T) {
	reply, cited := citedSources("Burnt orange [1, 3]. In [1, 2026] no.", []Citation{{Index: 1}, {Index: 2}, {Index: 3}})
	if reply != "Burnt orange [1][3]. In [1, 2026] no." || len(cited) != 2 {
		t.Fatalf("reply=%q cited=%+v", reply, cited)
	}
}

func TestRecentWithinKeepsNewest(t *testing.T) {
	h := []Message{{Content: "aaaa"}, {Content: "bb"}, {Content: "cc"}}
	if got := recentWithin(h, 5); len(got) != 2 || got[0].Content != "bb" {
		t.Fatalf("got %+v", got)
	}
}
