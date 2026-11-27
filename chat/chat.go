// Package chat is the assistant: a model of the user's choosing that reads
// and changes the to-dos with the tools.
package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"charm.land/fantasy"
	"charm.land/fantasy/providers/anthropic"
	"charm.land/fantasy/providers/google"
	"charm.land/fantasy/providers/openai"
	"charm.land/fantasy/providers/openaicompat"
	"charm.land/fantasy/providers/openrouter"

	"github.com/lzhgus/sebastian/core"
	"github.com/lzhgus/sebastian/tools"
)

// Config is whose model answers.
type Config struct {
	// Provider is anthropic, openai, google, openrouter, or custom for any
	// server that speaks OpenAI's chat completions at BaseURL, as Ollama does.
	Provider string `json:"provider"`
	Model    string `json:"model"`
	BaseURL  string `json:"baseURL"`
	APIKey   string `json:"-"` // kept in the system's keychain, not with the rest
}

// DefaultModel is the model a provider starts with. Only Anthropic's is
// known here: the others' names are the user's to give.
func DefaultModel(provider string) string {
	if provider == "anthropic" {
		return "claude-opus-5-5"
	}
	return ""
}

func (c Config) model(ctx context.Context) (fantasy.LanguageModel, error) {
	if c.Model == "" {
		return nil, errors.New("no model is chosen: name one in Settings")
	}
	if c.APIKey == "" && c.Provider != "custom" {
		return nil, errors.New("no API key: add one in Settings")
	}
	var p fantasy.Provider
	var err error
	switch c.Provider {
	case "anthropic":
		p, err = anthropic.New(anthropic.WithAPIKey(c.APIKey))
	case "openai":
		p, err = openai.New(openai.WithAPIKey(c.APIKey))
	case "google":
		p, err = google.New(google.WithGeminiAPIKey(c.APIKey))
	case "openrouter":
		p, err = openrouter.New(openrouter.WithAPIKey(c.APIKey))
	case "custom":
		if c.BaseURL == "" {
			return nil, errors.New("a custom provider needs its base URL, as http://localhost:11434/v1")
		}
		p, err = openaicompat.New(openaicompat.WithBaseURL(c.BaseURL), openaicompat.WithAPIKey(c.APIKey))
	default:
		return nil, fmt.Errorf("provider %q: want anthropic, openai, google, openrouter or custom", c.Provider)
	}
	if err != nil {
		return nil, err
	}
	return p.LanguageModel(ctx, c.Model)
}

const prompt = `You are Sebastian, the user's butler for their to-dos: brief, courteous, exact. Today is %s, %s.

Read and change the to-dos with the tools, and never say a change is made that a tool didn't make. Reply in the language the user writes in, in a few plain lines without headings.

When they tell you something to do, add it without asking, with dates as YYYY-MM-DD worked out from today. When they ask what is on, list rather than recall: the to-dos change outside this conversation.

To sort the inbox out, list the inbox and the projects, propose for each to-do a when, a project and tags in one short list, and update them only once they agree. Canceling keeps a to-do in the logbook, so prefer it; delete only on their word.`

// Chat is one conversation.
type Chat struct {
	Store core.Store

	mu      sync.Mutex
	history []fantasy.Message
}

// Reset starts the conversation over.
func (c *Chat) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.history = nil
}

// Send says text to the model and returns its reply, having run the tools it
// called. onText gets the reply as it is written and onTool each call as it
// is made; either may be nil.
func (c *Chat) Send(ctx context.Context, cfg Config, text string, onText func(delta string), onTool func(name, arguments string)) (string, error) {
	model, err := cfg.model(ctx)
	if err != nil {
		return "", err
	}
	now := time.Now()
	opts := []fantasy.AgentOption{
		fantasy.WithSystemPrompt(fmt.Sprintf(prompt, now.Format(time.DateOnly), now.Weekday())),
		fantasy.WithTools(agentTools(c.Store)...),
		// Sorting a long inbox out is a call a to-do: this is for a model that loops.
		fantasy.WithStopConditions(fantasy.StepCountIs(50)),
	}
	if cfg.Provider == "anthropic" {
		// The library's 4096 for Anthropic has to hold the model's thinking too.
		opts = append(opts, fantasy.WithMaxOutputTokens(16000))
	}

	c.mu.Lock()
	history := c.history
	c.mu.Unlock()
	res, err := fantasy.NewAgent(model, opts...).Stream(ctx, fantasy.AgentStreamCall{
		Prompt:   text,
		Messages: history,
		OnTextDelta: func(_, delta string) error {
			if onText != nil {
				onText(delta)
			}
			return nil
		},
		OnToolCall: func(call fantasy.ToolCallContent) error {
			if onTool != nil {
				onTool(call.ToolName, call.Input)
			}
			return nil
		},
	})
	if err != nil {
		return "", err
	}
	// A turn that failed leaves the history as it was, so it can be said again.
	history = append(history, fantasy.NewUserMessage(text))
	for _, step := range res.Steps {
		history = append(history, step.Messages...)
	}
	c.mu.Lock()
	c.history = history
	c.mu.Unlock()

	reply := strings.TrimSpace(res.Response.Content.Text())
	if reply == "" {
		reply = fmt.Sprintf("(the model gave no text: it stopped with %q)", res.Response.FinishReason)
	}
	return reply, nil
}

func agentTools(store core.Store) []fantasy.AgentTool {
	var out []fantasy.AgentTool
	for _, t := range tools.All() {
		out = append(out, &agentTool{tool: t, store: store})
	}
	return out
}

// agentTool is one of the tools as the library's agent runs them.
type agentTool struct {
	tool  tools.Tool
	store core.Store
	opts  fantasy.ProviderOptions
}

func (t *agentTool) Info() fantasy.ToolInfo {
	var schema struct {
		Properties map[string]any `json:"properties"`
		Required   []string       `json:"required"`
	}
	// The schemas are constants that the tools' test checks.
	json.Unmarshal(t.tool.Schema, &schema)
	return fantasy.ToolInfo{
		Name:        t.tool.Name,
		Description: t.tool.Description,
		Parameters:  schema.Properties,
		Required:    schema.Required,
	}
}

func (t *agentTool) Run(_ context.Context, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
	text, err := t.tool.Call(t.store, json.RawMessage(call.Input))
	if err != nil {
		// For the model to read and correct: a returned error would drop the message.
		return fantasy.NewTextErrorResponse(err.Error()), nil
	}
	return fantasy.NewTextResponse(text), nil
}

func (t *agentTool) ProviderOptions() fantasy.ProviderOptions        { return t.opts }
func (t *agentTool) SetProviderOptions(opts fantasy.ProviderOptions) { t.opts = opts }
