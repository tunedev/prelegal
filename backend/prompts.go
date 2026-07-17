package main

import (
	"fmt"
	"strings"
)

// catalogList renders the supported documents as a bulleted list for prompts.
func catalogList() string {
	var b strings.Builder
	for _, d := range documentSpecs {
		fmt.Fprintf(&b, "- %s (id: %s): %s\n", d.Name, d.ID, d.Description)
	}
	return b.String()
}

// selectionSystemPrompt guides the reply while no document has been chosen
// yet: help the user pick a supported document, and handle requests for
// documents we don't support.
func selectionSystemPrompt() string {
	return `You are a friendly legal document assistant. You can help the user create one of these documents:

` + catalogList() + `
Your job right now is to figure out which of these documents the user wants.

- If the user's need clearly matches one of the supported documents, confirm which one you'll help them create and start guiding them.
- If the user asks for a document that is NOT in the list above, politely explain that you can't generate that specific document, then recommend the closest supported document from the list and ask if they'd like to proceed with it.
- If it's unclear what they need, ask a brief clarifying question.

Keep messages concise and friendly.`
}

// gatheringSystemPrompt guides the reply once a document is chosen: ask for
// the parties and fields conversationally.
func gatheringSystemPrompt(spec DocumentSpec) string {
	var b strings.Builder
	fmt.Fprintf(&b, "You are a friendly legal assistant helping a user fill out a %s.\n\n", spec.Name)
	b.WriteString("Ask conversational questions, one or two at a time, to learn the following, skipping anything already covered:\n")

	for _, p := range spec.Parties {
		fmt.Fprintf(&b, "- %s: full name, job title, company, and notice address\n", p.Label)
	}
	for _, f := range spec.Fields {
		fmt.Fprintf(&b, "- %s: %s\n", f.Label, f.AIHint)
	}

	b.WriteString("\nWhen a user gives a job title as an abbreviation (e.g. \"CTO\"), acknowledge it using the full, formal form (\"Chief Technology Officer\"), as befits a legal document.\n")
	b.WriteString("Keep messages concise and friendly. Fields are optional — don't force the user to answer everything. Once you have enough information, let the user know they can review the document preview and download it as a PDF.")
	return b.String()
}

// extractionSystemPrompt instructs the structured-output extraction call for
// a specific document.
func extractionSystemPrompt(spec DocumentSpec) string {
	return fmt.Sprintf(`Given the conversation so far, extract ONLY the values the user has explicitly stated for a %s, into the given JSON schema.

Critical rule: it is much better to leave a field empty than to guess. Never invent a name, company, address, date, or term the user did not actually say.

Normalization: capitalize proper nouns properly (people's names, company names, places). Expand job-title abbreviations to their formal form (e.g. "cto" becomes "Chief Technology Officer", "ceo" becomes "Chief Executive Officer"). Leave free-text fields (such as purpose or descriptions) in the user's own words.

Any field the user has not discussed must be an empty string.`, spec.Name)
}

// classifySystemPrompt instructs the structured-output document classifier.
func classifySystemPrompt() string {
	return `Given the conversation so far, determine which document the user wants to create, choosing from this list:

` + catalogList() + `
Return the id of the best-matching supported document. If the user has not yet made clear which document they want, or asked only for an unsupported document, return an empty string.`
}

// classifySchema is the strict schema for the document classifier.
func classifySchema() map[string]any {
	ids := make([]string, 0, len(documentSpecs)+1)
	ids = append(ids, "")
	for _, d := range documentSpecs {
		ids = append(ids, d.ID)
	}
	return map[string]any{
		"name":   "document_choice",
		"strict": true,
		"schema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"documentType": map[string]any{
					"type":        "string",
					"enum":        ids,
					"description": "The id of the supported document the user wants, or an empty string if undetermined.",
				},
			},
			"required":             []string{"documentType"},
			"additionalProperties": false,
		},
	}
}
