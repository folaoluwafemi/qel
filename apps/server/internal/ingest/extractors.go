package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/folabuilds/qel/server/internal/platform/llm"
	"github.com/folabuilds/qel/server/internal/platform/storage"
	"github.com/folabuilds/qel/server/internal/vault"
)

type ExtractionResult struct {
	Title         string
	ExtractedText string
	MetadataPatch map[string]any
}

type Extractor struct {
	store storage.ObjectStore
	llm   llm.Client
	http  *http.Client
}

func NewExtractor(store storage.ObjectStore, ai llm.Client) *Extractor {
	return &Extractor{
		store: store,
		llm:   ai,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (e *Extractor) Extract(ctx context.Context, obj vault.Object) (ExtractionResult, error) {
	switch obj.Modality {
	case vault.ModalityVoiceMemo:
		return e.extractAudio(ctx, obj)
	case vault.ModalityYouTube:
		return e.extractYouTube(ctx, obj)
	case vault.ModalityInstagram:
		return e.extractInstagram(obj), nil
	case vault.ModalityLink:
		return e.extractWebLink(ctx, obj)
	case vault.ModalityNote, vault.ModalityBoard:
		return ExtractionResult{}, nil
	default:
		// PDFs / Images without custom extractor yet stay safely preserved in Vault metadata.
		return ExtractionResult{
			MetadataPatch: map[string]any{"extractor": "passthrough"},
		}, nil
	}
}

func (e *Extractor) extractAudio(ctx context.Context, obj vault.Object) (ExtractionResult, error) {
	if obj.StorageKey == "" {
		return ExtractionResult{}, fmt.Errorf("voice_memo object %s has no storage_key", obj.ID)
	}
	body, _, err := e.store.Get(ctx, obj.StorageKey)
	if err != nil {
		return ExtractionResult{}, fmt.Errorf("download audio from vault storage: %w", err)
	}
	defer body.Close()

	filename := filepath.Base(obj.StorageKey)
	transcript, err := e.llm.TranscribeAudio(ctx, filename, body)
	if err != nil {
		return ExtractionResult{}, fmt.Errorf("transcribe audio: %w", err)
	}

	return ExtractionResult{
		ExtractedText: transcript,
		MetadataPatch: map[string]any{
			"extractor":        "groq_whisper",
			"transcript_chars": len(transcript),
		},
	}, nil
}

func (e *Extractor) extractYouTube(ctx context.Context, obj vault.Object) (ExtractionResult, error) {
	if obj.SourceURL == "" {
		return ExtractionResult{}, nil
	}

	oembedURL := "https://www.youtube.com/oembed?format=json&url=" + url.QueryEscape(obj.SourceURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, oembedURL, nil)
	if err != nil {
		return ExtractionResult{}, err
	}
	req.Header.Set("User-Agent", "QelVaultBot/1.0")

	resp, err := e.http.Do(req)
	if err != nil {
		// Graceful fallback: keep the URL & any user notes instead of hard-failing backfill batches.
		return ExtractionResult{
			ExtractedText: fmt.Sprintf("YouTube reference: %s (%s)", obj.Title, obj.SourceURL),
			MetadataPatch: map[string]any{"extractor": "youtube_fallback", "oembed_error": err.Error()},
		}, nil
	}
	defer resp.Body.Close()

	var meta struct {
		Title        string `json:"title"`
		AuthorName   string `json:"author_name"`
		AuthorURL    string `json:"author_url"`
		ThumbnailURL string `json:"thumbnail_url"`
	}
	if resp.StatusCode < 300 {
		_ = json.NewDecoder(io.LimitReader(resp.Body, 512<<10)).Decode(&meta)
	}

	title := strings.TrimSpace(meta.Title)
	if title == "" {
		title = obj.Title
	}
	var summary strings.Builder
	summary.WriteString("YouTube Video: ")
	summary.WriteString(title)
	if meta.AuthorName != "" {
		summary.WriteString("\nChannel: ")
		summary.WriteString(meta.AuthorName)
	}
	summary.WriteString("\nURL: ")
	summary.WriteString(obj.SourceURL)

	patch := map[string]any{
		"extractor": "youtube_oembed",
	}
	if meta.AuthorName != "" {
		patch["channel"] = meta.AuthorName
	}
	if meta.ThumbnailURL != "" {
		patch["thumbnail_url"] = meta.ThumbnailURL
	}

	return ExtractionResult{
		Title:         title,
		ExtractedText: summary.String(),
		MetadataPatch: patch,
	}, nil
}

// extractInstagram avoids scraping Instagram directly (prevents account bans / 429s).
// It synthesizes clean searchable text from export/share metadata & user captions.
func (e *Extractor) extractInstagram(obj vault.Object) ExtractionResult {
	var parts []string
	if obj.Title != "" {
		parts = append(parts, "Instagram Saved Post: "+obj.Title)
	} else {
		parts = append(parts, "Instagram Saved Post")
	}
	if col, ok := obj.Metadata["collection"].(string); ok && col != "" {
		parts = append(parts, "Collection: "+col)
	}
	if creator, ok := obj.Metadata["creator"].(string); ok && creator != "" {
		parts = append(parts, "Creator: @"+strings.TrimPrefix(creator, "@"))
	}
	if obj.SourceURL != "" {
		parts = append(parts, "URL: "+obj.SourceURL)
	}
	return ExtractionResult{
		ExtractedText: strings.Join(parts, "\n"),
		MetadataPatch: map[string]any{"extractor": "instagram_metadata"},
	}
}

var (
	reScriptStyle = regexp.MustCompile(`(?is)<(script|style|noscript|svg|header|footer|nav)[^>]*>.*?</(script|style|noscript|svg|header|footer|nav)>`)
	reTitleTag    = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reMetaDesc    = regexp.MustCompile(`(?is)<meta[^>]+(?:name|property)=["'](?:description|og:description)["'][^>]+content=["']([^"']+)["']`)
	reHTMLTags    = regexp.MustCompile(`(?s)<[^>]+>`)
	reWhitespace  = regexp.MustCompile(`\s+`)
)

func (e *Extractor) extractWebLink(ctx context.Context, obj vault.Object) (ExtractionResult, error) {
	if obj.SourceURL == "" {
		return ExtractionResult{}, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, obj.SourceURL, nil)
	if err != nil {
		return ExtractionResult{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; QelVaultBot/1.0)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.9,*/*;q=0.5")

	resp, err := e.http.Do(req)
	if err != nil {
		return ExtractionResult{
			ExtractedText: fmt.Sprintf("Saved link: %s", obj.SourceURL),
			MetadataPatch: map[string]any{"extractor": "web_fallback", "fetch_error": err.Error()},
		}, nil
	}
	defer resp.Body.Close()

	rawBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return ExtractionResult{}, fmt.Errorf("read webpage: %w", err)
	}
	body := string(rawBytes)

	title := ""
	if m := reTitleTag.FindStringSubmatch(body); len(m) > 1 {
		title = cleanText(m[1])
	}
	desc := ""
	if m := reMetaDesc.FindStringSubmatch(body); len(m) > 1 {
		desc = cleanText(m[1])
	}

	stripped := reScriptStyle.ReplaceAllString(body, " ")
	stripped = reHTMLTags.ReplaceAllString(stripped, " ")
	text := cleanText(stripped)
	if len(text) > 12000 {
		text = text[:12000]
	}

	var out strings.Builder
	if desc != "" {
		out.WriteString("Summary: ")
		out.WriteString(desc)
		out.WriteString("\n\n")
	}
	out.WriteString(text)

	return ExtractionResult{
		Title:         title,
		ExtractedText: strings.TrimSpace(out.String()),
		MetadataPatch: map[string]any{
			"extractor":   "web_html",
			"http_status": resp.StatusCode,
			"description": desc,
		},
	}, nil
}

func cleanText(s string) string {
	s = html.UnescapeString(s)
	s = reWhitespace.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}
