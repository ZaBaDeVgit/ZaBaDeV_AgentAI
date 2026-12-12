// Package agent implements ZaBaDeV's own standalone AI coding agent.
//
// It is model-agnostic in the style of the Strands Agents SDK: you pick a
// model with a "provider/name" string (for example "ollama/qwen2.5-coder:7b"
// or "google/gemini-2.0-flash") and the agent runs a ReAct tool-calling loop
// with built-in coding tools.
//
// The default provider is Ollama, which runs models locally on your own PC:
// free, unlimited and private. Free-tier cloud providers (Google Gemini,
// Groq, OpenRouter) are supported through OpenAI-compatible endpoints.
package agent

import (
	"context"
	"fmt"
	"strings"
)

// Message is a single chat message in the conversation.
type Message struct {
	Role       string     `json:"role"` // "system", "user", "assistant", "tool"
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolName   string     `json:"tool_name,omitempty"`
}

// ToolCall is a request from the model to invoke a tool.
type ToolCall struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

// ToolDef describes a tool to the model using an OpenAI-style JSON schema.
type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// Request is what the agent sends to a model on each turn.
type Request struct {
	Messages []Message
	Tools    []ToolDef
}

// Response is the model's answer for one turn: free text plus, optionally,
// tool calls the agent must execute before asking again.
type Response struct {
	Text      string
	ToolCalls []ToolCall
}

// Model is a chat model with tool-calling support. Stream invokes onText
// for every text delta as it arrives and returns the complete response.
type Model interface {
	// Name returns the "provider/name" identifier of the model.
	Name() string
	Stream(ctx context.Context, req Request, onText func(string)) (*Response, error)
}

// ParseModelRef splits a "provider/name" model reference. A bare name with
// no slash defaults to the ollama provider (local, free, unlimited).
func ParseModelRef(ref string) (provider, name string, err error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", "", fmt.Errorf("empty model reference")
	}
	if i := strings.Index(ref, "/"); i >= 0 {
		if strings.TrimSpace(ref[:i]) == "" || strings.TrimSpace(ref[i+1:]) == "" {
			return "", "", fmt.Errorf("invalid model reference %q", ref)
		}
		return strings.ToLower(ref[:i]), ref[i+1:], nil
	}
	return "ollama", ref, nil
}

// NewModel builds a Model for a "provider/name" reference.
//
// Supported providers:
//
//	ollama      local models, free and unlimited (default)
//	openai      OpenAI API (OPENAI_API_KEY)
//	google      Google Gemini free tier (GOOGLE_API_KEY / GEMINI_API_KEY)
//	groq        Groq free tier (GROQ_API_KEY)
//	openrouter  OpenRouter, free models available (OPENROUTER_API_KEY)
//	custom      any OpenAI-compatible endpoint (CUSTOM_BASE_URL, CUSTOM_API_KEY)
func NewModel(ref string) (Model, error) {
	provider, name, err := ParseModelRef(ref)
	if err != nil {
		return nil, err
	}

	switch provider {
	case "ollama":
		return &ollamaModel{name: name, baseURL: ollamaBaseURL()}, nil
	case "openai":
		return &openAICompatModel{
			provider: "openai",
			name:     name,
			baseURL:  "https://api.openai.com/v1",
			apiKey:   envFirst("OPENAI_API_KEY"),
		}, nil
	case "google":
		return &openAICompatModel{
			provider: "google",
			name:     name,
			baseURL:  "https://generativelanguage.googleapis.com/v1beta/openai",
			apiKey:   envFirst("GOOGLE_API_KEY", "GEMINI_API_KEY"),
		}, nil
	case "groq":
		return &openAICompatModel{
			provider: "groq",
			name:     name,
			baseURL:  "https://api.groq.com/openai/v1",
			apiKey:   envFirst("GROQ_API_KEY"),
		}, nil
	case "openrouter":
		return &openAICompatModel{
			provider: "openrouter",
			name:     name,
			baseURL:  "https://openrouter.ai/api/v1",
			apiKey:   envFirst("OPENROUTER_API_KEY"),
		}, nil
	case "custom":
		base := envFirst("CUSTOM_BASE_URL")
		if base == "" {
			return nil, fmt.Errorf("custom provider requires CUSTOM_BASE_URL to be set")
		}
		return &openAICompatModel{
			provider: "custom",
			name:     name,
			baseURL:  strings.TrimRight(base, "/"),
			apiKey:   envFirst("CUSTOM_API_KEY"),
		}, nil
	default:
		return nil, fmt.Errorf("unknown model provider %q (supported: ollama, openai, google, groq, openrouter, custom)", provider)
	}
}
