// Package openai adapts any OpenAI-compatible chat completions API (OpenAI, OpenRouter,
// Gemini's OpenAI endpoint, Hugging Face, Ollama) to the ai.Model port, over plain net/http.
package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/mondial7/maze/server/ai"
)

// Config picks the endpoint and model. APIKey may be empty for local servers.
type Config struct {
	BaseURL string // e.g. https://api.openai.com/v1
	APIKey  string
	Model   string
	HTTP    *http.Client
}

// Client is one model on one OpenAI-compatible endpoint.
type Client struct{ cfg Config }

func New(cfg Config) *Client {
	if cfg.HTTP == nil {
		cfg.HTTP = http.DefaultClient
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	return &Client{cfg: cfg}
}

type function struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
	Arguments   *string         `json:"arguments,omitempty"`
}

type toolCall struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Function function `json:"function"`
}

type message struct {
	Role       string     `json:"role"`
	Content    *string    `json:"content,omitempty"`
	ToolCalls  []toolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

type tool struct {
	Type     string   `json:"type"`
	Function function `json:"function"`
}

type toolChoice struct {
	Type     string `json:"type"`
	Function struct {
		Name string `json:"name"`
	} `json:"function"`
}

type chatRequest struct {
	Model      string      `json:"model"`
	Messages   []message   `json:"messages"`
	Tools      []tool      `json:"tools,omitempty"`
	ToolChoice *toolChoice `json:"tool_choice,omitempty"`
	MaxTokens  int         `json:"max_tokens,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
}

func text(s string) *string { return &s }

func toRequest(model string, req ai.Request) chatRequest {
	out := chatRequest{Model: model, MaxTokens: req.MaxTokens}
	if req.System != "" {
		out.Messages = append(out.Messages, message{Role: "system", Content: text(req.System)})
	}
	for _, m := range req.Messages {
		for _, r := range m.ToolResults {
			content := r.Content
			if r.IsError {
				content = "error: " + content
			}
			out.Messages = append(out.Messages, message{Role: "tool", ToolCallID: r.CallID, Content: text(content)})
		}
		if m.Text == "" && len(m.ToolCalls) == 0 {
			continue
		}
		msg := message{Role: string(m.Role)}
		if m.Text != "" {
			msg.Content = text(m.Text)
		}
		for _, c := range m.ToolCalls {
			msg.ToolCalls = append(msg.ToolCalls, toolCall{ID: c.ID, Type: "function", Function: function{Name: c.Name, Arguments: text(string(c.Input))}})
		}
		out.Messages = append(out.Messages, msg)
	}
	for _, t := range req.Tools {
		out.Tools = append(out.Tools, tool{Type: "function", Function: function{Name: t.Name, Description: t.Description, Parameters: t.Schema}})
	}
	if req.ForceTool != "" {
		out.ToolChoice = &toolChoice{Type: "function"}
		out.ToolChoice.Function.Name = req.ForceTool
	}
	return out
}

// Complete sends one chat completion request.
func (c *Client) Complete(ctx context.Context, req ai.Request) (ai.Response, error) {
	body, err := json.Marshal(toRequest(c.cfg.Model, req))
	if err != nil {
		return ai.Response{}, err
	}
	hreq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return ai.Response{}, err
	}
	hreq.Header.Set("Content-Type", "application/json")
	if c.cfg.APIKey != "" {
		hreq.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}
	hresp, err := c.cfg.HTTP.Do(hreq)
	if err != nil {
		return ai.Response{}, fmt.Errorf("openai %s: %w", c.cfg.Model, err)
	}
	defer hresp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(hresp.Body, 4<<20))
	if err != nil {
		return ai.Response{}, fmt.Errorf("openai %s: read: %w", c.cfg.Model, err)
	}
	if hresp.StatusCode/100 != 2 {
		return ai.Response{}, fmt.Errorf("openai %s: %s: %s", c.cfg.Model, hresp.Status, bytes.TrimSpace(raw[:min(len(raw), 500)]))
	}
	var cr chatResponse
	if err := json.Unmarshal(raw, &cr); err != nil {
		return ai.Response{}, fmt.Errorf("openai %s: decode: %w", c.cfg.Model, err)
	}
	if len(cr.Choices) == 0 {
		return ai.Response{}, fmt.Errorf("openai %s: %w", c.cfg.Model, errNoChoices)
	}
	m := cr.Choices[0].Message
	out := ai.Response{}
	if m.Content != nil {
		out.Text = *m.Content
	}
	for _, tc := range m.ToolCalls {
		args := "{}"
		if tc.Function.Arguments != nil && *tc.Function.Arguments != "" {
			args = *tc.Function.Arguments
		}
		out.ToolCalls = append(out.ToolCalls, ai.ToolCall{ID: tc.ID, Name: tc.Function.Name, Input: json.RawMessage(args)})
	}
	return out, nil
}

var errNoChoices = errors.New("no choices in response")
