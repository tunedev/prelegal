package main

import (
	"database/sql"
	"io/fs"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// newRouter wires up the API routes and serves staticFS as a single-page
// app, falling back to index.html for any path that isn't a real asset.
func newRouter(staticFS fs.FS, chatClient *OpenRouterClient, db *sql.DB) *echo.Echo {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.GET("/api/health", healthHandler)
	e.GET("/api/documents", documentsHandler)
	e.GET("/api/documents/:id", documentHandler)
	e.POST("/api/chat", newChatHandler(chatClient))

	// Public auth endpoints.
	e.POST("/api/signup", newSignupHandler(db))
	e.POST("/api/login", newLoginHandler(db))
	e.POST("/api/logout", newLogoutHandler(db))

	// Authenticated endpoints: the current user and their saved documents.
	// The middleware is attached per-route rather than via e.Group("", ...):
	// an empty-prefix group makes Echo register catch-all routes that would
	// wrap the SPA root in auth and return 401 for "/".
	auth := newAuthMiddleware(db)
	e.GET("/api/me", meHandler, auth)
	e.GET("/api/drafts", newListDraftsHandler(db), auth)
	e.POST("/api/drafts", newCreateDraftHandler(db), auth)
	e.GET("/api/drafts/:id", newGetDraftHandler(db), auth)
	e.PUT("/api/drafts/:id", newUpdateDraftHandler(db), auth)
	e.DELETE("/api/drafts/:id", newDeleteDraftHandler(db), auth)

	fileServer := http.FileServer(http.FS(staticFS))
	e.GET("/*", echo.WrapHandler(spaFallback(staticFS, fileServer)))

	return e
}

func spaFallback(staticFS fs.FS, fileServer http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path != "/" {
			if _, err := fs.Stat(staticFS, path[1:]); err != nil {
				r.URL.Path = "/"
			}
		}
		fileServer.ServeHTTP(w, r)
	}
}
