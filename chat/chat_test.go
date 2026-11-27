package chat

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"charm.land/fantasy"

	"github.com/lzhgus/sebastian/core"
)

// The tools as the agent sees and runs them. The models themselves need a
// key and a network, so nothing here calls one.
func TestAgentTools(t *testing.T) {
	store := core.Store{Dir: t.TempDir()}
	byName := map[string]fantasy.AgentTool{}
	for _, tool := range agentTools(store) {
		info := tool.Info()
		if info.Description == "" || len(info.Parameters) == 0 || len(info.Required) == 0 {
			t.Errorf("%s: incomplete info %+v", info.Name, info)
		}
		byName[info.Name] = tool
	}
	if info := byName["list"].Info(); !slices.Equal(info.Required, []string{"view"}) || info.Parameters["view"] == nil {
		t.Fatalf("list info = %+v", info)
	}

	res, err := byName["add"].Run(context.Background(), fantasy.ToolCall{Input: `{"title": "Buy milk"}`})
	if err != nil || res.IsError || !strings.Contains(res.Content, "added todo buy-milk") {
		t.Fatalf("add = %+v, %v", res, err)
	}
	// A bad call is a result for the model, not an error that ends the turn.
	res, err = byName["add"].Run(context.Background(), fantasy.ToolCall{Input: `{"title": "x", "when": "tomorrow"}`})
	if err != nil || !res.IsError || !strings.Contains(res.Content, `when "tomorrow"`) {
		t.Fatalf("bad add = %+v, %v", res, err)
	}
	if items, err := store.Load(); err != nil || len(items) != 1 {
		t.Fatalf("Load = %d items, %v", len(items), err)
	}
}

func TestConfigSaysWhatIsMissing(t *testing.T) {
	for cfg, want := range map[Config]string{
		{Provider: "anthropic", APIKey: "k"}:           "no model",
		{Provider: "anthropic", Model: "m"}:            "no API key",
		{Provider: "custom", Model: "m"}:               "base URL",
		{Provider: "nope", Model: "m", APIKey: "k"}:    `provider "nope"`,
		{Provider: "", Model: "m", APIKey: "k"}:        `provider ""`,
		{Provider: "openai", Model: "", APIKey: "key"}: "no model",
	} {
		c := &Chat{}
		if _, err := c.Send(context.Background(), cfg, "hello", nil, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%+v: err = %v, want it to contain %q", cfg, err, want)
		}
	}
}

func TestListModels(t *testing.T) {
	var auth, google string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/models":
			auth = r.Header.Get("Authorization")
			fmt.Fprint(w, `{"data": [{"id": "qwen3"}, {"id": "llama4"}]}`)
		case r.URL.Path == "/google/models":
			google = r.Header.Get("X-Goog-Api-Key") + r.URL.RawQuery
			fmt.Fprint(w, `{"models": [
				{"name": "models/gemini-b", "supportedGenerationMethods": ["generateContent"]},
				{"name": "models/embedding-1", "supportedGenerationMethods": ["embedContent"]},
				{"name": "models/gemini-a", "supportedGenerationMethods": ["generateContent", "countTokens"]}]}`)
		default:
			http.Error(w, `{"error": "no such key"}`, http.StatusUnauthorized)
		}
	}))
	defer srv.Close()
	ctx := context.Background()

	// A server with OpenAI's API, as Ollama: the trailing slash is the user's.
	got, err := ListModels(ctx, Config{Provider: "custom", BaseURL: srv.URL + "/v1/", APIKey: "k"})
	if err != nil || !slices.Equal(got, []string{"llama4", "qwen3"}) || auth != "Bearer k" {
		t.Fatalf("custom = %v, %v (Authorization %q)", got, err, auth)
	}
	got, err = googleModels(ctx, srv.URL+"/google", "g")
	if err != nil || !slices.Equal(got, []string{"gemini-a", "gemini-b"}) || google != "gpageSize=1000" {
		t.Fatalf("google = %v, %v (%q)", got, err, google)
	}
	// What the server says of a bad key reaches the user.
	if _, err := ListModels(ctx, Config{Provider: "custom", BaseURL: srv.URL + "/nope"}); err == nil || !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "no such key") {
		t.Fatalf("bad key: %v", err)
	}
	for cfg, want := range map[Config]string{
		{Provider: "anthropic"}:         "add the API key",
		{Provider: "custom"}:            "base URL",
		{Provider: "nope", APIKey: "k"}: `provider "nope"`,
	} {
		if _, err := ListModels(ctx, cfg); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%+v: err = %v, want it to contain %q", cfg, err, want)
		}
	}
}
