package main

import "strings"

// Party is one signing party's captured details.
type Party struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	Company string `json:"company"`
	Address string `json:"address"`
}

// ExtractedDoc holds the model's current best-guess values for a document,
// keyed by the spec's party-role keys and field keys.
type ExtractedDoc struct {
	Parties map[string]Party  `json:"parties"`
	Fields  map[string]string `json:"fields"`
}

const unmentionedFieldNote = " Leave as an empty string if the user has not explicitly stated this value yet — never guess or infer it."

// extractionSchema builds a strict JSON schema for the given document so the
// model returns exactly this document's parties and fields and nothing else.
func extractionSchema(spec DocumentSpec) map[string]any {
	partySchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"name":    textField("The party's full name"),
			"title":   textField("The party's job title, fully spelled out (e.g. \"Chief Technology Officer\", not \"CTO\")"),
			"company": textField("The party's company name"),
			"address": textField("The party's notice address (email or postal)"),
		},
		"required":             []string{"name", "title", "company", "address"},
		"additionalProperties": false,
	}

	partyProps := map[string]any{}
	partyKeys := make([]string, 0, len(spec.Parties))
	for _, p := range spec.Parties {
		partyProps[p.Key] = partySchema
		partyKeys = append(partyKeys, p.Key)
	}

	fieldProps := map[string]any{}
	fieldKeys := make([]string, 0, len(spec.Fields))
	for _, f := range spec.Fields {
		fieldProps[f.Key] = textField(f.AIHint)
		fieldKeys = append(fieldKeys, f.Key)
	}

	return map[string]any{
		"name":   "document_form_data",
		"strict": true,
		"schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"parties": map[string]any{
					"type":                 "object",
					"properties":           partyProps,
					"required":             partyKeys,
					"additionalProperties": false,
				},
				"fields": map[string]any{
					"type":                 "object",
					"properties":           fieldProps,
					"required":             fieldKeys,
					"additionalProperties": false,
				},
			},
			"required":             []string{"parties", "fields"},
			"additionalProperties": false,
		},
	}
}

func textField(label string) map[string]any {
	return map[string]any{"type": "string", "description": label + "." + unmentionedFieldNote}
}

// normalized returns a copy with whitespace trimmed and job-title
// abbreviations expanded, as a safety net over the extraction prompt.
func (d ExtractedDoc) normalized() ExtractedDoc {
	parties := make(map[string]Party, len(d.Parties))
	for k, p := range d.Parties {
		parties[k] = Party{
			Name:    strings.TrimSpace(p.Name),
			Title:   expandTitle(strings.TrimSpace(p.Title)),
			Company: strings.TrimSpace(p.Company),
			Address: strings.TrimSpace(p.Address),
		}
	}
	fields := make(map[string]string, len(d.Fields))
	for k, v := range d.Fields {
		fields[k] = strings.TrimSpace(v)
	}
	return ExtractedDoc{Parties: parties, Fields: fields}
}

// titleExpansions maps common job-title abbreviations to their formal,
// professionally expanded forms for use in a legal document.
var titleExpansions = map[string]string{
	"ceo":  "Chief Executive Officer",
	"cto":  "Chief Technology Officer",
	"cfo":  "Chief Financial Officer",
	"coo":  "Chief Operating Officer",
	"cio":  "Chief Information Officer",
	"ciso": "Chief Information Security Officer",
	"cmo":  "Chief Marketing Officer",
	"cpo":  "Chief Product Officer",
	"cro":  "Chief Revenue Officer",
	"clo":  "Chief Legal Officer",
	"gc":   "General Counsel",
	"vp":   "Vice President",
	"svp":  "Senior Vice President",
	"evp":  "Executive Vice President",
	"pres": "President",
	"exec": "Executive",
	"dir":  "Director",
	"mgr":  "Manager",
}

// expandTitle expands a title that is exactly a known abbreviation (ignoring
// case and a trailing period). Multi-word titles are left untouched so we
// never mangle a title the user spelled out themselves.
func expandTitle(title string) string {
	key := strings.ToLower(strings.TrimSuffix(title, "."))
	if expanded, ok := titleExpansions[key]; ok {
		return expanded
	}
	return title
}
