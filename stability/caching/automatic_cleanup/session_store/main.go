// Real-world example: an HTTP session store with automatic expiry.
//
// When a user logs in, the server mints an opaque session token and stores it
// with a 30-minute TTL. Each request presents the token; the store validates
// it and returns the associated user data. Expired tokens are cleaned up by a
// background goroutine so they do not accumulate in memory between requests.
//
// In production the session store would live behind a Redis or Memcached layer
// for multi-instance deployments. The pattern here (TTL + background sweep)
// maps directly to those systems' EXPIRE and keyspace-notification mechanisms.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// Session holds the data associated with an authenticated user.
type Session struct {
	UserID    string
	Email     string
	Role      string
	CreatedAt time.Time
}

// sessionEntry wraps a Session with its expiry timestamp.
type sessionEntry struct {
	session    Session
	expiration int64 // Unix nanoseconds
}

func (e sessionEntry) Expired() bool {
	return time.Now().UnixNano() > e.expiration
}

// SessionStore manages active sessions with TTL-based expiry.
type SessionStore struct {
	mu       sync.RWMutex
	entries  map[string]sessionEntry
	ttl      time.Duration
	stop     chan struct{}
	stopOnce sync.Once
}

func NewSessionStore(ttl, cleanupInterval time.Duration) *SessionStore {
	ss := &SessionStore{
		entries: make(map[string]sessionEntry),
		ttl:     ttl,
		stop:    make(chan struct{}),
	}
	go ss.startCleanup(cleanupInterval)
	return ss
}

// Create mints a new session token for the given user and stores it.
func (ss *SessionStore) Create(s Session) string {
	token := generateToken()
	ss.mu.Lock()
	ss.entries[token] = sessionEntry{
		session:    s,
		expiration: time.Now().Add(ss.ttl).UnixNano(),
	}
	ss.mu.Unlock()
	return token
}

// Validate returns the session for a token if it exists and has not expired.
// Returning (Session, false) rather than an error keeps the hot path allocation-free.
func (ss *SessionStore) Validate(token string) (Session, bool) {
	ss.mu.RLock()
	defer ss.mu.RUnlock()
	entry, ok := ss.entries[token]
	if !ok || entry.Expired() {
		return Session{}, false
	}
	return entry.session, true
}

// Revoke deletes a session immediately (used on logout).
func (ss *SessionStore) Revoke(token string) {
	ss.mu.Lock()
	delete(ss.entries, token)
	ss.mu.Unlock()
}

func (ss *SessionStore) startCleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for {
		select {
		case <-ticker.C:
			ss.sweep()
		case <-ss.stop:
			ticker.Stop()
			return
		}
	}
}

func (ss *SessionStore) sweep() {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	now := time.Now().UnixNano()
	for token, entry := range ss.entries {
		if entry.expiration <= now {
			fmt.Printf("  [cleanup] expired session for %s\n", entry.session.Email)
			delete(ss.entries, token)
		}
	}
}

// Stop shuts down the background cleanup goroutine. Safe to call more than once.
func (ss *SessionStore) Stop() {
	ss.stopOnce.Do(func() { close(ss.stop) })
}

func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b) //nolint:errcheck
	return hex.EncodeToString(b)
}

func main() {
	// Short TTL and cleanup interval for demonstration purposes.
	// In production: ttl=30*time.Minute, cleanupInterval=5*time.Minute.
	store := NewSessionStore(1*time.Second, 500*time.Millisecond)
	defer store.Stop()

	// Simulate user logins.
	aliceToken := store.Create(Session{UserID: "usr-001", Email: "alice@example.com", Role: "admin", CreatedAt: time.Now()})
	bobToken := store.Create(Session{UserID: "usr-002", Email: "bob@example.com", Role: "viewer", CreatedAt: time.Now()})
	carolToken := store.Create(Session{UserID: "usr-003", Email: "carol@example.com", Role: "editor", CreatedAt: time.Now()})

	fmt.Println("=== After login ===")
	for _, tc := range []struct {
		label string
		token string
	}{
		{"alice", aliceToken},
		{"bob", bobToken},
		{"carol", carolToken},
	} {
		if s, ok := store.Validate(tc.token); ok {
			fmt.Printf("  %-6s token valid  user=%s role=%s\n", tc.label, s.UserID, s.Role)
		}
	}

	// Carol logs out explicitly.
	store.Revoke(carolToken)
	fmt.Println("\n=== Carol revoked (logout) ===")
	if _, ok := store.Validate(carolToken); !ok {
		fmt.Println("  carol: session revoked, no longer valid")
	}

	// Wait for TTL to expire and the cleanup goroutine to sweep.
	fmt.Println("\n=== Waiting for TTL to expire ===")
	time.Sleep(1600 * time.Millisecond)

	fmt.Println("\n=== After expiry ===")
	for _, tc := range []struct {
		label string
		token string
	}{
		{"alice", aliceToken},
		{"bob", bobToken},
	} {
		if _, ok := store.Validate(tc.token); !ok {
			fmt.Printf("  %-6s token expired\n", tc.label)
		}
	}
}
