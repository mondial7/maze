package providers

import (
	"strings"
	"testing"

	"github.com/mondial7/maze/server/ai/anthropic"
	"github.com/mondial7/maze/server/ai/openai"
)

func env(kv map[string]string) func(string) string {
	return func(k string) string { return kv[k] }
}

func TestParse(t *testing.T) {
	keys := env(map[string]string{
		"ANTHROPIC_API_KEY":  "ak",
		"OPENAI_API_KEY":     "ok",
		"OPENROUTER_API_KEY": "rk",
		"GEMINI_API_KEY":     "gk",
		"HF_TOKEN":           "hk",
	})
	tests := []struct {
		spec string
		env  func(string) string
		want Spec
	}{
		{"anthropic:claude-opus-5-5", keys, Spec{Provider: "anthropic", Model: "claude-opus-5-5", APIKey: "ak", Fallbacks: true}},
		{"anthropic:claude-haiku-4-5", keys, Spec{Provider: "anthropic", Model: "claude-haiku-4-5", APIKey: "ak"}},
		{"openai:gpt-5", keys, Spec{Provider: "openai", Model: "gpt-5", APIKey: "ok", BaseURL: "https://api.openai.com/v1"}},
		{"openai:local", env(map[string]string{"OPENAI_API_KEY": "x", "OPENAI_BASE_URL": "http://box:8000/v1"}), Spec{Provider: "openai", Model: "local", APIKey: "x", BaseURL: "http://box:8000/v1"}},
		{"openrouter:z-ai/glm-4.6", keys, Spec{Provider: "openrouter", Model: "z-ai/glm-4.6", APIKey: "rk", BaseURL: "https://openrouter.ai/api/v1"}},
		{"gemini:gemini-2.5-pro", keys, Spec{Provider: "gemini", Model: "gemini-2.5-pro", APIKey: "gk", BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai"}},
		{"huggingface:Qwen/Qwen3-32B", keys, Spec{Provider: "huggingface", Model: "Qwen/Qwen3-32B", APIKey: "hk", BaseURL: "https://router.huggingface.co/v1"}},
		{"ollama:llama3.1:8b", env(nil), Spec{Provider: "ollama", Model: "llama3.1:8b", BaseURL: "http://localhost:11434/v1"}},
	}
	for _, tt := range tests {
		t.Run(tt.spec, func(t *testing.T) {
			got, err := Parse(tt.spec, tt.env)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if got != tt.want {
				t.Errorf("Parse(%q) = %+v, want %+v", tt.spec, got, tt.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct{ spec, want string }{
		{"claude-opus-5-5", "provider:model"},
		{"anthropic:", "provider:model"},
		{"acme:model", "unknown provider"},
		{"anthropic:claude-opus-5-5", "ANTHROPIC_API_KEY"},
		{"openrouter:x", "OPENROUTER_API_KEY"},
	}
	for _, tt := range tests {
		t.Run(tt.spec, func(t *testing.T) {
			_, err := Parse(tt.spec, env(nil))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Parse(%q) err = %v, want it to mention %q", tt.spec, err, tt.want)
			}
		})
	}
}

func TestRolesFromEnv(t *testing.T) {
	r, err := RolesFromEnv(env(map[string]string{
		"MAZE_AI_DESIGN":    "anthropic:claude-opus-5-5",
		"MAZE_AI_CRITIC":    "ollama:llama3",
		"ANTHROPIC_API_KEY": "ak",
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Brief != nil || r.Batch != nil {
		t.Errorf("unconfigured roles = %v, %v; want nil", r.Brief, r.Batch)
	}
	if _, ok := r.Design.(*anthropic.Client); !ok {
		t.Errorf("Design = %T, want *anthropic.Client", r.Design)
	}
	if _, ok := r.Critic.(*openai.Client); !ok {
		t.Errorf("Critic = %T, want *openai.Client", r.Critic)
	}

	if _, err := RolesFromEnv(env(map[string]string{"MAZE_AI_BRIEF": "nope"}), nil); err == nil || !strings.Contains(err.Error(), "MAZE_AI_BRIEF") {
		t.Errorf("bad role err = %v, want it to name MAZE_AI_BRIEF", err)
	}
}
