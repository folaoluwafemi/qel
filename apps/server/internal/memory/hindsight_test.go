package memory

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestNormalizeContextRejectsGeneralAndEmpty(t *testing.T) {
	if got := NormalizeContext("general", "source:youtube"); got != "source:youtube" {
		t.Fatalf("expected fallback for general, got %q", got)
	}
	if got := NormalizeContext("  GENERAL ", ""); got != "qel:personal-vault" {
		t.Fatalf("expected default context, got %q", got)
	}
	if got := NormalizeContext("project:qel", "fallback"); got != "project:qel" {
		t.Fatalf("expected specific context preserved, got %q", got)
	}
}

func TestHindsightClientOperations(t *testing.T) {
	var seenPath, seenAuth string
	var seenRetainBody map[string]any

	client := NewHindsightClient("http://hindsight.local:8888", "qel", "secret-token")
	client.http = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			seenPath = r.URL.Path
			seenAuth = r.Header.Get("Authorization")

			status := http.StatusOK
			body := `{"status":"ok"}`
			switch r.URL.Path {
			case "/v1/default/banks/qel/memories":
				_ = json.NewDecoder(r.Body).Decode(&seenRetainBody)
			case "/v1/default/banks/qel/memories/recall":
				body = `{"results":[{"id":"m1","text":"User prefers Go backend","context":"project:qel","document_id":"doc-1"}]}`
			case "/v1/default/banks/qel/reflect":
				body = `{"text":"You converged on a Go backend with Hindsight."}`
			default:
				status = http.StatusNotFound
			}
			return &http.Response{
				StatusCode: status,
				Body:       io.NopCloser(bytes.NewBufferString(body)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	err := client.Retain(context.Background(), []MemoryItem{{
		Content:    "User prefers Go backend with feature-first structure.",
		Context:    "general", // must be normalized away from "general"
		Timestamp:  time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC),
		DocumentID: "doc-1",
	}})
	if err != nil {
		t.Fatalf("retain failed: %v", err)
	}
	if seenPath != "/v1/default/banks/qel/memories" || seenAuth != "Bearer secret-token" {
		t.Fatalf("unexpected retain request: path=%q auth=%q", seenPath, seenAuth)
	}
	items := seenRetainBody["items"].([]any)
	first := items[0].(map[string]any)
	if first["context"] == "general" || first["context"] == "" {
		t.Fatalf("expected non-general context, got %v", first["context"])
	}

	recalled, err := client.Recall(context.Background(), "backend language", 2048)
	if err != nil {
		t.Fatalf("recall failed: %v", err)
	}
	if len(recalled) != 1 || recalled[0].DocumentID != "doc-1" {
		t.Fatalf("unexpected recall output: %+v", recalled)
	}

	refl, err := client.Reflect(context.Background(), "summarize decisions")
	if err != nil {
		t.Fatalf("reflect failed: %v", err)
	}
	if refl.Text == "" {
		t.Fatalf("expected non-empty reflection text")
	}
}

func TestCertaintySurvivesRetainAndRecall(t *testing.T) {
	var sent map[string]any
	c := NewHindsightClient("http://h", "qel", "")
	c.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/v1/default/banks/qel/memories" {
			_ = json.NewDecoder(r.Body).Decode(&sent)
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(bytes.NewBufferString(`{
			"results":[
				{"id":"o","text":"Likes warm rooms","tags":["certainty:inferred"],"proof_count":3,"source_fact_ids":["a","b"]},
				{"id":"x","text":"Old","tags":null}],
			"source_facts":{
				"a":{"id":"a","text":"","document_id":"old","occurred_start":"2026-01-01"},
				"b":{"id":"b","text":"","document_id":"new","mentioned_at":"2026-05-01"}}}`))}, nil
	})}
	if err := c.Retain(context.Background(), []MemoryItem{{Content: "x", Context: "c", Certainty: "nonsense"}}); err != nil {
		t.Fatal(err)
	}
	if tags := sent["items"].([]any)[0].(map[string]any)["tags"].([]any); len(tags) != 1 || tags[0] != "certainty:inferred" {
		t.Fatalf("an unknown label must weaken to inferred and be the only tag, got %v", tags)
	}
	got, err := c.Recall(context.Background(), "q", 100)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Certainty != Inferred || got[0].ProofCount != 3 || got[0].DocumentID != "new" || got[0].OccurredAt != "2026-05-01" || got[1].Certainty != "" {
		t.Fatalf("got %+v", got)
	}
}
