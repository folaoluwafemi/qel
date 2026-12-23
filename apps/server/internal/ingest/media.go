package ingest

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/folabuilds/qel/server/internal/platform/llm"
	"github.com/folabuilds/qel/server/internal/platform/textx"
	"github.com/folabuilds/qel/server/internal/vault"
)

const (
	maxExtractedText = 2 << 20
	// Groq rejects audio uploads over 25 MB.
	maxWhisperBytes = 24 << 20
	// Keeps the base64 payload under the provider's 4 MB inline-image limit.
	maxVisionBytes = 2800 << 10
)

const imagePrompt = `Describe this saved image so it can be found and reasoned about later.
First transcribe any readable text exactly. Then in 3 to 5 sentences cover the subject, composition, colours, typography or materials, and overall mood. No preamble.`

func (e *Extractor) extractPDF(ctx context.Context, obj vault.Object) (vault.Extraction, error) {
	path, cleanup, err := e.download(ctx, obj)
	if err != nil {
		return vault.Extraction{}, err
	}
	defer cleanup()
	text, err := pdfText(ctx, path)
	if err != nil {
		return vault.Extraction{}, err
	}
	return vault.Extraction{Text: text, Metadata: map[string]any{
		"extractor": "pdftotext",
		// A scanned PDF has no text layer: stored safely, but not searchable by content.
		"has_text_layer": text != "",
	}}, nil
}

func pdfText(ctx context.Context, path string) (string, error) {
	out, err := run(ctx, "pdftotext", "-enc", "UTF-8", "-nopgbrk", path, "-")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(textx.Cut(textx.Clean(string(out)), maxExtractedText)), nil
}

func (e *Extractor) extractImage(ctx context.Context, obj vault.Object) (vault.Extraction, error) {
	var ext vault.Extraction
	if obj.StorageKey == "" {
		// Pinned from the web: archive our own copy, because the original URL will rot.
		data, ct, err := e.fetch(ctx, obj.SourceURL, 20<<20)
		if err != nil {
			return ext, err
		}
		if !strings.HasPrefix(ct, "image/") {
			return ext, fmt.Errorf("expected an image at source_url, got %q", ct)
		}
		key := vault.BuildStorageKey(obj.UserID, vault.ModalityImage, filepath.Base(strings.SplitN(obj.SourceURL, "?", 2)[0]))
		if err := e.store.Put(ctx, key, ct, bytes.NewReader(data)); err != nil {
			return ext, err
		}
		ext.StorageKey, ext.ContentType, ext.SizeBytes = key, ct, int64(len(data))
		obj.StorageKey, obj.ContentType = key, ct
	}

	path, cleanup, err := e.download(ctx, obj)
	if err != nil {
		return e.discard(ctx, ext, err)
	}
	defer cleanup()

	// Normalise to a bounded JPEG so any format and size fits the vision request.
	jpg := path + ".vision.jpg"
	if _, err := run(ctx, "ffmpeg", "-y", "-loglevel", "error", "-i", path, "-frames:v", "1",
		"-vf", "scale='min(1280,iw)':'min(1280,ih)':force_original_aspect_ratio=decrease", "-q:v", "4", jpg); err != nil {
		return e.discard(ctx, ext, err)
	}
	data, err := os.ReadFile(jpg)
	if err != nil {
		return e.discard(ctx, ext, err)
	}
	if len(data) > maxVisionBytes {
		return e.discard(ctx, ext, fmt.Errorf("image is still %d bytes after resizing", len(data)))
	}
	desc, err := e.llm.DescribeImage(ctx, imagePrompt, "image/jpeg", data)
	if err == llm.ErrLLMNotConfigured {
		ext.Metadata = map[string]any{"extractor": "stored_only"}
		return ext, nil
	}
	if err != nil {
		return e.discard(ctx, ext, fmt.Errorf("describe image: %w", err))
	}
	ext.Text = desc
	ext.Metadata = map[string]any{"extractor": "vision"}
	return ext, nil
}

// discard removes a file archived during a failed attempt so retries don't leave orphans.
func (e *Extractor) discard(ctx context.Context, ext vault.Extraction, cause error) (vault.Extraction, error) {
	if ext.StorageKey != "" {
		_ = e.store.Delete(context.WithoutCancel(ctx), ext.StorageKey)
	}
	return vault.Extraction{}, cause
}

func (e *Extractor) extractAudio(ctx context.Context, obj vault.Object) (vault.Extraction, error) {
	path, cleanup, err := e.download(ctx, obj)
	if err != nil {
		return vault.Extraction{}, err
	}
	defer cleanup()

	info, err := os.Stat(path)
	if err != nil {
		return vault.Extraction{}, err
	}
	if info.Size() > maxWhisperBytes {
		// 16 kHz mono speech at 24 kbps fits roughly two hours under the limit.
		small := path + ".small.ogg"
		if _, err := run(ctx, "ffmpeg", "-y", "-loglevel", "error", "-i", path, "-vn", "-ac", "1", "-ar", "16000", "-c:a", "libopus", "-b:a", "24k", small); err != nil {
			return vault.Extraction{}, err
		}
		path = small
	}
	f, err := os.Open(path)
	if err != nil {
		return vault.Extraction{}, err
	}
	defer f.Close()

	transcript, err := e.llm.TranscribeAudio(ctx, filepath.Base(path), f)
	if err != nil {
		return vault.Extraction{}, fmt.Errorf("transcribe audio: %w", err)
	}
	return vault.Extraction{Text: transcript, Metadata: map[string]any{
		"extractor": "whisper", "transcript_chars": len(transcript),
	}}, nil
}

// download copies a stored object into a private temp file, keeping its extension.
func (e *Extractor) download(ctx context.Context, obj vault.Object) (string, func(), error) {
	if obj.StorageKey == "" {
		return "", nil, fmt.Errorf("%s object %s has no stored file", obj.Modality, obj.ID)
	}
	body, _, err := e.store.Get(ctx, obj.StorageKey)
	if err != nil {
		return "", nil, fmt.Errorf("download from vault storage: %w", err)
	}
	defer body.Close()
	return writeTemp(body, filepath.Ext(obj.StorageKey))
}

func writeTemp(r io.Reader, ext string) (string, func(), error) {
	dir, err := os.MkdirTemp("", "qel-ingest-*")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	path := filepath.Join(dir, "source"+ext)
	f, err := os.Create(path)
	if err != nil {
		cleanup()
		return "", nil, err
	}
	_, err = io.Copy(f, r)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		cleanup()
		return "", nil, err
	}
	return path, cleanup, nil
}

func (e *Extractor) fetch(ctx context.Context, url string, max int64) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := e.http.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("fetch returned http %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil {
		return nil, "", err
	}
	if int64(len(data)) > max {
		return nil, "", fmt.Errorf("remote file is larger than %d bytes", max)
	}
	return data, strings.ToLower(strings.TrimSpace(strings.SplitN(resp.Header.Get("Content-Type"), ";", 2)[0])), nil
}

func run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %s", name, err, textx.Truncate(stderr.String(), 300))
	}
	return out, nil
}
