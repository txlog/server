package auth

import (
	"cmp"
	"crypto/tls"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/go-ldap/ldap/v3"
)

type LDAPService struct {
	db *sql.DB
}

// NewLDAPService returns nil when LDAP_HOST is unset. It reads:
//   - LDAP_HOST: LDAP server host (e.g., ldap.example.com)
//   - LDAP_PORT: LDAP server port (default: 389 for LDAP, 636 for LDAPS)
//   - LDAP_USE_TLS: Use TLS connection (default: false)
//   - LDAP_BIND_DN: Bind DN for LDAP authentication (e.g., cn=admin,dc=example,dc=com)
//   - LDAP_BIND_PASSWORD: Password for bind DN
//   - LDAP_BASE_DN: Base DN for user searches (e.g., ou=users,dc=example,dc=com)
//   - LDAP_USER_FILTER: LDAP filter for user search (default: (uid=%s))
//   - LDAP_ADMIN_GROUP: DN of admin group (e.g., cn=admins,ou=groups,dc=example,dc=com)
//   - LDAP_VIEWER_GROUP: DN of viewer group (e.g., cn=viewers,ou=groups,dc=example,dc=com)
//   - LDAP_GROUP_FILTER: LDAP filter for group membership (default: (member=%s))
func NewLDAPService(db *sql.DB) (*LDAPService, error) {
	host := os.Getenv("LDAP_HOST")

	if host == "" {
		return nil, nil
	}

	baseDN := os.Getenv("LDAP_BASE_DN")
	if baseDN == "" {
		return nil, fmt.Errorf("LDAP_BASE_DN is required when LDAP_HOST is set")
	}

	adminGroup := os.Getenv("LDAP_ADMIN_GROUP")
	viewerGroup := os.Getenv("LDAP_VIEWER_GROUP")

	if adminGroup == "" && viewerGroup == "" {
		return nil, fmt.Errorf("at least one of LDAP_ADMIN_GROUP or LDAP_VIEWER_GROUP must be configured")
	}

	return &LDAPService{
		db: db,
	}, nil
}

// Authenticate checks the password against the directory and requires
// membership of the admin or viewer group, then records the user.
func (s *LDAPService) Authenticate(username, password string) (*User, error) {
	slog.Info("LDAP authentication attempt for user: " + username)

	conn, err := s.connect()
	if err != nil {
		return nil, &LoginError{"ldap_connection_error", err}
	}
	defer conn.Close()

	bindDN := os.Getenv("LDAP_BIND_DN")
	bindPassword := os.Getenv("LDAP_BIND_PASSWORD")
	bindService := func() error {
		if bindDN == "" || bindPassword == "" {
			return nil
		}
		return conn.Bind(bindDN, bindPassword)
	}

	if err := bindService(); err != nil {
		return nil, &LoginError{"ldap_bind_error", err}
	}

	userDN, userAttrs, err := s.searchUser(conn, username)
	if err != nil {
		// Directory servers word these in their own messages.
		if strings.Contains(err.Error(), "Naming Violation") || strings.Contains(err.Error(), "Not a subtree of the base tree") {
			return nil, &LoginError{"ldap_config_error", err}
		}
		return nil, &LoginError{"invalid_credentials", err}
	}

	if err := conn.Bind(userDN, password); err != nil {
		slog.Warn(fmt.Sprintf("User bind failed for %s: %v", userDN, err))
		return nil, &LoginError{"invalid_credentials", err}
	}

	// Group membership is read with the service account's rights.
	if err := bindService(); err != nil {
		return nil, &LoginError{"auth_failed", err}
	}

	isAdmin, isViewer := s.checkGroupMembership(conn, userDN)
	if !isAdmin && !isViewer {
		return nil, &LoginError{"unauthorized_group", fmt.Errorf("%s is not a member of any authorized group", userDN)}
	}

	email := cmp.Or(userAttrs["mail"], username+"@local")
	name := cmp.Or(userAttrs["cn"], userAttrs["displayName"], username)
	user, err := s.createOrUpdateUser(username, email, name, isAdmin)
	if err != nil {
		return nil, &LoginError{"auth_failed", err}
	}
	return user, nil
}

func (s *LDAPService) connect() (*ldap.Conn, error) {
	host := os.Getenv("LDAP_HOST")
	port := os.Getenv("LDAP_PORT")
	useTLS := strings.ToLower(os.Getenv("LDAP_USE_TLS")) == "true"

	if port == "" {
		if useTLS {
			port = "636"
		} else {
			port = "389"
		}
	}

	scheme := "ldap"
	var opts []ldap.DialOpt
	if useTLS {
		scheme = "ldaps"
		opts = append(opts, ldap.DialWithTLSConfig(&tls.Config{ServerName: host}))
	}

	conn, err := ldap.DialURL(fmt.Sprintf("%s://%s:%s", scheme, host, port), opts...)
	if err != nil {
		return nil, err
	}

	return conn, nil
}

