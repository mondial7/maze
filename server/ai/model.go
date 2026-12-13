// Package ai holds the AI roles of Maze (brief, designer, critic, batch) behind a small,
// provider-neutral model port. Adapters for real providers live in subpackages.
package ai

import (
	"context"
	"encoding/json"
)

// Model is one chat model from any provider.
type Model interface {
	Complete(ctx context.Context, req Request) (Response, error)
}

// Request is one turn sent to a model.
type Request struct {
	System    string
	Messages  []Message
	Tools     []Tool
	ForceTool string // when set, the model must call this tool
	MaxTokens int
}

// Speaker is who wrote a message.
type Speaker string

const (
	User      Speaker = "user"
	Assistant Speaker = "assistant"
)

// Message is one entry of the conversation. An assistant message may carry tool calls;
// the user message after it carries their results.
type Message struct {
	Role        Speaker
	Text        string
	ToolCalls   []ToolCall
	ToolResults []ToolResult
}

// Tool is a function the model may call. Schema is a JSON schema of its input object.
type Tool struct {
	Name        string
	Description string
	Schema      json.RawMessage
}

// ToolCall is the model asking for a tool.
type ToolCall struct {
	ID    string
	Name  string
	Input json.RawMessage
}

// ToolResult answers one tool call.
type ToolResult struct {
	CallID  string
	Content string
	IsError bool
}

// Response is what the model said: text, tool calls, or both.
type Response struct {
	Text      string
	ToolCalls []ToolCall
}
