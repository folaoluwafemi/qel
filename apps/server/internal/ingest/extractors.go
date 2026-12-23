package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/folabuilds/qel/server/internal/platform/llm"
	"github.com/folabuilds/qel/server/internal/platform/safehttp"
	"github.com/folabuilds/qel/server/internal/platform/storage"
	"github.com/folabuilds/qel/server/internal/platform/textx"
	"github.com/folabuilds/qel/server/internal/vault"
)

const userAgent = "Mozilla/5.0 (compatible; QelVaultBot/1.0)"

type Extractor struct {
	store storage.ObjectStore
	llm   llm.Client
	http  *http.Client
}

func NewExtractor(store storage.ObjectStore, ai llm.Client) *Extractor {
	return &Extractor{
		store: store,
		llm:   ai,
		http:  safehttp.NewClient(30 * time.Second),
	}
}

func (e *Extractor) Extract(ctx context.Context, obj vault.Object) (vault.Extraction, error) {
	switch obj.Modality {
	case vault.ModalityVoiceMemo:
		return e.extractAudio(ctx, obj)
	case vault.ModalityYouTube:
		return e.extractYouTube(ctx, obj)
	case vault.ModalityInstagram:
		return e.extractInstagram(obj), nil
	case vault.ModalityLink:
		return e.extractWebLink(ctx, obj)
	case vault.ModalityPDF:
		return e.extractPDF(ctx, obj)
	case vault.ModalityImage:
		return e.extractImage(ctx, obj)
	case vault.ModalityNote, vault.ModalityBoard:
		return vault.Extraction{}, nil
	default:
		return vault.Extraction{
			Metadata: map[string]any{"extractor": "passthrough"},
		}, nil
	}
}

func (e *Extractor) extractYouTube(ctx context.Context, obj vault.Object) (vault.Extraction, error) {
	if obj.SourceURL == "" {
		return vault.Extraction{}, nil
	}

	oembedURL := "https://www.youtube.com/oembed?format=json&url=" + url.QueryEscape(obj.SourceURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, oembedURL, nil)
	if err != nil {
		return vault.Extraction{}, err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := e.http.Do(req)
	if err != nil {
		// Graceful fallback: keep the URL & any user notes instead of hard-failing backfill batches.
		return vault.Extraction{
			Text:     fmt.Sprintf("YouTube reference: %s (%s)", obj.Title, obj.SourceURL),
			Metadata: map[string]any{"extractor": "youtube_fallback", "oembed_error": err.Error()},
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

	return vault.Extraction{
		Title:    title,
		Text:     summary.String(),
		Metadata: patch,
	}, nil
}

// extractInstagram avoids scraping Instagram directly (prevents account bans / 429s).
// It synthesizes clean searchable text from export/share metadata & user captions.
func (e *Extractor) extractInstagram(obj vault.Object) vault.Extraction {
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
	return vault.Extraction{
		Text:     strings.Join(parts, "\n"),
		Metadata: map[string]any{"extractor": "instagram_metadata"},
	}
}

var (
	reScriptStyle = regexp.MustCompile(`(?is)<(script|style|noscript|svg|header|footer|nav)[^>]*>.*?</(script|style|noscript|svg|header|footer|nav)>`)
	reTitleTag    = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reMetaDesc    = regexp.MustCompile(`(?is)<meta[^>]+(?:name|property)=["'](?:description|og:description)["'][^>]+content=["']([^"']+)["']`)
	reHTMLTags    = regexp.MustCompile(`(?s)<[^>]+>`)
	reWhitespace  = regexp.MustCompile(`\s+`)
)

func (e *Extractor) extractWebLink(ctx context.Context, obj vault.Object) (vault.Extraction, error) {
	if obj.SourceURL == "" {
		return vault.Extraction{}, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, obj.SourceURL, nil)
	if err != nil {
		return vault.Extraction{}, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.9,*/*;q=0.5")

	resp, err := e.http.Do(req)
	if err != nil {
		return vault.Extraction{}, fmt.Errorf("fetch link: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return vault.Extraction{}, fmt.Errorf("fetch link: http %d", resp.StatusCode) // worth retrying
	}
	if resp.StatusCode >= 400 {
		// Login walls and dead pages: keep the link, never store the error page as content.
		return linkOnly(obj, fmt.Sprintf("http %d", resp.StatusCode)), nil
	}
	contentType := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.Contains(contentType, "application/pdf") {
		path, cleanup, err := writeTemp(io.LimitReader(resp.Body, 50<<20), ".pdf")
		if err != nil {
			return vault.Extraction{}, err
		}
		defer cleanup()
		text, err := pdfText(ctx, path)
		if err != nil {
			return vault.Extraction{}, err
		}
		return vault.Extraction{Text: text, Metadata: map[string]any{"extractor": "web_pdf"}}, nil
	}
	if contentType != "" && !strings.Contains(contentType, "html") && !strings.HasPrefix(contentType, "text/") {
		return linkOnly(obj, "unsupported content type "+contentType), nil
	}

	rawBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return vault.Extraction{}, fmt.Errorf("read webpage: %w", err)
	}
	body := textx.Clean(string(rawBytes))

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
	text = textx.Cut(text, 60000)

	var out strings.Builder
	if desc != "" {
		out.WriteString("Summary: ")
		out.WriteString(desc)
		out.WriteString("\n\n")
	}
	out.WriteString(text)

	return vault.Extraction{
		Title: title,
		Text:  strings.TrimSpace(out.String()),
		Metadata: map[string]any{
			"extractor":   "web_html",
			"http_status": resp.StatusCode,
			"description": desc,
		},
	}, nil
}

func linkOnly(obj vault.Object, reason string) vault.Extraction {
	return vault.Extraction{
		Text:     "Saved link: " + obj.SourceURL,
		Metadata: map[string]any{"extractor": "link_only", "reason": reason},
	}
}

func cleanText(s string) string {
	s = html.UnescapeString(s)
	s = reWhitespace.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}
