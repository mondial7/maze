package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/mondial7/maze/engine"
	"github.com/mondial7/maze/server/style"
)

// MaxSize is the largest number of rows or columns the server builds.
const MaxSize = 41

// Validator says whether the engine can build a maze from p.
type Validator func(p engine.Params) error

// GenerateCheck validates params by asking the engine for a maze, so the answer is the engine's.
func GenerateCheck(p engine.Params) error {
	_, err := engine.Generate(p)
	return err
}

// Briefer turns a plain-language brief into generator params.
type Briefer struct {
	model    Model
	validate Validator
}

func NewBriefer(m Model, v Validator) *Briefer { return &Briefer{model: m, validate: v} }

var paramsTool = Tool{
	Name:        "set_params",
	Description: "Set the maze generator parameters that match the brief.",
	Schema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "description": "short maze name"},
    "rows": {"type": "integer", "minimum": 5, "maximum": 41},
    "cols": {"type": "integer", "minimum": 5, "maximum": 41},
    "goals": {"type": "integer", "minimum": 0},
    "minSolutions": {"type": "integer", "minimum": 1, "maximum": 3},
    "maxSolutions": {"type": "integer", "minimum": 1, "maximum": 3},
    "length": {"type": "number", "minimum": 0, "maximum": 1, "description": "how far along the longest route the finish sits"},
    "decoys": {"type": "number", "minimum": 0, "maximum": 1, "description": "share of dead-end side branches kept"}
  },
  "required": ["rows", "cols", "goals", "minSolutions", "maxSolutions", "length", "decoys"]
}`),
}

// Brief asks the model for params once, and once more with the error if they were invalid.
func (b *Briefer) Brief(ctx context.Context, text string, profile style.Profile) (engine.Params, error) {
	prof, err := json.Marshal(profile)
	if err != nil {
		return engine.Params{}, err
	}
	req := Request{
		System:    briefSystem,
		Messages:  []Message{{Role: User, Text: fmt.Sprintf("Owner's style profile: %s\n\nBrief: %s", prof, text)}},
		Tools:     []Tool{paramsTool},
		ForceTool: paramsTool.Name,
		MaxTokens: 1024,
	}
	var lastErr error
	for range 2 {
		resp, err := b.model.Complete(ctx, req)
		if err != nil {
			return engine.Params{}, fmt.Errorf("brief: %w", err)
		}
		p, call, err := b.parse(resp)
		if err == nil {
			return p, nil
		}
		lastErr = err
		req.Messages = append(req.Messages, Message{Role: Assistant, Text: resp.Text, ToolCalls: resp.ToolCalls})
		if call == nil {
			req.Messages = append(req.Messages, Message{Role: User, Text: "That was invalid: call set_params with the parameters."})
			continue
		}
		req.Messages = append(req.Messages, Message{Role: User, ToolResults: []ToolResult{
			{CallID: call.ID, Content: "invalid: " + err.Error() + ". Call set_params again with fixed parameters.", IsError: true},
		}})
	}
	return engine.Params{}, fmt.Errorf("brief: %w", lastErr)
}

var errNoParams = errors.New("model did not call set_params")

func (b *Briefer) parse(resp Response) (engine.Params, *ToolCall, error) {
	for _, c := range resp.ToolCalls {
		if c.Name != paramsTool.Name {
			continue
		}
		var p engine.Params
		if err := json.Unmarshal(c.Input, &p); err != nil {
			return p, &c, fmt.Errorf("params are not valid JSON: %w", err)
		}
		if p.Rows > MaxSize || p.Cols > MaxSize {
			return p, &c, fmt.Errorf("%dx%d is above the %dx%d cap", p.Rows, p.Cols, MaxSize, MaxSize)
		}
		if err := b.validate(p); err != nil {
			return p, &c, err
		}
		return p, &c, nil
	}
	return engine.Params{}, nil, errNoParams
}
