// Package providers builds models from "provider:model" settings, so each AI role can use a
// different provider and none is locked in.
package providers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/mondial7/maze/server/ai"
	"github.com/mondial7/maze/server/ai/anthropic"
	"github.com/mondial7/maze/server/ai/openai"
)

// Spec is one parsed model setting.
type Spec struct {
	Provider  string
	Model     string
	APIKey    string
	BaseURL   string // OpenAI-compatible providers only
	Fallbacks bool   // Anthropic only: server-side fallback on a refusal
}

type provider struct {
	keyEnv      string
	baseURL     string // empty: Anthropic SDK
	baseURLEnv  string
	keyOptional bool
}

var known = map[string]provider{
	"anthropic":   {keyEnv: "ANTHROPIC_API_KEY"},
	"openai":      {keyEnv: "OPENAI_API_KEY", baseURL: "https://api.openai.com/v1", baseURLEnv: "OPENAI_BASE_URL"},
	"openrouter":  {keyEnv: "OPENROUTER_API_KEY", baseURL: "https://openrouter.ai/api/v1"},
	"gemini":      {keyEnv: "GEMINI_API_KEY", baseURL: "https://generativelanguage.googleapis.com/v1beta/openai"},
	"huggingface": {keyEnv: "HF_TOKEN", baseURL: "https://router.huggingface.co/v1"},
	"ollama":      {keyOptional: true, baseURL: "http://localhost:11434/v1", baseURLEnv: "OLLAMA_BASE_URL"},
}

// fallbackModels are the Claude models that take server-side fallbacks.
var fallbackModels = []string{"claude-opus-5-5", "claude-opus-5", "claude-sonnet-5-5", "claude-fable-5-1", "claude-fable-5-2"}

// Parse reads "provider:model" and the provider's settings from env. The model id may hold
// colons of its own (ollama:llama3.1:8b).
func Parse(spec string, env func(string) string) (Spec, error) {
	name, model, ok := strings.Cut(spec, ":")
	if !ok || name == "" || model == "" {
		return Spec{}, fmt.Errorf("%q: want provider:model", spec)
	}
	p, ok := known[name]
	if !ok {
		return Spec{}, fmt.Errorf("%q: unknown provider %q", spec, name)
	}
	s := Spec{Provider: name, Model: model, BaseURL: p.baseURL}
	if p.keyEnv != "" {
		s.APIKey = env(p.keyEnv)
		if s.APIKey == "" && !p.keyOptional {
			return Spec{}, fmt.Errorf("%q: %s is not set", spec, p.keyEnv)
		}
	}
	if p.baseURLEnv != "" && env(p.baseURLEnv) != "" {
		s.BaseURL = env(p.baseURLEnv)
	}
	if name == "anthropic" {
		for _, m := range fallbackModels {
			s.Fallbacks = s.Fallbacks || model == m
		}
	}
	return s, nil
}

// Build makes the model for s. httpc may be nil for the default client.
func Build(s Spec, httpc *http.Client) ai.Model {
	if s.Provider == "anthropic" {
		return anthropic.New(anthropic.Config{APIKey: s.APIKey, Model: s.Model, Fallbacks: s.Fallbacks, HTTP: httpc, MaxRetries: -1})
	}
	return openai.New(openai.Config{BaseURL: s.BaseURL, APIKey: s.APIKey, Model: s.Model, HTTP: httpc})
}

// Roles holds one model per AI role; nil means the role is not configured.
type Roles struct {
	Brief, Design, Critic, Batch ai.Model
}

// RolesFromEnv reads MAZE_AI_BRIEF, MAZE_AI_DESIGN, MAZE_AI_CRITIC and MAZE_AI_BATCH.
func RolesFromEnv(env func(string) string, httpc *http.Client) (Roles, error) {
	var r Roles
	for _, role := range []struct {
		key string
		dst *ai.Model
	}{
		{"MAZE_AI_BRIEF", &r.Brief},
		{"MAZE_AI_DESIGN", &r.Design},
		{"MAZE_AI_CRITIC", &r.Critic},
		{"MAZE_AI_BATCH", &r.Batch},
	} {
		v := env(role.key)
		if v == "" {
			continue
		}
		s, err := Parse(v, env)
		if err != nil {
			return Roles{}, fmt.Errorf("%s: %w", role.key, err)
		}
		*role.dst = Build(s, httpc)
	}
	return r, nil
}
