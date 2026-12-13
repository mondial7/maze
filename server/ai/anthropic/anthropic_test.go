package anthropic

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mondial7/maze/server/ai"
)

const toolUseReply = `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5",
 "content":[{"type":"thinking","thinking":"","signature":"sig-1"},{"type":"text","text":"checking"},
  {"type":"tool_use","id":"tu_2","name":"analyze","input":{"x":1}}],
 "stop_reason":"tool_use","stop_details":null,"stop_sequence":null,"usage":{"input_tokens":1,"output_tokens":1}}`

type captured struct {
	body   map[string]any
	header http.Header
}

func server(t *testing.T, status int, reply string) (*httptest.Server, *captured) {
	t.Helper()
	c := &captured{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.header = r.Header.Clone()
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &c.body); err != nil {
			t.Errorf("request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return srv, c
}

func newTest(srv *httptest.Server, fallbacks bool) *Client {
	return New(Config{APIKey: "test-key", Model: "claude-opus-5-5", Fallbacks: fallbacks, BaseURL: srv.URL, HTTP: srv.Client(), MaxRetries: 0})
}

func TestCompleteToolLoop(t *testing.T) {
	srv, got := server(t, 200, toolUseReply)
	c := newTest(srv, true)

	resp, err := c.Complete(context.Background(), ai.Request{
		System:    "be brief",
		Messages:  []ai.Message{{Role: ai.User, Text: "hi"}},
		Tools:     []ai.Tool{{Name: "analyze", Description: "solve", Schema: json.RawMessage(`{"type":"object","properties":{"x":{"type":"integer"}},"required":["x"]}`)}},
		ForceTool: "analyze",
		MaxTokens: 16000,
	})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if resp.Text != "checking" || len(resp.ToolCalls) != 1 || resp.ToolCalls[0].ID != "tu_2" || string(resp.ToolCalls[0].Input) != `{"x":1}` {
		t.Errorf("resp = %+v", resp)
	}
	if !strings.Contains(string(resp.Opaque), "sig-1") {
		t.Errorf("opaque %s does not keep the thinking block", resp.Opaque)
	}

	if got.body["model"] != "claude-opus-5-5" || got.body["max_tokens"] != float64(16000) || got.body["fallbacks"] != "default" {
		t.Errorf("body = %v", got.body)
	}
	if !strings.Contains(got.header.Get("Anthropic-Beta"), "server-side-fallback-2026-07-01") {
		t.Errorf("anthropic-beta = %q, want the fallback beta", got.header.Get("Anthropic-Beta"))
	}
	if tc, ok := got.body["tool_choice"]; ok && tc.(map[string]any)["type"] != "auto" {
		t.Errorf("tool_choice = %v; forced tool choice is rejected by current models", tc)
	}
	sys, _ := json.Marshal(got.body["system"])
	if !strings.Contains(string(sys), "be brief") || !strings.Contains(string(sys), "analyze") {
		t.Errorf("system = %s, want the prompt and an instruction to call analyze", sys)
	}
	tools, _ := json.Marshal(got.body["tools"])
	if !strings.Contains(string(tools), `"input_schema":{"properties":{"x":{"type":"integer"}},"required":["x"],"type":"object"}`) {
		t.Errorf("tools = %s", tools)
	}

	// The next turn replays the assistant content unchanged and sends the tool result.
	srv2, got2 := server(t, 200, `{"id":"m2","type":"message","role":"assistant","model":"m","content":[{"type":"text","text":"done"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`)
	c2 := newTest(srv2, false)
	_, err = c2.Complete(context.Background(), ai.Request{Messages: []ai.Message{
		{Role: ai.User, Text: "hi"},
		resp.AssistantMessage(),
		{Role: ai.User, ToolResults: []ai.ToolResult{{CallID: "tu_2", Content: "refused", IsError: true}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	msgs, _ := json.Marshal(got2.body["messages"])
	for _, want := range []string{`"signature":"sig-1"`, `"tool_use_id":"tu_2"`, `"is_error":true`} {
		if !strings.Contains(string(msgs), want) {
			t.Errorf("messages %s lack %s", msgs, want)
		}
	}
	if _, ok := got2.body["fallbacks"]; ok {
		t.Errorf("fallbacks sent although disabled")
	}
}

func TestCompleteWithoutOpaqueBuildsAssistantBlocks(t *testing.T) {
	srv, got := server(t, 200, `{"id":"m","type":"message","role":"assistant","model":"m","content":[],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`)
	_, err := newTest(srv, false).Complete(context.Background(), ai.Request{Messages: []ai.Message{
		{Role: ai.User, Text: "hi"},
		{Role: ai.Assistant, Text: "let me look", ToolCalls: []ai.ToolCall{{ID: "t1", Name: "analyze", Input: json.RawMessage(`{}`)}}},
		{Role: ai.User, ToolResults: []ai.ToolResult{{CallID: "t1", Content: "ok"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	msgs, _ := json.Marshal(got.body["messages"])
	for _, want := range []string{`"text":"let me look"`, `"type":"tool_use"`, `"id":"t1"`, `"tool_use_id":"t1"`} {
		if !strings.Contains(string(msgs), want) {
			t.Errorf("messages %s lack %s", msgs, want)
		}
	}
}

func TestCompleteErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		reply  string
		want   string
	}{
		{"api error", 400, `{"type":"error","error":{"type":"invalid_request_error","message":"bad thing"}}`, "400"},
		{"refusal", 200, `{"id":"m","type":"message","role":"assistant","model":"m","content":[],"stop_reason":"refusal","stop_details":{"type":"refusal","category":"cyber","explanation":"no"},"usage":{"input_tokens":1,"output_tokens":1}}`, "declined"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := server(t, tt.status, tt.reply)
			_, err := newTest(srv, false).Complete(context.Background(), ai.Request{Messages: []ai.Message{{Role: ai.User, Text: "x"}}})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}
