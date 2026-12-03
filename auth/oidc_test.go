package auth

import (
	"errors"
	"testing"

	"github.com/txlog/server/internal/testdb"
)

// TestCreateOrUpdateOIDCUser_LinksByEmailOnlyWhenVerified covers an account
// that first signed in through LDAP: an OIDC sign-in with the same email takes
// it over only when the provider verified that email.
func TestCreateOrUpdateOIDCUser_LinksByEmailOnlyWhenVerified(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	cleanup := func() { _, _ = db.Exec(`DELETE FROM users WHERE email LIKE '%@oidc-test.invalid'`) }
	cleanup()
	defer cleanup()

	const email = "alice@oidc-test.invalid"
	var ldapID int
	if err := db.QueryRow(`INSERT INTO users (sub, email, name) VALUES ('ldap:alice-oidc-test', $1, 'Alice')
		RETURNING id`, email).Scan(&ldapID); err != nil {
		t.Fatal(err)
	}

	_, err := createOrUpdateOIDCUser(db, oidcClaims{Sub: "attacker-oidc-test", Email: email, Name: "Mallory"})
	var loginErr *LoginError
	if !errors.As(err, &loginErr) || loginErr.Code != "email_not_verified" {
		t.Fatalf("unverified email: got %v, want email_not_verified", err)
	}

	user, err := createOrUpdateOIDCUser(db, oidcClaims{Sub: "alice-oidc-test", Email: email, EmailVerified: true, Name: "Alice"})
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != ldapID || user.Sub != "alice-oidc-test" {
		t.Errorf("verified email: got user %d with sub %q, want user %d linked to the OIDC subject", user.ID, user.Sub, ldapID)
	}

	// Once linked, the subject finds the account even without a verified email.
	user, err = createOrUpdateOIDCUser(db, oidcClaims{Sub: "alice-oidc-test", Email: email, Name: "Alice"})
	if err != nil || user.ID != ldapID {
		t.Errorf("by subject: got %v, %v; want user %d", user, err, ldapID)
	}
}
