package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

const sessionCookie = "prelegal_session"

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// newSignupHandler registers a new user, then logs them in by issuing a
// session cookie.
func newSignupHandler(db *sql.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		var creds credentials
		if err := c.Bind(&creds); err != nil {
			return badRequest(c, "invalid request body")
		}
		email := strings.TrimSpace(strings.ToLower(creds.Email))
		if !strings.Contains(email, "@") {
			return badRequest(c, "please enter a valid email address")
		}
		if len(creds.Password) < 8 {
			return badRequest(c, "password must be at least 8 characters")
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(creds.Password), bcrypt.DefaultCost)
		if err != nil {
			return serverError(c, "could not create account")
		}

		res, err := db.Exec(`INSERT INTO users (email, password_hash) VALUES (?, ?)`, email, string(hash))
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE") {
				return c.JSON(http.StatusConflict, map[string]string{"error": "an account with that email already exists"})
			}
			return serverError(c, "could not create account")
		}
		userID, _ := res.LastInsertId()

		if err := startSession(c, db, userID); err != nil {
			return serverError(c, "could not start session")
		}
		return c.JSON(http.StatusOK, map[string]string{"email": email})
	}
}

// newLoginHandler verifies credentials and issues a session cookie.
func newLoginHandler(db *sql.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		var creds credentials
		if err := c.Bind(&creds); err != nil {
			return badRequest(c, "invalid request body")
		}
		email := strings.TrimSpace(strings.ToLower(creds.Email))

		var userID int64
		var hash string
		err := db.QueryRow(`SELECT id, password_hash FROM users WHERE email = ?`, email).Scan(&userID, &hash)
		if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(creds.Password)) != nil {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "incorrect email or password"})
		}

		if err := startSession(c, db, userID); err != nil {
			return serverError(c, "could not start session")
		}
		return c.JSON(http.StatusOK, map[string]string{"email": email})
	}
}

// newLogoutHandler deletes the current session and clears the cookie.
func newLogoutHandler(db *sql.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		if cookie, err := c.Cookie(sessionCookie); err == nil {
			db.Exec(`DELETE FROM sessions WHERE token = ?`, cookie.Value)
		}
		clearSessionCookie(c)
		return c.NoContent(http.StatusNoContent)
	}
}

// meHandler returns the authenticated user. It must run behind authMiddleware.
func meHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"email": currentEmail(c)})
}

// newAuthMiddleware rejects requests without a valid session cookie and
// otherwise stores the current user's id and email in the request context.
func newAuthMiddleware(db *sql.DB) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			cookie, err := c.Cookie(sessionCookie)
			if err != nil {
				return unauthorized(c)
			}
			var userID int64
			var email string
			err = db.QueryRow(
				`SELECT u.id, u.email FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token = ?`,
				cookie.Value,
			).Scan(&userID, &email)
			if err != nil {
				return unauthorized(c)
			}
			c.Set("userID", userID)
			c.Set("email", email)
			return next(c)
		}
	}
}

func currentUserID(c echo.Context) int64 { id, _ := c.Get("userID").(int64); return id }
func currentEmail(c echo.Context) string { s, _ := c.Get("email").(string); return s }

// startSession creates a session row and sets the session cookie.
func startSession(c echo.Context, db *sql.DB, userID int64) error {
	token, err := newSessionToken()
	if err != nil {
		return err
	}
	if _, err := db.Exec(`INSERT INTO sessions (token, user_id) VALUES (?, ?)`, token, userID); err != nil {
		return err
	}
	setSessionCookie(c, token)
	return nil
}

func newSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func setSessionCookie(c echo.Context, token string) {
	c.SetCookie(&http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(7 * 24 * time.Hour),
	})
}

func clearSessionCookie(c echo.Context) {
	c.SetCookie(&http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func badRequest(c echo.Context, msg string) error {
	return c.JSON(http.StatusBadRequest, map[string]string{"error": msg})
}

func unauthorized(c echo.Context) error {
	return c.JSON(http.StatusUnauthorized, map[string]string{"error": "not authenticated"})
}

func serverError(c echo.Context, msg string) error {
	return c.JSON(http.StatusInternalServerError, map[string]string{"error": msg})
}
