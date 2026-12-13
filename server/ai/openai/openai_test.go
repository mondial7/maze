package openai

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

func TestCompleteSendsChatRequest(t *testing.T) {
	var got map[string]any
	var auth, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, path = r.Header.Get("Authorization"), r.URL.Path
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Errorf("request body: %v", err)
		}
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"thinking","tool_calls":[
			{"id":"c2","type":"function","function":{"name":"analyze","arguments":"{\"x\":1}"}}]}}]}`)
	}))
	defer srv.Close()

	c := New(Config{BaseURL: srv.URL + "/v1", APIKey: "k", Model: "glm-4.6", HTTP: srv.Client()})
	resp, err := c.Complete(context.Background(), ai.Request{
		System: "be brief",
		Messages: []ai.Message{
			{Role: ai.User, Text: "hi"},
			{Role: ai.Assistant, ToolCalls: []ai.ToolCall{{ID: "c1", Name: "set_cells", Input: json.RawMessage(`{"cells":[]}`)}}},
			{Role: ai.User, ToolResults: []ai.ToolResult{{CallID: "c1", Content: "refused", IsError: true}}},
		},
		Tools:     []ai.Tool{{Name: "analyze", Description: "solve", Schema: json.RawMessage(`{"type":"object"}`)}},
		ForceTool: "analyze",
		MaxTokens: 100,
	})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if auth != "Bearer k" || path != "/v1/chat/completions" {
		t.Errorf("auth %q path %q", auth, path)
	}
	if resp.Text != "thinking" || len(resp.ToolCalls) != 1 || resp.ToolCalls[0].ID != "c2" ||
		resp.ToolCalls[0].Name != "analyze" || string(resp.ToolCalls[0].Input) != `{"x":1}` {
		t.Errorf("resp = %+v", resp)
	}

	want := `{"max_tokens":100,"messages":[{"content":"be brief","role":"system"},{"content":"hi","role":"user"},` +
		`{"role":"assistant","tool_calls":[{"function":{"arguments":"{\"cells\":[]}","name":"set_cells"},"id":"c1","type":"function"}]},` +
		`{"content":"error: refused","role":"tool","tool_call_id":"c1"}],"model":"glm-4.6",` +
		`"tool_choice":{"function":{"name":"analyze"},"type":"function"},` +
		`"tools":[{"function":{"description":"solve","name":"analyze","parameters":{"type":"object"}},"type":"function"}]}`
	if b, _ := json.Marshal(got); string(b) != want {
		t.Errorf("request =\n%s\nwant\n%s", b, want)
	}
}

func TestCompleteErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"http error", 429, `{"error":{"message":"slow down"}}`, "slow down"},
		{"no choices", 200, `{"choices":[]}`, "no choices"},
		{"bad json", 200, `nope`, "decode"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			}))
			defer srv.Close()
			_, err := New(Config{BaseURL: srv.URL, Model: "m", HTTP: srv.Client()}).Complete(context.Background(), ai.Request{})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

func TestNoKeyNoAuthHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h := r.Header.Get("Authorization"); h != "" {
			t.Errorf("Authorization = %q, want none (Ollama needs no key)", h)
		}
		io.WriteString(w, `{"choices":[{"message":{"content":"ok"}}]}`)
	}))
	defer srv.Close()
	resp, err := New(Config{BaseURL: srv.URL, Model: "llama3", HTTP: srv.Client()}).Complete(context.Background(), ai.Request{})
	if err != nil || resp.Text != "ok" {
		t.Errorf("resp %+v err %v", resp, err)
	}
}
