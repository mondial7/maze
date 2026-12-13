package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/mondial7/maze/engine"
	"github.com/mondial7/maze/server/style"
)

// Cell is a grid coordinate in API and tool JSON.
type Cell struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// Suggestion is one concrete change the critic proposes, with the cells it is about.
type Suggestion struct {
	Text  string `json:"text"`
	Cells []Cell `json:"cells"`
}

// Critique is the critic's view of a maze.
type Critique struct {
	Summary     string       `json:"summary"`
	Suggestions []Suggestion `json:"suggestions"`
}

// Critic reviews a maze against its engine report and the owner's style.
type Critic struct{ model Model }

func NewCritic(m Model) *Critic { return &Critic{model: m} }

var critiqueTool = Tool{
	Name:        "critique",
	Description: "Give your review: a short summary and concrete suggestions, each naming the cells it is about.",
	Schema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "summary": {"type": "string"},
    "suggestions": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "text": {"type": "string"},
          "cells": {"type": "array", "items": {"type": "object", "properties": {"row": {"type": "integer"}, "col": {"type": "integer"}}, "required": ["row", "col"]}}
        },
        "required": ["text", "cells"]
      }
    }
  },
  "required": ["summary", "suggestions"]
}`),
}

var errNoCritique = errors.New("model did not call critique")

// Critique asks the model for a review of m.
func (c *Critic) Critique(ctx context.Context, m *engine.Maze, r engine.Report, p style.Profile) (Critique, error) {
	rep, err := json.Marshal(r)
	if err != nil {
		return Critique{}, err
	}
	prof, err := json.Marshal(p)
	if err != nil {
		return Critique{}, err
	}
	prompt := fmt.Sprintf("Maze %q (row 0 on top):\n%s\n\nEngine report: %s\n\nOwner's style profile: %s",
		m.Name(), strings.Join(m.Text(), "\n"), rep, prof)
	req := Request{
		System:    criticSystem,
		Messages:  []Message{{Role: User, Text: prompt}},
		Tools:     []Tool{critiqueTool},
		ForceTool: critiqueTool.Name,
		MaxTokens: maxTokens,
	}
	// Some providers cannot force a tool, so a reply without the call gets one reminder.
	for range 2 {
		resp, err := c.model.Complete(ctx, req)
		if err != nil {
			return Critique{}, fmt.Errorf("critique: %w", err)
		}
		if out, ok, err := c.parse(m, resp); ok || err != nil {
			return out, err
		}
		req.Messages = append(req.Messages, resp.AssistantMessage(),
			Message{Role: User, Text: "Please answer by calling the critique tool."})
	}
	return Critique{}, errNoCritique
}

// parse reads the critique call in resp, if there is one. Cells outside the grid are dropped.
func (c *Critic) parse(m *engine.Maze, resp Response) (Critique, bool, error) {
	for _, call := range resp.ToolCalls {
		if call.Name != critiqueTool.Name {
			continue
		}
		var out Critique
		if err := json.Unmarshal(call.Input, &out); err != nil {
			return Critique{}, false, fmt.Errorf("critique: %w", err)
		}
		for i, s := range out.Suggestions {
			kept := []Cell{}
			for _, cell := range s.Cells {
				if cell.Row >= 0 && cell.Row < m.Rows() && cell.Col >= 0 && cell.Col < m.Cols() {
					kept = append(kept, cell)
				}
			}
			out.Suggestions[i].Cells = kept
		}
		return out, true, nil
	}
	return Critique{}, false, nil
}
