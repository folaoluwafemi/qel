package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrLLMNotConfigured     = errors.New("llm api key is not configured")
	ErrWhisperNotConfigured = errors.New("groq api key is not configured for audio transcription")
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

// Client handles headless LLM completions (OpenAI-compatible) and audio transcription (Groq Whisper).
type Client interface {
	Complete(ctx context.Context, req CompletionRequest) (string, error)
	TranscribeAudio(ctx context.Context, filename string, audio io.Reader) (string, error)
	ChatModel() string
	DreamModel() string
}

type HTTPClient struct {
	baseURL      string
	apiKey       string
	chatModel    string
	dreamModel   string
	groqAPIKey   string
	whisperModel string
	http         *http.Client
}

type Options struct {
	BaseURL      string
	APIKey       string
	ChatModel    string
	DreamModel   string
	GroqAPIKey   string
	WhisperModel string
}

func NewHTTPClient(opts Options) *HTTPClient {
	return &HTTPClient{
		baseURL:      strings.TrimRight(opts.BaseURL, "/"),
		apiKey:       opts.APIKey,
		chatModel:    opts.ChatModel,
		dreamModel:   opts.DreamModel,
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
		"model":    model,
		"messages": req.Messages,
	}
	if req.Temperature > 0 {
		payload["temperature"] = req.Temperature
	}
	if req.JSONMode {
		payload["response_format"] = map[string]string{"type": "json_object"}
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal llm request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("llm request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("read llm response: %w", err)
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("llm status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", fmt.Errorf("decode llm response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("llm returned empty choices")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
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

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.groq.com/openai/v1/audio/transcriptions", &buf)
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
		return "", fmt.Errorf("groq whisper status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var parsed struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", fmt.Errorf("decode whisper response: %w", err)
	}
	return strings.TrimSpace(parsed.Text), nil
}
