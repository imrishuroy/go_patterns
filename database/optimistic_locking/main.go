package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ErrConflict is returned when a concurrent writer modified the row between
// our read and our write. The caller should retry with a fresh read.
var ErrConflict = errors.New("version conflict: row was modified by a concurrent writer")

// Account is a bank account stored with an integer version column.
// Every successful write increments Version by one.
type Account struct {
	ID      string
	Owner   string
	Balance int64 // in cents
	Version int
}

// AccountStore simulates a database table.
// Update mirrors: UPDATE accounts SET balance=?, version=version+1
//                 WHERE id=? AND version=?
// returning ErrConflict when 0 rows are affected.
type AccountStore struct {
	mu   sync.Mutex
	rows map[string]Account
}

func newAccountStore() *AccountStore {
	return &AccountStore{rows: make(map[string]Account)}
}

func (s *AccountStore) Insert(_ context.Context, a Account) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a.Version = 1
	s.rows[a.ID] = a
}

// Get returns the current row including its version number.
// The caller must pass the same Version back when calling Update.
func (s *AccountStore) Get(_ context.Context, id string) (Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.rows[id]
	if !ok {
		return Account{}, fmt.Errorf("account %q not found", id)
	}
	return a, nil
}

// Update applies a only when the stored version still matches a.Version.
// A mismatch means another writer committed between our Get and this Update.
func (s *AccountStore) Update(_ context.Context, a Account) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.rows[a.ID]
	if !ok {
		return fmt.Errorf("account %q not found", a.ID)
	}
	if current.Version != a.Version {
		return fmt.Errorf("%w (expected v%d, found v%d)", ErrConflict, a.Version, current.Version)
	}
	a.Version++
	s.rows[a.ID] = a
	return nil
}

// Deposit adds amount cents to accountID with an optimistic retry loop.
// A conflict means another goroutine wrote between our read and write;
// re-reading and retrying is safe because deposit is commutative.
func Deposit(ctx context.Context, store *AccountStore, accountID string, cents int64) error {
	const maxRetries = 10
	for attempt := range maxRetries {
		a, err := store.Get(ctx, accountID)
		if err != nil {
			return err
		}
		a.Balance += cents
		if err := store.Update(ctx, a); err == nil {
			return nil
		} else if !errors.Is(err, ErrConflict) {
			return err
		}
		// Retry: re-read the latest version before trying again.
		fmt.Printf("    conflict on attempt %d for account %s (+%d cents)\n",
			attempt+1, accountID, cents)
		time.Sleep(time.Millisecond) // small backoff before retry
	}
	return fmt.Errorf("deposit failed after %d retries: too many conflicts", maxRetries)
}

func main() {
	ctx := context.Background()
	store := newAccountStore()

	store.Insert(ctx, Account{ID: "ACC-001", Owner: "Priya Sharma", Balance: 100_000}) // $1000.00

	fmt.Printf("ACC-001 initial balance: $%.2f (version 1)\n\n", float64(100_000)/100)

	// Three goroutines deposit concurrently.
	// Without optimistic locking, the last writer would silently overwrite
	// the other two deposits, leaving the balance wrong.
	deposits := []int64{5000, 10000, 2500} // $50, $100, $25
	var wg sync.WaitGroup
	for _, cents := range deposits {
		wg.Add(1)
		go func(c int64) {
			defer wg.Done()
			if err := Deposit(ctx, store, "ACC-001", c); err != nil {
				fmt.Printf("deposit +$%.2f failed: %v\n", float64(c)/100, err)
			}
		}(cents)
	}
	wg.Wait()

	final, _ := store.Get(ctx, "ACC-001")
	expected := 100_000 + 5000 + 10000 + 2500

	fmt.Printf("\nACC-001 final balance: $%.2f (expected $%.2f)\n",
		float64(final.Balance)/100, float64(expected)/100)
	fmt.Printf("ACC-001 version: %d (started at 1, three successful writes = version 4)\n",
		final.Version)
	fmt.Printf("correct: %v\n", final.Balance == int64(expected))
}
