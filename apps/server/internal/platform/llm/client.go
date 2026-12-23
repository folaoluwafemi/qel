package llm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	ErrLLMNotConfigured     = errors.New("llm api key is not configured")
	ErrWhisperNotConfigured = errors.New("groq api key is not configured for audio transcription")
)

// StatusError is a non-2xx provider response, so callers can tell quota from bad input.
type StatusError struct {
	Code int
	Body string
}

func (e *StatusError) Error() string { return fmt.Sprintf("llm status %d: %s", e.Code, e.Body) }

// IsRateLimited reports whether err is a provider quota/rate-limit response.
func IsRateLimited(err error) bool {
	var se *StatusError
	return errors.As(err, &se) && se.Code == http.StatusTooManyRequests
}

// IsBadInput reports whether the provider rejected this specific request content.
// Retrying the identical payload cannot succeed; a smaller one might. A bare 400 is not enough:
// providers also use it for bad keys and settings, which must never cost the user a capture.
func IsBadInput(err error) bool {
	var se *StatusError
	return errors.As(err, &se) && (se.Code == http.StatusRequestEntityTooLarge ||
		(se.Code == http.StatusBadRequest && strings.Contains(se.Body, "json_validate_failed")))
}

const (
	maxRetryAfter = 20 * time.Second
	// attemptTimeout bounds one model's turn when another model can take over.
	attemptTimeout = 25 * time.Second
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type CompletionRequest struct {
	Model       string
	Messages    []Message
	Temperature float64
	JSONMode    bool
}

const groqBaseURL = "https://api.groq.com/openai/v1"

// Client splits work between two providers. Reading artifacts (audio, images) always goes to
// Groq; thinking (chat, dreaming, briefs) goes to the configured OpenAI-compatible provider.
//
// Client handles headless LLM completions (OpenAI-compatible) and audio transcription (Groq Whisper).
type Client interface {
	Complete(ctx context.Context, req CompletionRequest) (string, error)
	TranscribeAudio(ctx context.Context, filename string, audio io.Reader) (string, error)
	DescribeImage(ctx context.Context, prompt, contentType string, image []byte) (string, error)
	ChatModel() string
	DreamModel() string
}

type HTTPClient struct {
	baseURL      string
	apiKey       string
	chatModel    string
	dreamModel   string
	visionModel  string
	fallbacks    []string
	groqAPIKey   string
	whisperModel string
	http         *http.Client
}

type Options struct {
	BaseURL     string
	APIKey      string
	ChatModel   string
	DreamModel  string
	VisionModel string
	// FallbackModels are tried in order when a model stalls, is overloaded or is out of quota.
	FallbackModels []string
	GroqAPIKey     string
	WhisperModel   string
}

func NewHTTPClient(opts Options) *HTTPClient {
	return &HTTPClient{
		baseURL:      strings.TrimRight(opts.BaseURL, "/"),
		apiKey:       opts.APIKey,
		chatModel:    opts.ChatModel,
		dreamModel:   opts.DreamModel,
		visionModel:  opts.VisionModel,
		fallbacks:    opts.FallbackModels,
		groqAPIKey:   opts.GroqAPIKey,
		whisperModel: opts.WhisperModel,
		http:         &http.Client{Timeout: 120 * time.Second},
	}
}

func (c *HTTPClient) ChatModel() string  { return c.chatModel }
func (c *HTTPClient) DreamModel() string { return c.dreamModel }

func (c *HTTPClient) Complete(ctx context.Context, req CompletionRequest) (string, error) {
	if c.apiKey == "" {
		return "", ErrLLMNotConfigured
	}
	model := req.Model
	if model == "" {
		model = c.chatModel
	}

	payload := map[string]any{
		"messages": req.Messages,
	}
	if req.Temperature > 0 {
		payload["temperature"] = req.Temperature
	}
	if req.JSONMode {
		payload["response_format"] = map[string]string{"type": "json_object"}
	}

	models := []string{model}
	for _, m := range c.fallbacks {
		if !slices.Contains(models, m) {
			models = append(models, m)
		}
	}
	var err error
	for i, m := range models {
		payload["model"] = m
		if i == len(models)-1 {
			var text string
			if text, err = c.completeWithRetry(ctx, c.baseURL, c.apiKey, payload); err == nil {
				return text, nil
			}
			break
		}
		attemptCtx, cancel := context.WithTimeout(ctx, attemptTimeout)
		var text string
		text, _, err = c.complete(attemptCtx, c.baseURL, c.apiKey, payload)
		cancel()
		if err == nil {
			return text, nil
		}
		if ctx.Err() != nil || !worthAnotherModel(err) {
			return "", err
		}
	}
	return "", err
}

// worthAnotherModel is true for trouble with one model (stalled, overloaded, out of quota,
// retired), and false for problems every model would share, such as a bad key.
func worthAnotherModel(err error) bool {
	var se *StatusError
	if errors.As(err, &se) {
		return se.Code == http.StatusTooManyRequests || se.Code == http.StatusNotFound || se.Code >= 500
	}
	return true
}

// DescribeImage runs a vision-capable model over one image. Returns ErrLLMNotConfigured when
// no vision model is set, so images stay safely stored without a description.
func (c *HTTPClient) DescribeImage(ctx context.Context, prompt, contentType string, image []byte) (string, error) {
	if c.groqAPIKey == "" || c.visionModel == "" {
		return "", ErrLLMNotConfigured
	}
	dataURL := "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(image)
	return c.completeWithRetry(ctx, groqBaseURL, c.groqAPIKey, map[string]any{
		"model": c.visionModel,
		"messages": []map[string]any{{
			"role": "user",
			"content": []map[string]any{
				{"type": "text", "text": prompt},
				{"type": "image_url", "image_url": map[string]string{"url": dataURL}},
			},
		}},
	})
}

// CheckModels verifies the thinking provider's key works and its models still exist.
// Providers retire models; without this the server looks healthy while every reply fails.
func (c *HTTPClient) CheckModels(ctx context.Context) error {
	return c.checkModels(ctx, c.baseURL, c.apiKey, append([]string{c.chatModel, c.dreamModel}, c.fallbacks...)...)
}

// CheckReaders does the same for the Groq models that turn artifacts into text.
func (c *HTTPClient) CheckReaders(ctx context.Context) error {
	return c.checkModels(ctx, groqBaseURL, c.groqAPIKey, c.whisperModel, c.visionModel)
}

func (c *HTTPClient) checkModels(ctx context.Context, baseURL, apiKey string, wanted ...string) error {
	if apiKey == "" {
		return ErrLLMNotConfigured
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/models", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("list models: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("list models: %w", err)
	}
	if resp.StatusCode >= 300 {
		return &StatusError{Code: resp.StatusCode, Body: strings.TrimSpace(string(raw))}
	}
	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return fmt.Errorf("decode models: %w", err)
	}
	available := make(map[string]bool, len(parsed.Data))
	for _, m := range parsed.Data {
		available[strings.TrimPrefix(m.ID, "models/")] = true
	}
	for _, want := range wanted {
		if want != "" && !available[strings.TrimPrefix(want, "models/")] {
			return fmt.Errorf("model %q is not available from the provider", want)
		}
	}
	return nil
}

