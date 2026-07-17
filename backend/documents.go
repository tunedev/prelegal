package main

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed assets/documents.json
var documentsJSON []byte

//go:embed all:assets/templates
var templatesFS embed.FS

// Field describes one fill-in value on a document's cover page.
type Field struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Kind   string `json:"kind"` // "text" or "date"
	AIHint string `json:"aiHint"`
}

// PartyRole is one signing party, captured as name/title/company/address.
type PartyRole struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// DocumentSpec is the data-driven definition of one supported document:
// its fields, parties, and the standard-terms template to render.
type DocumentSpec struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	Description  string      `json:"description"`
	TemplateFile string      `json:"templateFile"`
	Parties      []PartyRole `json:"parties"`
	Fields       []Field     `json:"fields"`
}

var documentSpecs []DocumentSpec
var documentByID = map[string]DocumentSpec{}

func init() {
	if err := json.Unmarshal(documentsJSON, &documentSpecs); err != nil {
		panic(fmt.Sprintf("loading documents.json: %v", err))
	}
	for _, d := range documentSpecs {
		documentByID[d.ID] = d
	}
}

// lookupDocument returns the spec for an ID and whether it was found.
func lookupDocument(id string) (DocumentSpec, bool) {
	d, ok := documentByID[id]
	return d, ok
}

// templateMarkdown returns the raw markdown for a document's standard terms.
func templateMarkdown(file string) (string, error) {
	b, err := templatesFS.ReadFile("assets/templates/" + file)
	if err != nil {
		return "", fmt.Errorf("reading template %q: %w", file, err)
	}
	return string(b), nil
}