func (s *LDAPService) searchUser(conn *ldap.Conn, username string) (string, map[string]string, error) {
	baseDN := os.Getenv("LDAP_BASE_DN")
	userFilter := os.Getenv("LDAP_USER_FILTER")
	if userFilter == "" {
		userFilter = "(uid=%s)"
	}

	filter := fmt.Sprintf(userFilter, ldap.EscapeFilter(username))

	slog.Debug(fmt.Sprintf("LDAP user search: baseDN=%s, filter=%s", baseDN, filter))

	searchRequest := ldap.NewSearchRequest(
		baseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		0,
		0,
		false,
		filter,
		[]string{"dn", "cn", "mail", "displayName", "uid"},
		nil,
	)

	result, err := conn.Search(searchRequest)
	if err != nil {
		slog.Error(fmt.Sprintf("LDAP search failed: %v", err))
		return "", nil, err
	}

	if len(result.Entries) == 0 {
		slog.Warn(fmt.Sprintf("LDAP user not found with filter '%s' in base '%s'", filter, baseDN))
		return "", nil, fmt.Errorf("user not found")
	}

	if len(result.Entries) > 1 {
		slog.Warn(fmt.Sprintf("Multiple LDAP users found with filter '%s': %d entries", filter, len(result.Entries)))
		return "", nil, fmt.Errorf("multiple users found")
	}

	entry := result.Entries[0]
	userDN := entry.DN

	slog.Debug(fmt.Sprintf("LDAP user found: %s", userDN))

	attrs := make(map[string]string)
	for _, attr := range entry.Attributes {
		if len(attr.Values) > 0 {
			attrs[attr.Name] = attr.Values[0]
		}
	}

	return userDN, attrs, nil
}

// checkGroupMembership reports membership of LDAP_ADMIN_GROUP and
// LDAP_VIEWER_GROUP. A group that cannot be searched counts as not a member.
func (s *LDAPService) checkGroupMembership(conn *ldap.Conn, userDN string) (isAdmin, isViewer bool) {
	groupFilter := cmp.Or(os.Getenv("LDAP_GROUP_FILTER"), "(member=%s)")
	member := func(group string) bool {
		if group == "" {
			return false
		}
		ok, err := s.isGroupMember(conn, userDN, group, groupFilter)
		if err != nil {
			slog.Error(fmt.Sprintf("Failed to check membership of %s: %v", group, err))
		}
		return ok
	}
	return member(os.Getenv("LDAP_ADMIN_GROUP")), member(os.Getenv("LDAP_VIEWER_GROUP"))
}

func (s *LDAPService) isGroupMember(conn *ldap.Conn, userDN, groupDN, groupFilter string) (bool, error) {
	// A posixGroup lists members by uid (memberUid), not by DN.
	filterValue := userDN
	if strings.Contains(groupFilter, "memberUid") {
		filterValue = extractUIDFromDN(userDN)
		slog.Debug(fmt.Sprintf("Using memberUid filter, extracted uid: %s from DN: %s", filterValue, userDN))
	}

	filter := fmt.Sprintf(groupFilter, ldap.EscapeFilter(filterValue))

	searchRequest := ldap.NewSearchRequest(
		groupDN,
		ldap.ScopeBaseObject,
		ldap.NeverDerefAliases,
		0,
		0,
		false,
		filter,
		[]string{"dn"},
		nil,
	)

	result, err := conn.Search(searchRequest)
	if err != nil {
		return false, err
	}

	return len(result.Entries) > 0, nil
}

// extractUIDFromDN returns the uid of a DN such as
// "uid=john.doe,ou=users,dc=example,dc=com", or the whole DN when it does not
// start with a uid.
func extractUIDFromDN(dn string) string {
	first, _, _ := strings.Cut(dn, ",")
	attr, value, ok := strings.Cut(strings.TrimSpace(first), "=")
	if !ok || !strings.EqualFold(strings.TrimSpace(attr), "uid") {
		return dn
	}
	return strings.TrimSpace(value)
}

// createOrUpdateUser records the LDAP user. A user who first signed in
// through OIDC keeps their OIDC subject; LDAP group membership decides whether
// they administer the server either way.
func (s *LDAPService) createOrUpdateUser(username, email, name string, isAdmin bool) (*User, error) {
	ldapSub := "ldap:" + username

	existing, err := findUser(s.db, "email", email)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}
	if existing == nil || strings.HasPrefix(existing.Sub, "ldap:") {
		existing, err = findUser(s.db, "sub", ldapSub)
		if err != nil {
			return nil, fmt.Errorf("failed to check existing user: %w", err)
		}
	}

	if existing != nil {
		user, err := scanUser(s.db.QueryRow(`
			UPDATE users
			SET email = $1, name = $2, is_admin = $3, updated_at = NOW(), last_login_at = NOW()
			WHERE id = $4
			RETURNING `+userColumns, email, name, isAdmin, existing.ID))
		if err != nil {
			return nil, fmt.Errorf("failed to update user: %w", err)
		}
		return user, nil
	}

	user, err := scanUser(s.db.QueryRow(`
		INSERT INTO users (sub, email, name, picture, is_active, is_admin, created_at, updated_at, last_login_at)
		VALUES ($1, $2, $3, '', true, $4, NOW(), NOW(), NOW())
		RETURNING `+userColumns, ldapSub, email, name, isAdmin))
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	slog.Info(fmt.Sprintf("LDAP user created: %s (%s) - Admin: %v", user.Name, user.Email, isAdmin))
	return user, nil
}
