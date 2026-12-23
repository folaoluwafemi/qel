package chat

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/folabuilds/qel/server/internal/platform/db"
	"github.com/google/uuid"
)

// Needs a throwaway database: QEL_TEST_DATABASE_URL=postgres://... go test ./internal/chat
func TestMemoryCursorAgainstPostgres(t *testing.T) {
	url := os.Getenv("QEL_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("QEL_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	repo, user, id := NewPostgresRepo(pool), "t-"+uuid.NewString(), uuid.New()
	past := time.Now().UTC().Add(-time.Hour)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	say := func(role, text string, at time.Time) {
		t.Helper()
		must(repo.AddMessage(ctx, Message{ID: uuid.New(), ConversationID: id, Role: role, Content: text, CreatedAt: at}))
	}
	next := func(quietSince time.Time) *Unremembered {
		t.Helper()
		u, err := repo.NextUnremembered(ctx, user, quietSince)
		must(err)
		return u
	}
	quiet := func() time.Time { return time.Now().UTC().Add(-20 * time.Minute) }

	must(repo.CreateConversation(ctx, Conversation{ID: id, UserID: user, Title: "t", CreatedAt: past, UpdatedAt: past}))
	say("user", "one", past)
	say("assistant", "two", past)
	first := next(quiet())
	if first == nil || len(first.Messages) != 2 || first.AfterSeq != 0 {
		t.Fatalf("first pass: %+v", first)
	}

	// A message lands mid-pass, even with an older clock than the ones already read.
	say("user", "three", past.Add(-time.Minute))
	kept, err := repo.AdvanceMemory(ctx, id, first.Messages[1].Seq)
	must(err)
	second := next(quiet())
	if !kept || second == nil || len(second.Messages) != 1 || second.Messages[0].Content != "three" {
		t.Fatalf("the mid-pass message was skipped or old ones were re-read: %+v", second)
	}
	if MemoryDocID(id, first.AfterSeq) == MemoryDocID(id, second.AfterSeq) {
		t.Fatal("passes must not share a document id")
	}

	say("user", "just now", time.Now().UTC())
	if next(quiet()) != nil {
		t.Fatal("a live conversation must be left alone")
	}

	must(repo.TrackMemoryDoc(ctx, id, "chat:a"))
	must(repo.TrackMemoryDoc(ctx, id, "chat:a"))
	must(repo.SetRemember(ctx, user, id, false))
	if next(time.Now().Add(time.Hour)) != nil {
		t.Fatal("an opted-out conversation must not be read")
	}
	if kept, _ := repo.AdvanceMemory(ctx, id, 99); kept {
		t.Fatal("a pass must learn that the user opted out")
	}
	docs, err := repo.DocsToForget(ctx, user)
	must(err)
	if len(docs[id]) != 1 {
		t.Fatalf("docs to forget: %v", docs)
	}
	must(repo.ForgotDoc(ctx, id, "chat:a"))
	must(repo.SetRemember(ctx, user, id, true))
	if again := next(time.Now().Add(time.Hour)); again == nil || again.AfterSeq != 0 || len(again.Messages) != 4 {
		t.Fatalf("opting back in should relearn the whole chat: %+v", again)
	}
}
