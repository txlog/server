package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

// apiKeyPrefix starts every key, so a key is recognisable in a config file.
const apiKeyPrefix = "txlog_"

// APIKey authenticates an agent or script on /v1. Only its hash is stored.
type APIKey struct {
	ID          int
	Name        string
	KeyPrefix   string // the first characters of the key, for display
	CreatedAt   time.Time
	LastUsedAt  *time.Time
	IsActive    bool
	CreatorName string
}

func hashAPIKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// CreateAPIKey stores a new active key and returns it. This is the only time
// the full key is available.
func CreateAPIKey(db *sql.DB, name string, createdBy *int) (id int, key string, err error) {
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return 0, "", fmt.Errorf("failed to generate random bytes: %w", err)
	}
	key = apiKeyPrefix + base64.RawURLEncoding.EncodeToString(random)

	// key_prefix is varchar(16): 13 characters and an ellipsis.
	err = db.QueryRow(`
		INSERT INTO api_keys (name, key_hash, key_prefix, created_by, created_at, is_active)
		VALUES ($1, $2, $3, $4, NOW(), true)
		RETURNING id`, name, hashAPIKey(key), key[:13]+"...", createdBy).Scan(&id)
	return id, key, err
}

// ListAPIKeys returns every key, newest first.
func ListAPIKeys(db *sql.DB) ([]APIKey, error) {
	rows, err := db.Query(`
		SELECT ak.id, ak.name, ak.key_prefix, ak.created_at, ak.last_used_at, ak.is_active,
		       COALESCE(u.name, 'System')
		FROM api_keys ak
		LEFT JOIN users u ON ak.created_by = u.id
		ORDER BY ak.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []APIKey
	for rows.Next() {
		var k APIKey
		if err := rows.Scan(&k.ID, &k.Name, &k.KeyPrefix, &k.CreatedAt, &k.LastUsedAt, &k.IsActive, &k.CreatorName); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

// RevokeAPIKey stops a key from authenticating, keeping its record.
func RevokeAPIKey(db *sql.DB, id int) error {
	_, err := db.Exec(`UPDATE api_keys SET is_active = false WHERE id = $1`, id)
	return err
}

// DeleteAPIKey removes a key.
func DeleteAPIKey(db *sql.DB, id int) error {
	_, err := db.Exec(`DELETE FROM api_keys WHERE id = $1`, id)
	return err
}

// ErrInvalidAPIKey reports a key that is malformed, unknown or revoked.
var ErrInvalidAPIKey = errors.New("invalid API key")

// CheckAPIKey accepts an active key, and records that it was used.
func CheckAPIKey(db *sql.DB, key string) error {
	if !strings.HasPrefix(key, apiKeyPrefix) {
		return ErrInvalidAPIKey
	}

	var id int
	var isActive bool
	err := db.QueryRow(`SELECT id, is_active FROM api_keys WHERE key_hash = $1`, hashAPIKey(key)).Scan(&id, &isActive)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !isActive {
		return ErrInvalidAPIKey
	}
	if err != nil {
		return err
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, err := db.ExecContext(ctx, `UPDATE api_keys SET last_used_at = NOW() WHERE id = $1`, id); err != nil {
			slog.Error("Failed to update last_used_at for API key: " + err.Error())
		}
	}()
	return nil
}
