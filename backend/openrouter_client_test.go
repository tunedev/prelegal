package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStreamChatReply_IncludesResponseBodyOnFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":{"message":"No auth credentials found"}}`))
	}))
	defer server.Close()

	client := newOpenRouterClient("")
	client.baseURL = server.URL

	_, err := client.StreamChatReply(context.Background(), []ChatMessage{{Role: "user", Content: "hi"}}, func(string) {})
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !strings.Contains(err.Error(), "No auth credentials found") {
		t.Errorf("expected error to include the response body so operators can diagnose failures, got: %v", err)
	}
	if !strings.Contains(err.Error(), "401") {
		t.Errorf("expected error to include the status code, got: %v", err)
	}
}

func TestStreamChatReply_TimesOutInsteadOfHangingForever(t *testing.T) {
	streamTimeout = 50 * time.Millisecond
	defer func() { streamTimeout = 45 * time.Second }()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"too late\"}}]}\n\n"))
	}))
	defer server.Close()

	client := newOpenRouterClient("test-key")
	client.baseURL = server.URL

	start := time.Now()
	_, err := client.StreamChatReply(context.Background(), []ChatMessage{{Role: "user", Content: "hi"}}, func(string) {})
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected a timeout error, got nil")
	}
	if elapsed > 400*time.Millisecond {
		t.Errorf("expected the call to time out around 50ms, took %v", elapsed)
	}
}

