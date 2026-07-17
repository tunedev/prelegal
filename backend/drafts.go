package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

// draftSummary is a saved document without its (potentially large) values,
// for the history list.
type draftSummary struct {
	ID           int64  `json:"id"`
	DocumentType string `json:"documentType"`
	Title        string `json:"title"`
	UpdatedAt    string `json:"updatedAt"`
}

type draftBody struct {
	DocumentType string          `json:"documentType"`
	Title        string          `json:"title"`
	Values       json.RawMessage `json:"values"`
}

// newListDraftsHandler returns the current user's saved documents, newest first.
func newListDraftsHandler(db *sql.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		rows, err := db.Query(
			`SELECT id, document_type, title, updated_at FROM documents WHERE user_id = ? ORDER BY updated_at DESC`,
			currentUserID(c),
		)
		if err != nil {
			return serverError(c, "could not load documents")
		}
		defer rows.Close()

		drafts := []draftSummary{}
		for rows.Next() {
			var d draftSummary
			if err := rows.Scan(&d.ID, &d.DocumentType, &d.Title, &d.UpdatedAt); err != nil {
				return serverError(c, "could not load documents")
			}
			drafts = append(drafts, d)
		}
		return c.JSON(http.StatusOK, drafts)
	}
}

// newGetDraftHandler returns one saved document, including its values.
func newGetDraftHandler(db *sql.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		var (
			d      draftSummary
			values string
		)
		err := db.QueryRow(
			`SELECT id, document_type, title, values_json, updated_at FROM documents WHERE id = ? AND user_id = ?`,
			c.Param("id"), currentUserID(c),
		).Scan(&d.ID, &d.DocumentType, &d.Title, &values, &d.UpdatedAt)
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "document not found"})
		}
		return c.JSON(http.StatusOK, map[string]any{
			"id":           d.ID,
			"documentType": d.DocumentType,
			"title":        d.Title,
			"values":       json.RawMessage(values),
			"updatedAt":    d.UpdatedAt,
		})
	}
}

// newCreateDraftHandler saves a new document for the current user.
func newCreateDraftHandler(db *sql.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		var body draftBody
		if err := c.Bind(&body); err != nil {
			return badRequest(c, "invalid request body")
		}
		if _, ok := documentByID[body.DocumentType]; !ok {
			return badRequest(c, "unknown document type")
		}
		title := strings.TrimSpace(body.Title)
		if title == "" {
			title = deriveTitle(body.DocumentType, body.Values)
		}

		res, err := db.Exec(
			`INSERT INTO documents (user_id, document_type, title, values_json) VALUES (?, ?, ?, ?)`,
			currentUserID(c), body.DocumentType, title, string(body.Values),
		)
		if err != nil {
			return serverError(c, "could not save document")
		}
		id, _ := res.LastInsertId()
		return c.JSON(http.StatusOK, map[string]any{"id": id, "title": title})
	}
}

// newUpdateDraftHandler updates a saved document's values and title.
func newUpdateDraftHandler(db *sql.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		var body draftBody
		if err := c.Bind(&body); err != nil {
			return badRequest(c, "invalid request body")
		}
		title := strings.TrimSpace(body.Title)
		if title == "" {
			title = deriveTitle(body.DocumentType, body.Values)
		}

		res, err := db.Exec(
			`UPDATE documents SET values_json = ?, title = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
			string(body.Values), title, time.Now().UTC().Format("2006-01-02 15:04:05"), c.Param("id"), currentUserID(c),
		)
		if err != nil {
			return serverError(c, "could not save document")
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "document not found"})
		}
		return c.JSON(http.StatusOK, map[string]any{"title": title})
	}
}

// newDeleteDraftHandler removes a saved document.
func newDeleteDraftHandler(db *sql.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		if _, err := db.Exec(`DELETE FROM documents WHERE id = ? AND user_id = ?`, c.Param("id"), currentUserID(c)); err != nil {
			return serverError(c, "could not delete document")
		}
		return c.NoContent(http.StatusNoContent)
	}
}

// deriveTitle builds a readable title from the document name and, if present,
// the first party's company; otherwise it falls back to the current date.
func deriveTitle(docType string, values json.RawMessage) string {
	spec, ok := documentByID[docType]
	name := docType
	if ok {
		name = spec.Name
	}

	var parsed struct {
		Parties map[string]struct {
			Company string `json:"company"`
		} `json:"parties"`
	}
	_ = json.Unmarshal(values, &parsed)
	if ok {
		for _, p := range spec.Parties {
			if company := strings.TrimSpace(parsed.Parties[p.Key].Company); company != "" {
				return name + " — " + company
			}
		}
	}
	return name + " — " + time.Now().Format("Jan 2, 2006")
}
