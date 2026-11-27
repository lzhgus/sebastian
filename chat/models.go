package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	sdk "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// Where the providers list their models. Tests point them at a server.
var (
	openAIURL     = "https://api.openai.com/v1"
	openRouterURL = "https://openrouter.ai/api/v1"
	googleURL     = "https://generativelanguage.googleapis.com/v1beta"
)

// ListModels asks the provider which models the key can use, so that the
// user picks one rather than recalls how its name is written.
func ListModels(ctx context.Context, c Config) ([]string, error) {
	if c.APIKey == "" && c.Provider != "custom" && c.Provider != "openrouter" { // OpenRouter's list is public
		return nil, errors.New("add the API key to see the provider's models")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	switch c.Provider {
	case "anthropic":
		var ids []string
		client := sdk.NewClient(option.WithAPIKey(c.APIKey))
		pages := client.Models.ListAutoPaging(ctx, sdk.ModelListParams{})
		for pages.Next() {
			ids = append(ids, pages.Current().ID)
		}
		return ids, pages.Err() // newest first, as Anthropic lists them
	case "openai":
		return openAIModels(ctx, openAIURL, c.APIKey)
	case "openrouter":
		return openAIModels(ctx, openRouterURL, c.APIKey)
	case "custom":
		if c.BaseURL == "" {
			return nil, errors.New("give the base URL to see the server's models")
		}
		return openAIModels(ctx, c.BaseURL, c.APIKey)
	case "google":
		return googleModels(ctx, googleURL, c.APIKey)
	}
	return nil, fmt.Errorf("provider %q: want anthropic, openai, google, openrouter or custom", c.Provider)
}

// openAIModels lists what a server with OpenAI's API has. It tells no chat
// model from the others, as those for speech or embeddings, so all are listed.
func openAIModels(ctx context.Context, base, key string) ([]string, error) {
	var res struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	header := http.Header{}
	if key != "" {
		header.Set("Authorization", "Bearer "+key)
	}
	if err := getJSON(ctx, strings.TrimRight(base, "/")+"/models", header, &res); err != nil {
		return nil, err
	}
	ids := []string{}
	for _, m := range res.Data {
		ids = append(ids, m.ID)
	}
	slices.Sort(ids)
	return ids, nil
}

// googleModels lists the Gemini models that answer prompts.
func googleModels(ctx context.Context, base, key string) ([]string, error) {
	var res struct {
		Models []struct {
			Name    string   `json:"name"` // "models/gemini-…"
			Methods []string `json:"supportedGenerationMethods"`
		} `json:"models"`
	}
	// The key in a header: a URL ends up in logs.
	if err := getJSON(ctx, base+"/models?pageSize=1000", http.Header{"X-Goog-Api-Key": {key}}, &res); err != nil {
		return nil, err
	}
	ids := []string{}
	for _, m := range res.Models {
		if slices.Contains(m.Methods, "generateContent") {
			ids = append(ids, strings.TrimPrefix(m.Name, "models/"))
		}
	}
	slices.Sort(ids)
	return ids, nil
}

func getJSON(ctx context.Context, url string, header http.Header, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header = header
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", res.Status, strings.TrimSpace(string(body[:min(len(body), 300)])))
	}
	return json.Unmarshal(body, out)
}
