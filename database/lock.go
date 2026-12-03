package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"log/slog"
	"math"
)

// lockKey turns a lock name into the 64-bit key a PostgreSQL advisory lock
// takes. The top bit is cleared so the key is never negative, which keeps the
// arithmetic in IsLocked inside bigint range.
func lockKey(name string) int64 {
	sum := sha256.Sum256([]byte(name))
	return int64(binary.BigEndian.Uint64(sum[:8]) & math.MaxInt64)
}

// WithLock runs fn while holding the PostgreSQL advisory lock with the given
// name, and does nothing at all when another instance already holds it. This
// is what keeps two replicas from running the same job against the same
// database.
//
// An advisory lock belongs to the session that took it, so the lock is taken
// on a pinned connection: unlocking over a different pooled connection would
// silently fail. If this process dies mid-job, PostgreSQL drops the lock with
// the backend, so there is never a stale lock to reap.
func WithLock(db *sql.DB, name string, fn func()) {
	ctx := context.Background()

	conn, err := db.Conn(ctx)
	if err != nil {
		slog.Error("Failed to open a connection for the " + name + " lock: " + err.Error())
		return
	}
	defer conn.Close()

	key := lockKey(name)
	var locked bool
	if err := conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock($1)", key).Scan(&locked); err != nil {
		slog.Error("Failed to acquire the " + name + " lock: " + err.Error())
		return
	}
	if !locked {
		slog.Debug("Another instance is running the " + name + " job.")
		return
	}

	defer func() {
		if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_unlock($1)", key); err != nil {
			slog.Error("Failed to release the " + name + " lock: " + err.Error())
		}
	}()

	fn()
}

// IsLocked reports whether any instance currently holds the named advisory
// lock. It reads pg_locks instead of trying to take the lock, so asking has
// no effect on the answer. pg_locks splits the 64-bit key across classid and
// objid, hence the recombination.
func IsLocked(db *sql.DB, name string) bool {
	var running bool
	err := db.QueryRow(`
		SELECT EXISTS (
		  SELECT 1 FROM pg_locks
		  WHERE locktype = 'advisory'
		    AND (classid::bigint << 32) | (objid::bigint) = $1
		)`, lockKey(name)).Scan(&running)
	if err != nil {
		slog.Error("Failed to check whether the " + name + " lock is held: " + err.Error())
		return false
	}
	return running
}
