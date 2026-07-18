package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func testServer(t *testing.T) *echo.Echo {
	return newRouter(testStaticFS(), newOpenRouterClient("test-key"), newTestDB(t))
}

func do(e *echo.Echo, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func sessionCookieFrom(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie {
			return c
		}
	}
	return nil
}

// signUp registers a user and returns their session cookie.
func signUp(t *testing.T, e *echo.Echo, email, password string) *http.Cookie {
	t.Helper()
	rec := do(e, http.MethodPost, "/api/signup", `{"email":"`+email+`","password":"`+password+`"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("signup failed: %d %s", rec.Code, rec.Body.String())
	}
	cookie := sessionCookieFrom(rec)
	if cookie == nil {
		t.Fatal("expected a session cookie after signup")
	}
	return cookie
}

func TestSignup_ThenMeReturnsUser(t *testing.T) {
	e := testServer(t)
	cookie := signUp(t, e, "alice@example.com", "password123")

	rec := do(e, http.MethodGet, "/api/me", "", cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/me, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "alice@example.com") {
		t.Errorf("expected /api/me to return the user's email, got %s", rec.Body.String())
	}
}

func TestSignup_RejectsShortPassword(t *testing.T) {
	e := testServer(t)
	rec := do(e, http.MethodPost, "/api/signup", `{"email":"a@b.com","password":"short"}`, nil)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for a too-short password, got %d", rec.Code)
	}
}

func TestSignup_RejectsDuplicateEmail(t *testing.T) {
	e := testServer(t)
	signUp(t, e, "dupe@example.com", "password123")

	rec := do(e, http.MethodPost, "/api/signup", `{"email":"dupe@example.com","password":"password123"}`, nil)
	if rec.Code != http.StatusConflict {
		t.Errorf("expected 409 for a duplicate email, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestLogin_WrongPasswordIsUnauthorized(t *testing.T) {
	e := testServer(t)
	signUp(t, e, "bob@example.com", "password123")

	rec := do(e, http.MethodPost, "/api/login", `{"email":"bob@example.com","password":"wrongpass"}`, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for a wrong password, got %d", rec.Code)
	}
}

func TestLogin_Succeeds(t *testing.T) {
	e := testServer(t)
	signUp(t, e, "carol@example.com", "password123")

	rec := do(e, http.MethodPost, "/api/login", `{"email":"carol@example.com","password":"password123"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for correct credentials, got %d: %s", rec.Code, rec.Body.String())
	}
	if sessionCookieFrom(rec) == nil {
		t.Error("expected a session cookie after login")
	}
}

func TestMe_WithoutCookieIsUnauthorized(t *testing.T) {
	e := testServer(t)
	rec := do(e, http.MethodGet, "/api/me", "", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 without a session cookie, got %d", rec.Code)
	}
}

func TestLogout_InvalidatesSession(t *testing.T) {
	e := testServer(t)
	cookie := signUp(t, e, "dave@example.com", "password123")

	if rec := do(e, http.MethodPost, "/api/logout", "", cookie); rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 from logout, got %d", rec.Code)
	}
	if rec := do(e, http.MethodGet, "/api/me", "", cookie); rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 after logout, got %d", rec.Code)
	}
}

func TestPasswordIsHashedNotStored(t *testing.T) {
	db := newTestDB(t)
	e := newRouter(testStaticFS(), newOpenRouterClient("test-key"), db)
	signUp(t, e, "eve@example.com", "password123")

	var hash string
	if err := db.QueryRow(`SELECT password_hash FROM users WHERE email = ?`, "eve@example.com").Scan(&hash); err != nil {
		t.Fatalf("querying hash: %v", err)
	}
	if hash == "password123" || !strings.HasPrefix(hash, "$2") {
		t.Errorf("expected a bcrypt hash, got %q", hash)
	}
}