// completeWithRetry retries once when the provider asks for a short wait.
func (c *HTTPClient) completeWithRetry(ctx context.Context, baseURL, apiKey string, payload any) (string, error) {
	text, wait, err := c.complete(ctx, baseURL, apiKey, payload)
	if err == nil || !IsRateLimited(err) || wait <= 0 || wait > maxRetryAfter {
		return text, err
	}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(wait):
	}
	text, _, err = c.complete(ctx, baseURL, apiKey, payload)
	return text, err
}

func (c *HTTPClient) complete(ctx context.Context, baseURL, apiKey string, payload any) (string, time.Duration, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", 0, fmt.Errorf("marshal llm request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", 0, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return "", 0, fmt.Errorf("llm request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", 0, fmt.Errorf("read llm response: %w", err)
	}
	if resp.StatusCode >= 300 {
		var wait time.Duration
		if secs, perr := strconv.ParseFloat(resp.Header.Get("Retry-After"), 64); perr == nil {
			wait = time.Duration(secs*float64(time.Second)) + 250*time.Millisecond
		}
		return "", wait, &StatusError{Code: resp.StatusCode, Body: strings.TrimSpace(string(respBytes))}
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", 0, fmt.Errorf("decode llm response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return "", 0, errors.New("llm returned empty choices")
	}
	text := strings.TrimSpace(parsed.Choices[0].Message.Content)
	if text == "" {
		return "", 0, errors.New("llm returned an empty message")
	}
	return text, 0, nil
}

func (c *HTTPClient) TranscribeAudio(ctx context.Context, filename string, audio io.Reader) (string, error) {
	if c.groqAPIKey == "" {
		return "", ErrWhisperNotConfigured
	}
	if filename == "" {
		filename = "audio.m4a"
	} else {
		filename = filepath.Base(filename)
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return "", fmt.Errorf("create multipart file: %w", err)
	}
	if _, err := io.Copy(part, audio); err != nil {
		return "", fmt.Errorf("copy audio into multipart: %w", err)
	}
	if err := writer.WriteField("model", c.whisperModel); err != nil {
		return "", err
	}
	if err := writer.WriteField("response_format", "json"); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, groqBaseURL+"/audio/transcriptions", &buf)
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.groqAPIKey)
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("groq whisper request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("read groq response: %w", err)
	}
	if resp.StatusCode >= 300 {
		return "", &StatusError{Code: resp.StatusCode, Body: strings.TrimSpace(string(respBytes))}
	}

	var parsed struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", fmt.Errorf("decode whisper response: %w", err)
	}
	return strings.TrimSpace(parsed.Text), nil
}
