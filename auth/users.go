package auth

import (
	"database/sql"
	"errors"
	"time"
)

// User is a person who signed in through OIDC or LDAP.
type User struct {
	ID          int
	Sub         string // OIDC subject, or "ldap:<username>"
	Email       string
	Name        string
	Picture     string
	IsActive    bool
	IsAdmin     bool
	CreatedAt   time.Time
	LastLoginAt time.Time
}

const userColumns = `id, sub, email, name, COALESCE(picture, ''), is_active, is_admin, created_at, last_login_at`

func scanUser(row interface{ Scan(...any) error }) (*User, error) {
	u := &User{}
	err := row.Scan(&u.ID, &u.Sub, &u.Email, &u.Name, &u.Picture,
		&u.IsActive, &u.IsAdmin, &u.CreatedAt, &u.LastLoginAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// findUser returns the user whose column equals value, or nil when there is
// none.
func findUser(db *sql.DB, column, value string) (*User, error) {
	var columnName string
	switch column {
	case "id":
		columnName = "id"
	case "sub":
		columnName = "sub"
	case "email":
		columnName = "email"
	default:
		return nil, errors.New("invalid input")
	}
	u, err := scanUser(db.QueryRow(`SELECT `+userColumns+` FROM users WHERE `+columnName+` = $1`, value))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

// ListUsers returns every user, newest first.
func ListUsers(db *sql.DB) ([]User, error) {
	rows, err := db.Query(`SELECT ` + userColumns + ` FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	return users, rows.Err()
}

// SetUserAccess sets whether a user may sign in and whether they administer
// the server.
func SetUserAccess(db *sql.DB, userID int, isActive, isAdmin bool) error {
	_, err := db.Exec(`UPDATE users SET is_active = $1, is_admin = $2, updated_at = NOW() WHERE id = $3`,
		isActive, isAdmin, userID)
	return err
}

// DeactivateUser stops a user from signing in.
func DeactivateUser(db *sql.DB, userID int) error {
	_, err := db.Exec(`UPDATE users SET is_active = false, updated_at = NOW() WHERE id = $1`, userID)
	return err
}
