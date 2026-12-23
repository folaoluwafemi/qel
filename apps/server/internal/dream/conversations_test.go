package dream

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/folabuilds/qel/server/internal/chat"
	"github.com/folabuilds/qel/server/internal/memory"
	"github.com/folabuilds/qel/server/internal/platform/llm"
	"github.com/folabuilds/qel/server/internal/vault"
	"github.com/google/uuid"
)

type fakeChats struct {
	next     *chat.Unremembered
	optedOut bool
	through  int64
	tracked  []string
	forgot   []string
}

func (f *fakeChats) NextUnremembered(context.Context, string, time.Time) (*chat.Unremembered, error) {
	return f.next, nil
}
func (f *fakeChats) TrackMemoryDoc(_ context.Context, _ uuid.UUID, doc string) error {
	f.tracked = append(f.tracked, doc)
	return nil
}
func (f *fakeChats) AdvanceMemory(_ context.Context, _ uuid.UUID, through int64) (bool, error) {
	f.next = nil
	if f.optedOut {
		return false, nil
	}
	f.through = through
	return true, nil
}
func (f *fakeChats) CountMemoryFailure(context.Context, uuid.UUID) error {
	f.next.Failures++
	return nil
}
func (f *fakeChats) DocsToForget(context.Context, string) (map[uuid.UUID][]string, error) {
	return nil, nil
}
func (f *fakeChats) ForgotDoc(_ context.Context, _ uuid.UUID, doc string) error {
	f.forgot = append(f.forgot, doc)
	return nil
}

func quietChat() *chat.Unremembered {
	return &chat.Unremembered{ConversationID: uuid.New(), Title: "Studio", AfterSeq: 7, Messages: []chat.Message{
		{Seq: 8, Role: "user", Content: "I've decided: burnt orange for the studio."},
		{Seq: 9, Role: "assistant", Content: "Great. You clearly love minimalism."},
	}}
}

func chatService(c *fakeChats, bank *fakeBank, ai llm.Client) *Service {
	return NewService(&fakeDreamRepo{}, &fakeVaultRepo{}, bank, c, ai, 8, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestOnlyTheUsersWordsBecomeMemories(t *testing.T) {
	c, bank := &fakeChats{next: quietChat()}, &fakeBank{}
	id := c.next.ConversationID
	ai := &scriptedLLM{replies: []string{`{"facts":[
		{"content":"The user chose burnt orange for the studio.","context":"project:studio","source":1,"quote":"decided: burnt orange","certainty":"stated"},
		{"content":"The user loves minimalism.","context":"taste:design","source":2,"quote":"You clearly love minimalism","certainty":"stated"},
		{"content":"The user loves minimalism.","context":"taste:design","source":1,"quote":"You clearly love minimalism","certainty":"stated"},
		{"content":"No quote.","context":"x","source":1,"quote":"","certainty":"stated"}]}`}}
	if err := chatService(c, bank, ai).RememberChats(context.Background(), "owner", time.Minute); err != nil {
		t.Fatal(err)
	}
	if len(bank.retained) != 1 || bank.retained[0].Certainty != memory.Stated || bank.retained[0].DocumentID != chat.MemoryDocID(id, 7) {
		t.Fatalf("retained %+v", bank.retained)
	}
	if c.through != 9 || c.tracked[0] != chat.MemoryDocID(id, 7) || len(ai.prompts) != 1 {
		t.Fatalf("through=%d tracked=%v requests=%d", c.through, c.tracked, len(ai.prompts))
	}
}

func TestLongChatAdvancesOnlyPastWhatWasRead(t *testing.T) {
	c := &fakeChats{next: quietChat()}
	c.next.Messages = nil
	for i := range 10 {
		c.next.Messages = append(c.next.Messages, chat.Message{Seq: int64(i + 1), Role: "user", Content: strings.Repeat("word ", 700)})
	}
	if err := chatService(c, &fakeBank{}, &scriptedLLM{replies: []string{`{"facts":[]}`}}).RememberChats(context.Background(), "owner", time.Minute); err != nil {
		t.Fatal(err)
	}
	if c.through < 1 || c.through >= 10 {
		t.Fatalf("cursor moved to %d; unread messages would be lost", c.through)
	}
}

func TestProviderFailureKeepsChatQueuedAndBacksOff(t *testing.T) {
	c, bank := &fakeChats{next: quietChat()}, &fakeBank{}
	ai := &scriptedLLM{errs: []error{&llm.StatusError{Code: 429}}, replies: []string{`{"facts":[]}`}}
	svc := chatService(c, bank, ai)
	if err := svc.RememberChats(context.Background(), "owner", time.Minute); err == nil || c.next == nil || c.next.Failures != 0 {
		t.Fatalf("err=%v next=%v", err, c.next)
	}
	if err := svc.RememberChats(context.Background(), "owner", time.Minute); err != nil || len(ai.prompts) != 1 {
		t.Fatalf("should wait before spending quota again: err=%v requests=%d", err, len(ai.prompts))
	}
}

func TestBadOutputCannotBlockTheQueue(t *testing.T) {
	c := &fakeChats{next: quietChat()}
	svc := chatService(c, &fakeBank{}, &scriptedLLM{replies: []string{"not json"}})
	for range maxChatFailures {
		svc.chatRetryAt = time.Time{}
		_ = svc.RememberChats(context.Background(), "owner", time.Minute)
	}
	if c.through != 9 {
		t.Fatalf("expected the chat to be passed over, cursor=%d", c.through)
	}
}

func TestOptingOutMidPassForgetsTheResult(t *testing.T) {
	c := &fakeChats{next: quietChat(), optedOut: true}
	ai := &scriptedLLM{replies: []string{`{"facts":[{"content":"x","context":"c","source":1,"quote":"burnt orange"}]}`}}
	if err := chatService(c, &fakeBank{}, ai).RememberChats(context.Background(), "owner", time.Minute); err != nil {
		t.Fatal(err)
	}
	if len(c.forgot) != 1 {
		t.Fatal("memories written after opting out must be deleted")
	}
}

func TestCertaintyNeverExceedsItsSource(t *testing.T) {
	note, pdf := vault.Object{Modality: vault.ModalityNote}, vault.Object{Modality: vault.ModalityPDF}
	annotated := vault.Object{Modality: vault.ModalityLink, RawText: "I'm going with this one"}
	for _, tc := range []struct {
		label    string
		src      vault.Object
		imported bool
		want     memory.Certainty
	}{
		{"stated", note, false, memory.Stated},
		{"tentative", note, false, memory.Tentative},
		{"stated", pdf, false, memory.Sourced},
		{"stated", annotated, false, memory.Stated},
		{"stated", note, true, memory.Inferred},
		{"", note, false, memory.Inferred},
	} {
		if got := captureCertainty(tc.label, tc.src, tc.imported); got != tc.want {
			t.Errorf("%q %s imported=%v: got %s want %s", tc.label, tc.src.Modality, tc.imported, got, tc.want)
		}
	}
}
