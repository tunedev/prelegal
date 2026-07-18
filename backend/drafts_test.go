package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestDrafts_RequireAuth(t *testing.T) {
	e := testServer(t)
	if rec := do(e, http.MethodGet, "/api/drafts", "", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 listing drafts without auth, got %d", rec.Code)
	}
}

func TestDrafts_CreateListGetUpdate(t *testing.T) {
	e := testServer(t)
	cookie := signUp(t, e, "owner@example.com", "password123")

	body := `{"documentType":"mnda","values":{"parties":{"party1":{"company":"Acme Inc"}},"fields":{}}}`
	rec := do(e, http.MethodPost, "/api/drafts", body, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 creating draft, got %d: %s", rec.Code, rec.Body.String())
	}
	var created struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	}
	json.Unmarshal(rec.Body.Bytes(), &created)
	if created.ID == 0 {
		t.Fatal("expected a new draft id")
	}
	if created.Title != "Mutual Non-Disclosure Agreement — Acme Inc" {
		t.Errorf("expected derived title with company, got %q", created.Title)
	}

	// List shows the draft.
	rec = do(e, http.MethodGet, "/api/drafts", "", cookie)
	var list []draftSummary
	json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list) != 1 || list[0].DocumentType != "mnda" {
		t.Fatalf("expected one mnda draft in the list, got %+v", list)
	}

	// Get returns the stored values.
	rec = do(e, http.MethodGet, "/api/drafts/"+itoa(created.ID), "", cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 getting draft, got %d", rec.Code)
	}
	if !contains(rec.Body.String(), "Acme Inc") {
		t.Errorf("expected stored values in the draft, got %s", rec.Body.String())
	}

	// Update changes the values.
	upd := `{"documentType":"mnda","values":{"parties":{"party1":{"company":"Globex LLC"}},"fields":{}}}`
	rec = do(e, http.MethodPut, "/api/drafts/"+itoa(created.ID), upd, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating draft, got %d: %s", rec.Code, rec.Body.String())
	}
	rec = do(e, http.MethodGet, "/api/drafts/"+itoa(created.ID), "", cookie)
	if !contains(rec.Body.String(), "Globex LLC") {
		t.Errorf("expected updated values, got %s", rec.Body.String())
	}
}

func TestDrafts_AreScopedToOwner(t *testing.T) {
	e := testServer(t)
	alice := signUp(t, e, "alice2@example.com", "password123")
	bob := signUp(t, e, "bob2@example.com", "password123")

	rec := do(e, http.MethodPost, "/api/drafts", `{"documentType":"mnda","values":{"parties":{},"fields":{}}}`, alice)
	var created struct {
		ID int64 `json:"id"`
	}
	json.Unmarshal(rec.Body.Bytes(), &created)

	// Bob cannot see Alice's draft in his list.
	rec = do(e, http.MethodGet, "/api/drafts", "", bob)
	var list []draftSummary
	json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list) != 0 {
		t.Errorf("expected Bob to have no drafts, got %+v", list)
	}

	// Bob cannot fetch Alice's draft by id.
	if rec := do(e, http.MethodGet, "/api/drafts/"+itoa(created.ID), "", bob); rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 fetching another user's draft, got %d", rec.Code)
	}
}

func TestDeriveTitle_FallsBackToDateWithoutCompany(t *testing.T) {
	title := deriveTitle("mnda", json.RawMessage(`{"parties":{"party1":{"company":""}},"fields":{}}`))
	if !contains(title, "Mutual Non-Disclosure Agreement — ") {
		t.Errorf("expected the document name prefix, got %q", title)
	}
	if contains(title, "—  ") {
		t.Errorf("expected a non-empty fallback after the dash, got %q", title)
	}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
