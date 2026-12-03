package controllers

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/auth"
)

// loginFailed sends the browser back to the login page, which explains code.
func loginFailed(c *gin.Context, code string, err error) {
	slog.Error("Login failed (" + code + "): " + err.Error())
	c.Redirect(http.StatusSeeOther, "/login?error="+code)
}

// signIn starts a session for a user the identity provider vouched for.
func signIn(c *gin.Context, db *sql.DB, user *auth.User) {
	if !user.IsActive {
		slog.Warn("User " + user.Email + " is not active")
		c.Redirect(http.StatusSeeOther, "/login?error=account_disabled")
		return
	}
	if err := auth.StartSession(c, db, user.ID); err != nil {
		loginFailed(c, "session_creation_failed", err)
		return
	}
	slog.Info("User " + user.Email + " logged in successfully")
	c.Redirect(http.StatusSeeOther, "/")
}

// GetLogin displays the login page.
func GetLogin(oidcService *auth.OIDCService, ldapService *auth.LDAPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(http.StatusOK, "login.html", gin.H{
			"title":        "Login - Txlog Server",
			"ldap_enabled": ldapService != nil,
			"oidc_enabled": oidcService != nil,
		})
	}
}

// PostLogin sends the browser to the OIDC provider.
func PostLogin(oidcService *auth.OIDCService) gin.HandlerFunc {
	return func(c *gin.Context) {
		state, err := auth.GenerateState()
		if err != nil {
			slog.Error("Failed to generate state: " + err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		auth.SetCookie(c, "oidc_state", state, 5*time.Minute)
		c.Redirect(http.StatusSeeOther, oidcService.AuthURL(state))
	}
}

// GetCallback completes the OIDC sign-in the provider redirected back from.
func GetCallback(oidcService *auth.OIDCService, db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := c.Query("code")
		if code == "" {
			loginFailed(c, "auth_failed", errors.New("authorization code is missing"))
			return
		}
		storedState, err := c.Cookie("oidc_state")
		if err != nil || storedState != c.Query("state") {
			loginFailed(c, "invalid_state", errors.New("state parameter mismatch"))
			return
		}
		auth.ClearCookie(c, "oidc_state")

		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()
		user, err := oidcService.SignIn(ctx, code)
		if err != nil {
			loginFailed(c, loginErrorCode(err), err)
			return
		}
		signIn(c, db, user)
	}
}

// PostLDAPLogin signs in with a directory username and password.
func PostLDAPLogin(ldapService *auth.LDAPService, db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		username, password := c.PostForm("username"), c.PostForm("password")
		if username == "" || password == "" {
			loginFailed(c, "invalid_credentials", errors.New("username or password is empty"))
			return
		}

		user, err := ldapService.Authenticate(username, password)
		if err != nil {
			loginFailed(c, loginErrorCode(err), err)
			return
		}
		signIn(c, db, user)
	}
}

// loginErrorCode names the reason a sign-in failed for the login page.
func loginErrorCode(err error) string {
	if le, ok := errors.AsType[*auth.LoginError](err); ok {
		return le.Code
	}
	return "auth_failed"
}

// PostLogout ends the session.
func PostLogout(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := auth.EndSession(c, db); err != nil {
			slog.Error("Failed to invalidate user session: " + err.Error())
		}
		c.Redirect(http.StatusSeeOther, "/")
	}
}
