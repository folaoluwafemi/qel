package memory

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// HindsightClient talks to a self-hosted Vectorize Hindsight server over HTTP.
type HindsightClient struct {
	baseURL string
	bankID  string
	token   string
	http    *http.Client
}

func NewHindsightClient(baseURL, bankID, token string) *HindsightClient {
	return &HindsightClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		bankID:  strings.TrimSpace(bankID),
		token:   strings.TrimSpace(token),
		http:    &http.Client{Timeout: 180 * time.Second},
	}
}

func (c *HindsightClient) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return err
	}
	c.applyAuth(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("hindsight health: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("hindsight health status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

func (c *HindsightClient) Retain(ctx context.Context, items []MemoryItem) error {
	if len(items) == 0 {
		return nil
	}

	type wireEntity struct {
		Text string `json:"text"`
	}
	type wireItem struct {
		Content    string       `json:"content"`
		Context    string       `json:"context"`
		Timestamp  string       `json:"timestamp,omitempty"`
		DocumentID string       `json:"document_id,omitempty"`
		Tags       []string     `json:"tags,omitempty"`
		Entities   []wireEntity `json:"entities,omitempty"`
	}

	wire := make([]wireItem, 0, len(items))
	for _, it := range items {
		content := strings.TrimSpace(it.Content)
		if content == "" {
			continue
		}
		item := wireItem{
			Content:    content,
			Context:    NormalizeContext(it.Context, "qel:vault-item"),
			DocumentID: it.DocumentID,
			Tags:       []string{certaintyTag + string(ParseCertainty(string(it.Certainty)))},
		}
		for _, e := range it.Entities {
			if e = strings.TrimSpace(e); e != "" {
				item.Entities = append(item.Entities, wireEntity{Text: e})
			}
		}
		if !it.Timestamp.IsZero() {
			item.Timestamp = it.Timestamp.UTC().Format(time.RFC3339)
		}
		wire = append(wire, item)
	}
	if len(wire) == 0 {
		return nil
	}

	endpoint := fmt.Sprintf("%s/v1/default/banks/%s/memories", c.baseURL, url.PathEscape(c.bankID))
	_, err := c.postJSON(ctx, endpoint, map[string]any{"items": wire})
	return err
}

func (c *HindsightClient) Recall(ctx context.Context, query string, maxTokens int) ([]RecalledMemory, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	if maxTokens <= 0 {
		maxTokens = 4096
	}

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf("%s/v1/default/banks/%s/memories/recall", c.baseURL, url.PathEscape(c.bankID))
	raw, err := c.postJSON(ctx, endpoint, map[string]any{
		"query":      query,
		"budget":     "mid",
		"max_tokens": maxTokens,
		// A merged observation replaces the raw facts it came from; asking for those facts
		// recovers the document and date the observation itself does not carry.
		"prefer_observations": true,
		"include":             map[string]any{"source_facts": map[string]any{}},
	})
	if err != nil {
		return nil, err
	}

	type wireResult struct {
		RecalledMemory
		MentionedAt   string   `json:"mentioned_at"`
		Tags          []string `json:"tags"`
		SourceFactIDs []string `json:"source_fact_ids"`
	}
	var parsed struct {
		Results     []wireResult          `json:"results"`
		SourceFacts map[string]wireResult `json:"source_facts"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode hindsight recall: %w", err)
	}
	out := make([]RecalledMemory, 0, len(parsed.Results))
	for _, r := range parsed.Results {
		m := r.RecalledMemory
		m.Certainty = certaintyFromTags(r.Tags)
		if m.OccurredAt == "" {
			m.OccurredAt = r.MentionedAt
		}
		// Point an observation at its most recent evidence.
		if m.DocumentID == "" {
			latest := ""
			for _, id := range r.SourceFactIDs {
				src, ok := parsed.SourceFacts[id]
				if !ok {
					continue
				}
				when := src.OccurredAt
				if when == "" {
					when = src.MentionedAt
				}
				if m.DocumentID == "" || when > latest {
					latest, m.DocumentID = when, src.DocumentID
					if when != "" {
						m.OccurredAt = when
					}
				}
			}
		}
		out = append(out, m)
	}
	return out, nil
}

func (c *HindsightClient) Reflect(ctx context.Context, query string) (Reflection, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return Reflection{}, nil
	}

	endpoint := fmt.Sprintf("%s/v1/default/banks/%s/reflect", c.baseURL, url.PathEscape(c.bankID))
	raw, err := c.postJSON(ctx, endpoint, map[string]any{
		"query":  query,
		"budget": "low",
	})
	if err != nil {
		return Reflection{}, err
	}

	var parsed Reflection
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Reflection{}, fmt.Errorf("decode hindsight reflect: %w", err)
	}
	parsed.Text = strings.TrimSpace(parsed.Text)
	return parsed, nil
}

func (c *HindsightClient) Forget(ctx context.Context, documentID string) error {
	endpoint := fmt.Sprintf("%s/v1/default/banks/%s/documents/%s", c.baseURL, url.PathEscape(c.bankID), url.PathEscape(documentID))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	c.applyAuth(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("hindsight delete document: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && resp.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("hindsight delete document status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

func (c *HindsightClient) postJSON(ctx context.Context, endpoint string, payload any) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal hindsight payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	c.applyAuth(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("hindsight request %s: %w", endpoint, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("read hindsight response: %w", err)
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("hindsight %s returned %d: %s", endpoint, resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	return respBytes, nil
}

func (c *HindsightClient) applyAuth(req *http.Request) {
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
}
