// Package llm is a thin client for an OpenAI-compatible chat-completions
// gateway (e.g. CYBERTEC's self-hosted MiniMax-M3). It is intentionally
// dependency-free — the studio talks to it over plain net/http, the same way
// the rest of the backend talks to Postgres without a heavyweight ORM.
//
// The gateway, model, and key are all configurable; when no key is set the
// client reports Enabled() == false and every AI feature degrades to "off".
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Config is the gateway connection configuration.
type Config struct {
	BaseURL string // e.g. https://minimax-m3-vibe.prod.ai.cybertec.at/v1
	Model   string // e.g. minimax-m3
	Key     string // bearer token; empty disables the client
}

// Client calls an OpenAI-compatible /chat/completions endpoint.
type Client struct {
	baseURL string
	model   string
	key     string
	hc      *http.Client
}

// New builds a client. It never fails; call Enabled to learn whether a key
// was provided.
func New(c Config) *Client {
	return &Client{
		baseURL: strings.TrimRight(c.BaseURL, "/"),
		model:   c.Model,
		key:     strings.TrimSpace(c.Key),
		hc:      &http.Client{Timeout: 90 * time.Second},
	}
}

// Enabled reports whether the client is configured (a key is present).
func (c *Client) Enabled() bool { return c != nil && c.key != "" && c.baseURL != "" }

// Model returns the configured model id (for display).
func (c *Client) Model() string { return c.model }

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model          string        `json:"model"`
	Messages       []chatMessage `json:"messages"`
	MaxTokens      int           `json:"max_tokens,omitempty"`
	Stream         bool          `json:"stream"`
	ResponseFormat any           `json:"response_format,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			// Reasoning models (MiniMax-M3) return their chain-of-thought in a
			// separate "reasoning" field; the user-facing answer is in Content.
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Complete sends a system + user prompt and returns the assistant's answer as
// free text. maxTokens must be generous for reasoning models, which spend part
// of the budget thinking before emitting the answer.
func (c *Client) Complete(ctx context.Context, system, user string, maxTokens int) (string, error) {
	return c.chat(ctx, system, user, maxTokens, nil)
}

// CompleteJSON is like Complete but constrains the gateway to emit a single
// JSON object (OpenAI response_format). The caller is responsible for parsing
// and validating the shape.
func (c *Client) CompleteJSON(ctx context.Context, system, user string, maxTokens int) (string, error) {
	return c.chat(ctx, system, user, maxTokens, map[string]string{"type": "json_object"})
}

func (c *Client) chat(ctx context.Context, system, user string, maxTokens int, respFmt any) (string, error) {
	if !c.Enabled() {
		return "", fmt.Errorf("AI assistant is not configured")
	}
	body, err := json.Marshal(chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		MaxTokens:      maxTokens,
		Stream:         false,
		ResponseFormat: respFmt,
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.key)

	res, err := c.hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("request to the AI gateway failed: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))

	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("AI gateway returned HTTP %d", res.StatusCode)
	}
	var cr chatResponse
	if err := json.Unmarshal(raw, &cr); err != nil {
		return "", fmt.Errorf("could not parse the AI gateway response: %w", err)
	}
	if cr.Error != nil && cr.Error.Message != "" {
		return "", fmt.Errorf("AI gateway error: %s", cr.Error.Message)
	}
	if len(cr.Choices) == 0 || strings.TrimSpace(cr.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("the AI assistant returned an empty response")
	}
	return strings.TrimSpace(cr.Choices[0].Message.Content), nil
}
