package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

var chatModels = []string{
	"openai/gpt-oss-120b:free",
	"qwen/qwen3-next-80b-a3b-instruct:free",
	"openrouter/free",
}

// extractionModels excludes the openrouter/free wildcard router used by
// chatModels. That router can land on very small, unreliable free models
// (observed in production: a 1.2B model that hit finish_reason "length"
// after producing only a couple of the schema's fields). Structured-output
// correctness matters more for extraction than for the conversational
// reply, so it sticks to the two named, more capable models.
var extractionModels = chatModels[:2]

type OpenRouterClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func newOpenRouterClient(apiKey string) *OpenRouterClient {
	return &OpenRouterClient{
		baseURL:    "https://openrouter.ai/api/v1",
		apiKey:     apiKey,
		httpClient: http.DefaultClient,
	}
}

// streamTimeout bounds the whole streamed reply call so a stuck or
// unresponsive free model can't hang the request forever. Overridden in
// tests.
var streamTimeout = 45 * time.Second

// StreamChatReply streams an unconstrained conversational reply, calling
// onChunk for each text delta, and returns the full accumulated reply.
func (c *OpenRouterClient) StreamChatReply(ctx context.Context, messages []ChatMessage, onChunk func(string)) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, streamTimeout)
	defer cancel()

	reqBody := map[string]any{
		"model":    chatModels[0],
		"models":   chatModels,
		"messages": messages,
		"stream":   true,
	}

	resp, err := c.post(ctx, reqBody)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	return streamOpenRouterChunks(resp.Body, onChunk)
}

// retryDelay is how long a structured-output call waits before retrying
// after a failure (e.g. a free model rate limit), so the retry isn't an
// instant repeat of whatever just failed. Overridden to 0 in tests.
var retryDelay = 2 * time.Second

// extractionTimeout bounds each structured-output attempt so a stuck or
// unresponsive free model can't hang the request forever. It must be
// generous enough for a free model to emit the largest documents' schemas
// (some have 20+ required fields, which are slow to constrained-decode at
// temperature 0), not just the small NDA the app first shipped with.
// Overridden in tests.
var extractionTimeout = 45 * time.Second

// ExtractDoc makes a structured-output call over the conversation, returning
// the model's current best-guess values for the given document. Free models
// occasionally return truncated/malformed JSON or a transient rate limit, so
// this retries once after a short delay, widening the model list to the full
// fallback chain.
func (c *OpenRouterClient) ExtractDoc(ctx context.Context, messages []ChatMessage, spec DocumentSpec) (ExtractedDoc, error) {
	schema := extractionSchema(spec)
	var data ExtractedDoc
	err := c.structuredCall(ctx, messages, schema, extractionModels, &data)
	if err != nil {
		if waitErr := sleep(ctx, retryDelay); waitErr != nil {
			return ExtractedDoc{}, waitErr
		}
		err = c.structuredCall(ctx, messages, schema, chatModels, &data)
	}
	if err != nil {
		return ExtractedDoc{}, err
	}
	return data.normalized(), nil
}

// ClassifyDocument returns the id of the supported document the user wants,
// or an empty string if it can't yet be determined.
func (c *OpenRouterClient) ClassifyDocument(ctx context.Context, messages []ChatMessage) (string, error) {
	var choice struct {
		DocumentType string `json:"documentType"`
	}
	err := c.structuredCall(ctx, messages, classifySchema(), extractionModels, &choice)
	if err != nil {
		if waitErr := sleep(ctx, retryDelay); waitErr != nil {
			return "", waitErr
		}
		err = c.structuredCall(ctx, messages, classifySchema(), chatModels, &choice)
	}
	if err != nil {
		return "", err
	}
	return choice.DocumentType, nil
}

// structuredCall makes a single non-streaming JSON-schema completion and
// decodes the model's message content into out.
func (c *OpenRouterClient) structuredCall(ctx context.Context, messages []ChatMessage, schema map[string]any, models []string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, extractionTimeout)
	defer cancel()

	reqBody := map[string]any{
		"model":       models[0],
		"models":      models,
		"messages":    messages,
		"stream":      false,
		"temperature": 0,
		// Some free models default to a small max output length, which can
		// silently truncate a JSON schema response.
		"max_tokens": 2000,
		"response_format": map[string]any{
			"type":        "json_schema",
			"json_schema": schema,
		},
	}

	resp, err := c.post(ctx, reqBody)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var completion struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&completion); err != nil {
		return fmt.Errorf("decoding completion: %w", err)
	}
	if len(completion.Choices) == 0 {
		return fmt.Errorf("no choices in completion response")
	}

	content := stripMarkdownCodeFence(completion.Choices[0].Message.Content)
	if err := json.Unmarshal([]byte(content), out); err != nil {
		return fmt.Errorf("parsing structured output: %w", err)
	}
	return nil
}

// sleep waits for d or until ctx is cancelled, whichever comes first.
func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// stripMarkdownCodeFence removes a leading/trailing ``` or ```json fence if
// present. Despite requesting strict json_schema output, some models still
// wrap their JSON response in a markdown code block.
func stripMarkdownCodeFence(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}

func (c *OpenRouterClient) post(ctx context.Context, body map[string]any) (*http.Response, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encoding request body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling OpenRouter: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("OpenRouter returned status %d: %s", resp.StatusCode, respBody)
	}
	return resp, nil
}
