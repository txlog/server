package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type OIDCService struct {
	oauth2   oauth2.Config
	verifier *oidc.IDTokenVerifier
	db       *sql.DB
}

// NewOIDCService returns nil when OIDC is not configured. It reads:
//   - OIDC_CLIENT_ID: OAuth2 client ID
//   - OIDC_CLIENT_SECRET: OAuth2 client secret
//   - OIDC_ISSUER_URL: OIDC provider issuer URL (default: http://localhost:8090)
//   - OIDC_REDIRECT_URL: OAuth2 redirect URL (default: http://localhost:8080/auth/callback)
func NewOIDCService(db *sql.DB) (*OIDCService, error) {
	clientID := os.Getenv("OIDC_CLIENT_ID")
	clientSecret := os.Getenv("OIDC_CLIENT_SECRET")

	if clientID == "" || clientSecret == "" {
		return nil, nil
	}

	issuerURL := os.Getenv("OIDC_ISSUER_URL")
	if issuerURL == "" {
		issuerURL = "http://localhost:8090" // Default PocketID URL
	}

	redirectURL := os.Getenv("OIDC_REDIRECT_URL")
	if redirectURL == "" {
		redirectURL = "http://localhost:8080/auth/callback"
	}

	provider, err := oidc.NewProvider(context.Background(), issuerURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create OIDC provider: %w", err)
	}

	return &OIDCService{
		oauth2: oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Endpoint:     provider.Endpoint(),
			Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
		},
		verifier: provider.Verifier(&oidc.Config{ClientID: clientID}),
		db:       db,
	}, nil
}

// AuthURL returns the provider's sign-in URL.
func (s *OIDCService) AuthURL(state string) string {
	return s.oauth2.AuthCodeURL(state)
}

// SignIn redeems the authorization code the provider sent back, verifies the
// ID token and records the user it names. Errors are *LoginError.
func (s *OIDCService) SignIn(ctx context.Context, code string) (*User, error) {
	token, err := s.oauth2.Exchange(ctx, code)
	if err != nil {
		return nil, &LoginError{"token_exchange_failed", err}
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, &LoginError{"id_token_missing", errors.New("the token response has no ID token")}
	}
	idToken, err := s.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, &LoginError{"id_token_invalid", err}
	}
	var claims oidcClaims
	if err := idToken.Claims(&claims); err != nil {
		return nil, &LoginError{"id_token_invalid", err}
	}
	user, err := createOrUpdateOIDCUser(s.db, claims)
	var loginErr *LoginError
	if errors.As(err, &loginErr) {
		return nil, loginErr
	}
	if err != nil {
		return nil, &LoginError{"user_creation_failed", err}
	}
	return user, nil
}

type oidcClaims struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

// createOrUpdateOIDCUser records the user an ID token names. A user is
// matched by subject, and else by email, which links an account that first
// signed in through LDAP. The email is trusted for that only when the
// provider verified it: anyone may claim an unverified address. The first
// user ever created administers the server.
func createOrUpdateOIDCUser(db *sql.DB, claims oidcClaims) (*User, error) {
	if claims.Sub == "" || claims.Email == "" || claims.Name == "" {
		return nil, fmt.Errorf("OIDC token lacks sub, email or name (sub=%q, email=%q)", claims.Sub, claims.Email)
	}

	existing, err := findUser(db, "sub", claims.Sub)
	if err == nil && existing == nil {
		existing, err = findUser(db, "email", claims.Email)
		if err == nil && existing != nil && !claims.EmailVerified {
			return nil, &LoginError{"email_not_verified", fmt.Errorf("%s belongs to another account and the provider did not verify it", claims.Email)}
		}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to look up user %s: %w", claims.Email, err)
	}
	if existing != nil {
		user, err := scanUser(db.QueryRow(`
			UPDATE users
			SET sub = $1, email = $2, name = $3, picture = $4, updated_at = NOW(), last_login_at = NOW()
			WHERE id = $5
			RETURNING `+userColumns, claims.Sub, claims.Email, claims.Name, claims.Picture, existing.ID))
		if err != nil {
			return nil, fmt.Errorf("failed to update user %s: %w", claims.Email, err)
		}
		return user, nil
	}

	user, err := scanUser(db.QueryRow(`
		INSERT INTO users (sub, email, name, picture, is_active, is_admin, created_at, updated_at, last_login_at)
		VALUES ($1, $2, $3, $4, true, NOT EXISTS (SELECT 1 FROM users), NOW(), NOW(), NOW())
		RETURNING `+userColumns, claims.Sub, claims.Email, claims.Name, claims.Picture))
	if err != nil {
		return nil, fmt.Errorf("failed to create user %s: %w", claims.Email, err)
	}
	if user.IsAdmin {
		slog.Info(fmt.Sprintf("First user created as administrator: %s (%s)", user.Name, user.Email))
	}
	return user, nil
}

// GenerateState returns a random value for the OIDC state parameter.
func GenerateState() (string, error) {
	return randomToken(16)
}