func TestStreamChatReply_StreamsChunksAndReturnsFullText(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decoding request body: %v", err)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("expected Authorization header, got %q", r.Header.Get("Authorization"))
		}
		if stream, _ := body["stream"].(bool); !stream {
			t.Errorf("expected stream:true in request body, got %v", body["stream"])
		}
		if _, hasFormat := body["response_format"]; hasFormat {
			t.Errorf("expected no response_format for the chat reply call, got %v", body["response_format"])
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"Hi\"}}]}\n\n"))
		w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\" there\"}}]}\n\n"))
		w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer server.Close()

	client := newOpenRouterClient("test-key")
	client.baseURL = server.URL

	var chunks []string
	full, err := client.StreamChatReply(context.Background(), []ChatMessage{{Role: "user", Content: "hello"}}, func(c string) {
		chunks = append(chunks, c)
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if full != "Hi there" {
		t.Errorf("expected full text %q, got %q", "Hi there", full)
	}
	if len(chunks) != 2 {
		t.Errorf("expected 2 chunks, got %v", chunks)
	}
}

// mndaExtraction returns a valid ExtractedDoc JSON body for the mnda spec,
// letting callers override the party1 name/title for assertions.
func mndaExtraction(p1name, p1title string) string {
	doc := map[string]any{
		"parties": map[string]any{
			"party1": map[string]any{"name": p1name, "title": p1title, "company": "", "address": ""},
			"party2": map[string]any{"name": "", "title": "", "company": "", "address": ""},
		},
		"fields": map[string]any{
			"purpose": "", "effectiveDate": "", "mndaTerm": "", "confidentialityTerm": "",
			"governingLaw": "", "jurisdiction": "", "modifications": "",
		},
	}
	b, _ := json.Marshal(doc)
	return string(b)
}

func testSpec(t *testing.T) DocumentSpec {
	spec, ok := lookupDocument("mnda")
	if !ok {
		t.Fatal("mnda spec not found in registry")
	}
	return spec
}

func TestExtractDoc_StripsMarkdownCodeFenceIfPresent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Some models wrap structured JSON output in a markdown code fence
		// despite strict json_schema mode being requested.
		fenced := "```json\n" + mndaExtraction("Alice", "") + "\n```"
		resp := map[string]any{"choices": []map[string]any{{"message": map[string]any{"content": fenced}}}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newOpenRouterClient("test-key")
	client.baseURL = server.URL

	data, err := client.ExtractDoc(context.Background(), []ChatMessage{{Role: "user", Content: "I'm Alice"}}, testSpec(t))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.Parties["party1"].Name != "Alice" {
		t.Errorf("expected party1 name Alice, got %+v", data.Parties["party1"])
	}
}

func TestExtractDoc_TrimsWhitespaceOnlyFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Some models return a single space instead of a true empty string
		// for fields the user hasn't mentioned yet, which would defeat the
		// frontend's `value || 'placeholder'` fallback logic.
		resp := map[string]any{"choices": []map[string]any{{"message": map[string]any{"content": mndaExtraction("Alice", " ")}}}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newOpenRouterClient("test-key")
	client.baseURL = server.URL

	data, err := client.ExtractDoc(context.Background(), []ChatMessage{{Role: "user", Content: "I'm Alice"}}, testSpec(t))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.Parties["party1"].Name != "Alice" {
		t.Errorf("expected party1 name Alice, got %q", data.Parties["party1"].Name)
	}
	if data.Parties["party1"].Title != "" || data.Fields["governingLaw"] != "" {
		t.Errorf("expected whitespace-only fields to be trimmed to empty string, got %+v", data)
	}
}

func TestExtractDoc_ExpandsJobTitleAbbreviations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{"choices": []map[string]any{{"message": map[string]any{"content": mndaExtraction("Bob", "cto")}}}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newOpenRouterClient("test-key")
	client.baseURL = server.URL

	data, err := client.ExtractDoc(context.Background(), []ChatMessage{{Role: "user", Content: "Bob, cto"}}, testSpec(t))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := data.Parties["party1"].Title; got != "Chief Technology Officer" {
		t.Errorf("expected the title abbreviation to be expanded to Chief Technology Officer, got %q", got)
	}
}

func TestExtractDoc_ExcludesWildcardFreeRouterFromModelList(t *testing.T) {
	// openrouter/free is a wildcard that can route to any free model,
	// including very small/unreliable ones observed in production to truncate
	// structured JSON output. The extraction call needs correctness more than
	// the conversational reply does, so it uses a curated list.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)

		models, _ := body["models"].([]any)
		for _, m := range models {
			if m == "openrouter/free" {
				t.Errorf("expected extraction model list to exclude the openrouter/free wildcard router, got %v", models)
			}
		}
		if len(models) == 0 {
			t.Errorf("expected a non-empty models list, got %v", body["models"])
		}

		resp := map[string]any{"choices": []map[string]any{{"message": map[string]any{"content": mndaExtraction("", "")}}}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newOpenRouterClient("test-key")
	client.baseURL = server.URL

	if _, err := client.ExtractDoc(context.Background(), []ChatMessage{{Role: "user", Content: "hi"}}, testSpec(t)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExtractDoc_RetriesOnceOnMalformedResponse(t *testing.T) {
	retryDelay = 0
	defer func() { retryDelay = 2 * time.Second }()

	attempt := 0
	var modelsPerAttempt [][]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt++
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		models, _ := body["models"].([]any)
		modelsPerAttempt = append(modelsPerAttempt, models)
		w.Header().Set("Content-Type", "application/json")

		if attempt == 1 {
			// Simulates a truncated/malformed structured-output response.
			resp := map[string]any{"choices": []map[string]any{{"message": map[string]any{"content": `{"fields": {"purpose"`}}}}
			json.NewEncoder(w).Encode(resp)
			return
		}

		resp := map[string]any{"choices": []map[string]any{{"message": map[string]any{"content": mndaExtraction("Alice", "")}}}}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newOpenRouterClient("test-key")
	client.baseURL = server.URL

	data, err := client.ExtractDoc(context.Background(), []ChatMessage{{Role: "user", Content: "I'm Alice"}}, testSpec(t))
	if err != nil {
		t.Fatalf("expected the retry to succeed, got error: %v", err)
	}
	if data.Parties["party1"].Name != "Alice" {
		t.Errorf("expected party1 name Alice from the retried response, got %+v", data.Parties["party1"])
	}
	if attempt != 2 {
		t.Fatalf("expected exactly 2 attempts (1 failure + 1 retry), got %d", attempt)
	}
	for _, m := range modelsPerAttempt[0] {
		if m == "openrouter/free" {
			t.Errorf("expected the first attempt to use the curated model list, got %v", modelsPerAttempt[0])
		}
	}
	found := false
	for _, m := range modelsPerAttempt[1] {
		if m == "openrouter/free" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected the retry to widen the model list to include openrouter/free as a last resort, got %v", modelsPerAttempt[1])
	}
}

func TestExtractDoc_TimesOutEachAttemptInsteadOfHangingForever(t *testing.T) {
	extractionTimeout = 50 * time.Millisecond
	retryDelay = 0
	defer func() {
		extractionTimeout = 20 * time.Second
		retryDelay = 2 * time.Second
	}()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := newOpenRouterClient("test-key")
	client.baseURL = server.URL

	start := time.Now()
	_, err := client.ExtractDoc(context.Background(), []ChatMessage{{Role: "user", Content: "hi"}}, testSpec(t))
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected a timeout error, got nil")
	}
	if elapsed > 800*time.Millisecond {
		t.Errorf("expected both attempts to time out quickly (~100ms), took %v", elapsed)
	}
}

func TestExtractDoc_ParsesStructuredResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decoding request body: %v", err)
		}
		if stream, _ := body["stream"].(bool); stream {
			t.Errorf("expected stream:false for the extraction call, got %v", body["stream"])
		}
		format, ok := body["response_format"].(map[string]any)
		if !ok || format["type"] != "json_schema" {
			t.Errorf("expected response_format.type json_schema, got %v", body["response_format"])
		}
		if temp, ok := body["temperature"].(float64); !ok || temp != 0 {
			t.Errorf("expected temperature 0 for the extraction call to minimize hallucination, got %v", body["temperature"])
		}
		if maxTokens, ok := body["max_tokens"].(float64); !ok || maxTokens < 500 {
			t.Errorf("expected a generous explicit max_tokens so the JSON schema response can't be silently truncated, got %v", body["max_tokens"])
		}

		doc := map[string]any{
			"parties": map[string]any{
				"party1": map[string]any{"name": "Alice", "title": "CEO", "company": "Acme", "address": "1 Main St"},
				"party2": map[string]any{"name": "Bob", "title": "CTO", "company": "Beta", "address": "2 Side St"},
			},
			"fields": map[string]any{
				"purpose": "Evaluate partnership", "effectiveDate": "2026-01-01", "mndaTerm": "1 year from the Effective Date",
				"confidentialityTerm": "3 years", "governingLaw": "California", "jurisdiction": "San Francisco, California", "modifications": "",
			},
		}
		content, _ := json.Marshal(doc)
		resp := map[string]any{"choices": []map[string]any{{"message": map[string]any{"content": string(content)}}}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newOpenRouterClient("test-key")
	client.baseURL = server.URL

	data, err := client.ExtractDoc(context.Background(), []ChatMessage{{Role: "user", Content: "I'm Alice, CEO of Acme"}}, testSpec(t))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.Parties["party1"].Name != "Alice" || data.Parties["party1"].Company != "Acme" {
		t.Errorf("expected party1 Alice/Acme, got %+v", data.Parties["party1"])
	}
	if data.Parties["party2"].Title != "Chief Technology Officer" {
		t.Errorf("expected party2 title expanded to Chief Technology Officer, got %q", data.Parties["party2"].Title)
	}
	if data.Fields["governingLaw"] != "California" {
		t.Errorf("expected governingLaw California, got %q", data.Fields["governingLaw"])
	}
}

func TestClassifyDocument_ReturnsChosenID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{"choices": []map[string]any{{"message": map[string]any{"content": `{"documentType":"csa"}`}}}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := newOpenRouterClient("test-key")
	client.baseURL = server.URL

	got, err := client.ClassifyDocument(context.Background(), []ChatMessage{{Role: "user", Content: "I need a cloud service agreement"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "csa" {
		t.Errorf("expected documentType csa, got %q", got)
	}
}
