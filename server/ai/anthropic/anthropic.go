// Package anthropic adapts Claude, through the official Go SDK, to the ai.Model port.
package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"

	"github.com/mondial7/maze/server/ai"
)

// Config picks the model. BaseURL and HTTP are for tests; MaxRetries < 0 keeps the SDK default.
type Config struct {
	APIKey     string
	Model      string
	Fallbacks  bool // ask the API to re-run a declined request on a fallback model
	BaseURL    string
	HTTP       *http.Client
	MaxRetries int
}

// Client is one Claude model.
type Client struct {
	sdk   sdk.Client
	model string
	fb    bool
}

func New(cfg Config) *Client {
	opts := []option.RequestOption{option.WithAPIKey(cfg.APIKey)}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	if cfg.HTTP != nil {
		opts = append(opts, option.WithHTTPClient(cfg.HTTP))
	}
	if cfg.MaxRetries >= 0 {
		opts = append(opts, option.WithMaxRetries(cfg.MaxRetries))
	}
	return &Client{sdk: sdk.NewClient(opts...), model: cfg.Model, fb: cfg.Fallbacks}
}

// ErrDeclined means the model refused the request.
var ErrDeclined = errors.New("model declined the request")

// Complete sends one Messages API request. Thinking is left to the model's default (adaptive on
// current models). Forced tool choice is rejected by current models, so ForceTool becomes an
// instruction in the system prompt and the roles check that the tool was called.
func (c *Client) Complete(ctx context.Context, req ai.Request) (ai.Response, error) {
	params, err := c.params(req)
	if err != nil {
		return ai.Response{}, err
	}
	msg, err := c.sdk.Beta.Messages.New(ctx, params)
	if err != nil {
		return ai.Response{}, fmt.Errorf("anthropic %s: %w", c.model, err)
	}
	if msg.StopReason == sdk.BetaStopReasonRefusal {
		return ai.Response{}, fmt.Errorf("anthropic %s: %w (%s)", c.model, ErrDeclined, msg.StopDetails.Category)
	}
	out := ai.Response{}
	for _, block := range msg.Content {
		switch b := block.AsAny().(type) {
		case sdk.BetaTextBlock:
			out.Text += b.Text
		case sdk.BetaToolUseBlock:
			out.ToolCalls = append(out.ToolCalls, ai.ToolCall{ID: b.ID, Name: b.Name, Input: json.RawMessage(b.JSON.Input.Raw())})
		}
	}
	if out.Opaque, err = json.Marshal(msg.ToParam().OfAssistant); err != nil {
		return ai.Response{}, fmt.Errorf("anthropic %s: keep content: %w", c.model, err)
	}
	return out, nil
}

func (c *Client) params(req ai.Request) (sdk.BetaMessageNewParams, error) {
	maxTokens := int64(req.MaxTokens)
	if maxTokens <= 0 {
		maxTokens = 16000
	}
	p := sdk.BetaMessageNewParams{Model: c.model, MaxTokens: maxTokens}
	system := req.System
	if req.ForceTool != "" {
		system += fmt.Sprintf("\n\nAnswer by calling the %s tool.", req.ForceTool)
	}
	if system != "" {
		p.System = []sdk.BetaTextBlockParam{{Text: system}}
	}
	for _, t := range req.Tools {
		var schema struct {
			Properties any      `json:"properties"`
			Required   []string `json:"required"`
		}
		if err := json.Unmarshal(t.Schema, &schema); err != nil {
			return p, fmt.Errorf("tool %s schema: %w", t.Name, err)
		}
		tool := sdk.BetaToolParam{
			Name:        t.Name,
			Description: param.NewOpt(t.Description),
			InputSchema: sdk.BetaToolInputSchemaParam{Properties: schema.Properties, Required: schema.Required},
		}
		p.Tools = append(p.Tools, sdk.BetaToolUnionParam{OfTool: &tool})
	}
	for _, m := range req.Messages {
		p.Messages = append(p.Messages, message(m))
	}
	if c.fb {
		p.Betas = []sdk.AnthropicBeta{sdk.AnthropicBetaServerSideFallback2026_07_01}
		p.Fallbacks = sdk.BetaFallbacksParamOfDefault()
	}
	return p, nil
}

func message(m ai.Message) sdk.BetaMessageParam {
	if m.Role == ai.Assistant {
		if len(m.Opaque) > 0 {
			// Replayed exactly as the API sent it, thinking blocks included.
			a := param.Override[sdk.BetaAssistantMessageParam](m.Opaque)
			return sdk.BetaMessageParam{OfAssistant: &a}
		}
		var blocks []sdk.BetaContentBlockParamUnion
		if m.Text != "" {
			blocks = append(blocks, sdk.NewBetaTextBlock(m.Text))
		}
		for _, tc := range m.ToolCalls {
			blocks = append(blocks, sdk.NewBetaToolUseBlock(tc.ID, tc.Input, tc.Name))
		}
		return sdk.BetaMessageParam{OfAssistant: &sdk.BetaAssistantMessageParam{Content: blocks}}
	}
	var blocks []sdk.BetaContentBlockParamUnion
	for _, r := range m.ToolResults {
		blocks = append(blocks, sdk.NewBetaToolResultBlock(r.CallID, r.Content, r.IsError))
	}
	if m.Text != "" {
		blocks = append(blocks, sdk.NewBetaTextBlock(m.Text))
	}
	return sdk.NewBetaUserMessage(blocks...)
}
