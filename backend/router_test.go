package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func testStaticFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html":    {Data: []byte("<html>index</html>")},
		"assets/app.js": {Data: []byte("console.log('app')")},
	}
}

// newTestDB returns a fresh, initialized database for a test.
func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := initDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("initializing test db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestRouter_ServesStaticAsset(t *testing.T) {
	e := newRouter(testStaticFS(), newOpenRouterClient("test-key"), newTestDB(t))

	req := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if rec.Body.String() != "console.log('app')" {
		t.Errorf("expected asset contents, got %q", rec.Body.String())
	}
}

func TestRouter_FallsBackToIndexForClientRoutes(t *testing.T) {
	e := newRouter(testStaticFS(), newOpenRouterClient("test-key"), newTestDB(t))

	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if rec.Body.String() != "<html>index</html>" {
		t.Errorf("expected index.html fallback, got %q", rec.Body.String())
	}
}

func TestRouter_RootServesSPANotAuthGated(t *testing.T) {
	// Regression: registering the authenticated routes must not wrap the SPA
	// root in auth middleware. An empty-prefix echo group would make "/"
	// return 401; the app must serve index.html to anonymous visitors so the
	// client-side guard can redirect them to /login.
	e := newRouter(testStaticFS(), newOpenRouterClient("test-key"), newTestDB(t))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected root to serve the SPA with 200, got %d", rec.Code)
	}
	if rec.Body.String() != "<html>index</html>" {
		t.Errorf("expected index.html at root, got %q", rec.Body.String())
	}
}

func TestRouter_HealthRouteNotOverriddenByStatic(t *testing.T) {
	e := newRouter(testStaticFS(), newOpenRouterClient("test-key"), newTestDB(t))

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	expected := `{"status":"ok"}` + "\n"
	if rec.Body.String() != expected {
		t.Errorf("expected health response, got %q", rec.Body.String())
	}
}
