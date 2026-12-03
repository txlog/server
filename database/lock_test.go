package database_test

import (
	"sync"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/txlog/server/database"
	"github.com/txlog/server/internal/testdb"
)

// TestWithLock covers the advisory lock that keeps two instances from running
// the same job at once: it runs the work when the lock is free, skips it when
// another holder has it, and gives the lock back when the work returns.
func TestWithLock(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()

	const lockName = "test-with-lock"

	t.Run("Runs the function when the lock is free", func(t *testing.T) {
		ran := false
		database.WithLock(db, lockName, func() { ran = true })
		if !ran {
			t.Error("Expected withLock to run the function")
		}
	})

	t.Run("Releases the lock when the function returns", func(t *testing.T) {
		database.WithLock(db, lockName, func() {})

		ran := false
		database.WithLock(db, lockName, func() { ran = true })
		if !ran {
			t.Error("Expected the lock to be free for a second call")
		}
	})

	t.Run("Skips the function while another holder has the lock", func(t *testing.T) {
		inner := false
		database.WithLock(db, lockName, func() {
			// A nested call stands in for a second instance: the lock lives on
			// its own connection, so this competes for it exactly as another
			// process would.
			database.WithLock(db, lockName, func() { inner = true })

			if !database.IsLocked(db, lockName) {
				t.Error("Expected IsLocked to report the job as running")
			}
		})

		if inner {
			t.Error("Expected the nested call to be skipped while the lock was held")
		}
	})

	t.Run("Reports the job as not running once the lock is released", func(t *testing.T) {
		database.WithLock(db, lockName, func() {})

		if database.IsLocked(db, lockName) {
			t.Error("Expected IsLocked to report the job as not running")
		}
	})
}

// TestConcurrentWithLock verifies that exactly one of several simultaneous
// callers gets to run.
func TestConcurrentWithLock(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()

	const lockName = "test-concurrent-lock"

	var mu sync.Mutex
	ran := 0
	release := make(chan struct{})
	var wg sync.WaitGroup

	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			database.WithLock(db, lockName, func() {
				mu.Lock()
				ran++
				mu.Unlock()
				// Hold the lock until every goroutine has had its attempt, so
				// the losers cannot simply be running one after the other.
				<-release
			})
		}()
	}

	// Give the losers time to fail their attempt, then let the winner finish.
	time.Sleep(500 * time.Millisecond)
	close(release)
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()
	if ran != 1 {
		t.Errorf("Expected exactly 1 goroutine to run the job, got %d", ran)
	}
}
