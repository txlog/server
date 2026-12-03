package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	sessionCookie   = "session_id"
	sessionLifetime = 7 * 24 * time.Hour
)

// SetCookie sets an HTTP-only cookie for the whole site, marked Secure except
// in debug mode, where the server usually runs over plain HTTP.
func SetCookie(c *gin.Context, name, value string, maxAge time.Duration) {
	c.SetCookie(name, value, int(maxAge.Seconds()), "/", "", os.Getenv("GIN_MODE") != "debug", true)
}

// ClearCookie removes a cookie set by SetCookie.
func ClearCookie(c *gin.Context, name string) {
	c.SetCookie(name, "", -1, "/", "", os.Getenv("GIN_MODE") != "debug", true)
}

// StartSession signs the user in on this browser.
func StartSession(c *gin.Context, db *sql.DB, userID int) error {
	id, err := randomToken(32)
	if err != nil {
		return fmt.Errorf("failed to generate session ID: %w", err)
	}
	_, err = db.Exec(`
		INSERT INTO user_sessions (id, user_id, created_at, expires_at, is_active)
		VALUES ($1, $2, NOW(), $3, true)`, id, userID, time.Now().Add(sessionLifetime))
	if err != nil {
		return fmt.Errorf("failed to create user session: %w", err)
	}
	SetCookie(c, sessionCookie, id, sessionLifetime)
	return nil
}

// EndSession signs this browser out.
func EndSession(c *gin.Context, db *sql.DB) error {
	defer ClearCookie(c, sessionCookie)
	id, err := c.Cookie(sessionCookie)
	if err != nil || id == "" {
		return nil
	}
	_, err = db.Exec(`UPDATE user_sessions SET is_active = false WHERE id = $1`, id)
	return err
}

// SessionUser returns the active user signed in on this browser, or nil when
// there is none.
func SessionUser(c *gin.Context, db *sql.DB) (*User, error) {
	id, err := c.Cookie(sessionCookie)
	if err != nil {
		return nil, nil
	}
	user, err := scanUser(db.QueryRow(`
		SELECT `+userColumns+` FROM users
		WHERE is_active AND id = (
			SELECT user_id FROM user_sessions
			WHERE id = $1 AND is_active AND expires_at > NOW()
		)`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return user, err
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// LoginError is a failed sign-in. Code names the reason for the login page;
// it never tells an unknown user from a wrong password.
type LoginError struct {
	Code string
	Err  error
}

func (e *LoginError) Error() string { return e.Code + ": " + e.Err.Error() }
func (e *LoginError) Unwrap() error { return e.Err }
