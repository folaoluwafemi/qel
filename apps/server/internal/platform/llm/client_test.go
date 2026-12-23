package llm

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type rt func(*http.Request) (*http.Response, error)

func (f rt) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Artifacts must be read by Groq and thinking done by the other provider, each with its own key.
func TestProvidersAreSplitByRole(t *testing.T) {
	var seen []string
	c := NewHTTPClient(Options{BaseURL: "https://think.test/v1/", APIKey: "think", ChatModel: "chat", GroqAPIKey: "groq", WhisperModel: "whisper", VisionModel: "vision"})
	c.http = &http.Client{Transport: rt(func(r *http.Request) (*http.Response, error) {
		seen = append(seen, r.URL.Host+" "+strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(bytes.NewBufferString(
			`{"text":"ok","choices":[{"message":{"content":"ok"}}],"data":[{"id":"models/chat"},{"id":"whisper"},{"id":"vision"}]}`))}, nil
	})}
	ctx := context.Background()
	_, e1 := c.Complete(ctx, CompletionRequest{})
	_, e2 := c.DescribeImage(ctx, "p", "image/jpeg", []byte("x"))
	_, e3 := c.TranscribeAudio(ctx, "a.m4a", strings.NewReader("x"))
	e4, e5 := c.CheckModels(ctx), c.CheckReaders(ctx)
	for _, err := range []error{e1, e2, e3, e4, e5} {
		if err != nil {
			t.Fatal(err)
		}
	}
	want := "think.test think,api.groq.com groq,api.groq.com groq,think.test think,api.groq.com groq"
	if got := strings.Join(seen, ","); got != want {
		t.Fatalf("got %s", got)
	}
}

func TestBadKeyIsNotBadInput(t *testing.T) {
	if IsBadInput(&StatusError{Code: 400, Body: "API key not valid"}) {
		t.Fatal("a bad key must leave captures queued, not mark them unreadable")
	}
	if !IsBadInput(&StatusError{Code: 400, Body: `{"code":"json_validate_failed"}`}) || !IsBadInput(&StatusError{Code: 413}) {
		t.Fatal("content failures should still be isolated")
	}
}

func TestFallsBackOnlyForModelTrouble(t *testing.T) {
	run := func(status int) (string, error, int) {
		calls := 0
		c := NewHTTPClient(Options{BaseURL: "https://think.test", APIKey: "k", ChatModel: "a", FallbackModels: []string{"a", "b"}})
		c.http = &http.Client{Transport: rt(func(r *http.Request) (*http.Response, error) {
			calls++
			body, _ := io.ReadAll(r.Body)
			code := status
			if strings.Contains(string(body), `"model":"b"`) {
				code = 200
			}
			return &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"from b"}}]}`))}, nil
		})}
		text, err := c.Complete(context.Background(), CompletionRequest{})
		return text, err, calls
	}
	for _, status := range []int{429, 503, 404} {
		if text, err, calls := run(status); err != nil || text != "from b" || calls != 2 {
			t.Fatalf("%d: text=%q err=%v calls=%d", status, text, err, calls)
		}
	}
	if _, err, calls := run(400); err == nil || calls != 1 {
		t.Fatalf("a bad key must fail at once: err=%v calls=%d", err, calls)
	}
}
