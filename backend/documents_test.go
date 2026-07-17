package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestRegistry_EveryDocumentIsWellFormed(t *testing.T) {
	if len(documentSpecs) == 0 {
		t.Fatal("expected the document registry to be non-empty")
	}
	for _, spec := range documentSpecs {
		if spec.ID == "" || spec.Name == "" || spec.TemplateFile == "" {
			t.Errorf("document %q is missing id, name, or templateFile", spec.Name)
		}
		if len(spec.Parties) < 2 {
			t.Errorf("document %q should have at least two parties, got %d", spec.ID, len(spec.Parties))
		}
		if len(spec.Fields) == 0 {
			t.Errorf("document %q should have at least one field", spec.ID)
		}
		if _, err := templateMarkdown(spec.TemplateFile); err != nil {
			t.Errorf("document %q template not embedded: %v", spec.ID, err)
		}
	}
}

func TestExtractionSchema_RequiresPartiesAndFields(t *testing.T) {
	spec, _ := lookupDocument("csa")
	schema := extractionSchema(spec)["schema"].(map[string]any)

	required := schema["required"].([]string)
	if len(required) != 2 || required[0] != "parties" || required[1] != "fields" {
		t.Errorf("expected top-level required [parties fields], got %v", required)
	}

	fields := schema["properties"].(map[string]any)["fields"].(map[string]any)
	fieldRequired := fields["required"].([]string)
	if len(fieldRequired) != len(spec.Fields) {
		t.Errorf("expected %d required fields, got %d", len(spec.Fields), len(fieldRequired))
	}
}

func TestClassifySchema_EnumContainsEmptyAndEveryDocID(t *testing.T) {
	schema := classifySchema()["schema"].(map[string]any)
	enum := schema["properties"].(map[string]any)["documentType"].(map[string]any)["enum"].([]string)

	if enum[0] != "" {
		t.Errorf("expected the empty string as an allowed value for an undetermined choice, got %q", enum[0])
	}
	if len(enum) != len(documentSpecs)+1 {
		t.Errorf("expected enum of %d ids plus empty, got %d", len(documentSpecs), len(enum))
	}
}

func TestExpandTitle(t *testing.T) {
	cases := map[string]string{
		"cto":                      "Chief Technology Officer",
		"CTO":                      "Chief Technology Officer",
		"Ceo.":                     "Chief Executive Officer",
		"gc":                       "General Counsel",
		"Head of Legal":            "Head of Legal", // multi-word left untouched
		"Chief Technology Officer": "Chief Technology Officer",
	}
	for in, want := range cases {
		if got := expandTitle(in); got != want {
			t.Errorf("expandTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDocumentsHandler_ReturnsCatalog(t *testing.T) {
	e := echo.New()
	e.GET("/api/documents", documentsHandler)

	req := httptest.NewRequest(http.MethodGet, "/api/documents", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var items []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
		t.Fatalf("decoding catalog: %v", err)
	}
	if len(items) != len(documentSpecs) {
		t.Errorf("expected %d catalog items, got %d", len(documentSpecs), len(items))
	}
}

func TestDocumentHandler_ReturnsRenderedTerms(t *testing.T) {
	e := echo.New()
	e.GET("/api/documents/:id", documentHandler)

	req := httptest.NewRequest(http.MethodGet, "/api/documents/mnda", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decoding document: %v", err)
	}
	html, _ := body["termsHtml"].(string)
	if html == "" {
		t.Error("expected non-empty rendered termsHtml")
	}
}

func TestDocumentHandler_UnknownDocumentIs404(t *testing.T) {
	e := echo.New()
	e.GET("/api/documents/:id", documentHandler)

	req := httptest.NewRequest(http.MethodGet, "/api/documents/nope", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 for unknown document, got %d", rec.Code)
	}
}
