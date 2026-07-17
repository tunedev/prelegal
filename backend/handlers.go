package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
)

func healthHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

type chatRequest struct {
	Messages     []ChatMessage `json:"messages"`
	DocumentType string        `json:"documentType"`
}

// newChatHandler returns an Echo handler that streams a conversational reply
// as SSE "message" events, a "replyDone" marker, and then one final event:
// while no document is chosen it emits a "documentType" event with the
// classified document; once a document is chosen it emits a "formData" event
// with the current best-guess field values for that document.
func newChatHandler(client *OpenRouterClient) echo.HandlerFunc {
	return func(c echo.Context) error {
		var req chatRequest
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		}

		res := c.Response()
		res.Header().Set(echo.HeaderContentType, "text/event-stream")
		res.Header().Set("Cache-Control", "no-cache")
		res.Header().Set("Connection", "keep-alive")
		res.WriteHeader(http.StatusOK)

		spec, chosen := lookupDocument(req.DocumentType)
		systemPrompt := selectionSystemPrompt()
		if chosen {
			systemPrompt = gatheringSystemPrompt(spec)
		}

		replyMessages := append([]ChatMessage{{Role: "system", Content: systemPrompt}}, req.Messages...)
		reply, err := client.StreamChatReply(c.Request().Context(), replyMessages, func(chunk string) {
			writeSSEString(res, "message", chunk)
		})
		if err != nil {
			log.Printf("chat: streaming reply failed: %v", err)
			writeSSEString(res, "error", err.Error())
			return nil
		}
		writeSSE(res, "replyDone", "{}")

		transcript := append(req.Messages, ChatMessage{Role: "assistant", Content: reply})
		if chosen {
			emitFormData(c, res, client, transcript, spec)
		} else {
			emitDocumentType(c, res, client, transcript)
		}
		return nil
	}
}

// emitDocumentType classifies which document the user wants and sends it as a
// "documentType" event so the client can lock in and load that document.
func emitDocumentType(c echo.Context, res *echo.Response, client *OpenRouterClient, transcript []ChatMessage) {
	messages := append([]ChatMessage{{Role: "system", Content: classifySystemPrompt()}}, transcript...)
	docType, err := client.ClassifyDocument(c.Request().Context(), messages)
	if err != nil {
		log.Printf("chat: classifying document failed: %v", err)
		writeSSEString(res, "error", err.Error())
		return
	}
	payload, _ := json.Marshal(map[string]string{"documentType": docType})
	writeSSE(res, "documentType", string(payload))
}

// emitFormData extracts the current field values for the chosen document and
// sends them as a "formData" event.
func emitFormData(c echo.Context, res *echo.Response, client *OpenRouterClient, transcript []ChatMessage, spec DocumentSpec) {
	messages := append([]ChatMessage{{Role: "system", Content: extractionSystemPrompt(spec)}}, transcript...)
	data, err := client.ExtractDoc(c.Request().Context(), messages, spec)
	if err != nil {
		log.Printf("chat: extracting form data failed: %v", err)
		writeSSEString(res, "error", err.Error())
		return
	}
	formJSON, err := json.Marshal(data)
	if err != nil {
		return
	}
	writeSSE(res, "formData", string(formJSON))
}

// documentsHandler returns the catalog of supported documents.
func documentsHandler(c echo.Context) error {
	type item struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	items := make([]item, 0, len(documentSpecs))
	for _, d := range documentSpecs {
		items = append(items, item{ID: d.ID, Name: d.Name, Description: d.Description})
	}
	return c.JSON(http.StatusOK, items)
}

// documentHandler returns one document's parties, fields, and rendered
// standard-terms HTML for the preview.
func documentHandler(c echo.Context) error {
	spec, ok := lookupDocument(c.Param("id"))
	if !ok {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "unknown document"})
	}
	md, err := templateMarkdown(spec.TemplateFile)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "template unavailable"})
	}
	termsHTML, err := renderMarkdown(md)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "rendering template failed"})
	}
	return c.JSON(http.StatusOK, map[string]any{
		"id":        spec.ID,
		"name":      spec.Name,
		"parties":   spec.Parties,
		"fields":    spec.Fields,
		"termsHtml": termsHTML,
	})
}

// writeSSEString JSON-encodes value (so embedded newlines and other
// characters can't break the single-line SSE data field or the "\n\n"
// event-boundary protocol) and writes it as an SSE event.
func writeSSEString(res *echo.Response, event, value string) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return
	}
	writeSSE(res, event, string(encoded))
}

// writeSSE writes data, which must already be safe to place on a single line
// (e.g. JSON), as an SSE event and flushes it to the client.
func writeSSE(res *echo.Response, event, data string) {
	fmt.Fprintf(res, "event: %s\ndata: %s\n\n", event, data)
	res.Flush()
}
