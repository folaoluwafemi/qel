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
	convs map[uuid.UUID]Conversation
	msgs  map[uuid.UUID][]Message
	docs  map[uuid.UUID][]string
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
func (f *fakeChatRepo) SetRemember(_ context.Context, _ string, id uuid.UUID, on bool) error {
	c := f.convs[id]
	c.Remember = on
	f.convs[id] = c
	return nil
}
func (f *fakeChatRepo) DocsToForget(context.Context, string) (map[uuid.UUID][]string, error) {
	return f.docs, nil
}
func (f *fakeChatRepo) ForgotDoc(_ context.Context, id uuid.UUID, _ string) error {
	delete(f.docs, id)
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
	recalled  []memory.RecalledMemory
	retained  []memory.MemoryItem
	forgotten []string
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
func (s *stubBank) Forget(_ context.Context, doc string) error {
	s.forgotten = append(s.forgotten, doc)
	return nil
}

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

func TestOptingOutForgetsWhatWasLearned(t *testing.T) {
	id := uuid.New()
	doc := MemoryDocID(id, 0)
	repo := &fakeChatRepo{convs: map[uuid.UUID]Conversation{id: {ID: id, Remember: true}}, docs: map[uuid.UUID][]string{id: {doc}}}
	bank := &stubBank{}
	svc := NewService(repo, nil, bank, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	conv, err := svc.SetRemember(context.Background(), "owner", id, false)
	if err != nil || conv.Remember || len(bank.forgotten) != 1 || bank.forgotten[0] != doc {
		t.Fatalf("conv=%+v err=%v forgotten=%v", conv, err, bank.forgotten)
	}
}

func TestMemoriesReachTheModelWithTheirCertainty(t *testing.T) {
	conv := uuid.New()
	bank := &stubBank{recalled: []memory.RecalledMemory{
		{Text: "Studio is burnt orange.", Certainty: memory.Stated, DocumentID: MemoryDocID(conv, 4)},
		{Text: "Likes warm rooms.", Certainty: memory.Inferred, ProofCount: 6},
	}}
	sources, block := NewService(nil, nil, bank, nil, slog.New(slog.NewTextHandler(io.Discard, nil))).retrieve(context.Background(), "owner", "studio")
	for _, want := range []string{"the user said this", "your guess from their behaviour, never said by them; seen 6 times"} {
		if !strings.Contains(block, want) {
			t.Errorf("missing %q in %s", want, block)
		}
	}
	if sources[0].ConversationID != conv.String() || sources[0].DocumentID != "" || sources[1].ProofCount != 6 {
		t.Fatalf("citations: %+v", sources)
	}
}
