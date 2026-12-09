// Real-world example: retrying a database connection until it succeeds or the
// context deadline is exceeded.
//
// When a service starts alongside its database (common in containerized environments),
// the database may not be ready to accept connections for several seconds. Rather than
// failing immediately, the service retries with a short delay. The context deadline
// ensures the retry loop does not spin indefinitely if the database never becomes
// available (for example, due to a misconfigured connection string).
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"time"
)

// DBConn represents an open database connection.
type DBConn struct {
	dsn string
}

func (d *DBConn) Ping() error {
	return nil
}

// pgStartupDelay simulates the time Postgres takes to become ready.
// In production this is replaced by a real driver: pgx, database/sql, etc.
var pgStartupDelay = 3 * time.Second
var pgStartedAt = time.Now()

// connectToDB simulates opening a connection to Postgres.
// It returns an error until pgStartupDelay has elapsed.
func connectToDB(ctx context.Context, dsn string) (*DBConn, error) {
	// Simulate a Postgres that is still starting up.
	if time.Since(pgStartedAt) < pgStartupDelay {
		// Add jitter to mimic non-deterministic startup timing.
		return nil, fmt.Errorf("connect: connection refused (postgres not ready, +%dms jitter)",
			rand.IntN(100))
	}
	return &DBConn{dsn: dsn}, nil
}

// RetryConnect retries connectToDB up to `maxRetries` times with a fixed delay.
// Using a fixed delay here because the startup window is predictable (seconds,
// not hours); exponential backoff would only slow down the happy path.
func RetryConnect(ctx context.Context, dsn string, maxRetries int, delay time.Duration) (*DBConn, error) {
	for attempt := 1; ; attempt++ {
		conn, err := connectToDB(ctx, dsn)
		if err == nil {
			return conn, nil
		}

		if attempt > maxRetries {
			return nil, fmt.Errorf("gave up after %d attempts: %w", maxRetries, err)
		}

		log.Printf("connect attempt %d/%d failed: %v; retrying in %v",
			attempt, maxRetries, err, delay)

		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return nil, fmt.Errorf("context cancelled while waiting to retry: %w", ctx.Err())
		}
	}
}

func main() {
	const dsn = "postgres://app:secret@localhost:5432/orders?sslmode=disable"

	// Allow up to 10 seconds for the database to become available.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Printf("connecting to database (simulated startup delay: %v)...\n", pgStartupDelay)

	conn, err := RetryConnect(ctx, dsn, 10, 500*time.Millisecond)

	if errors.Is(err, context.DeadlineExceeded) {
		log.Fatal("timed out: database did not become available within the deadline")
	}
	if err != nil {
		log.Fatalf("connection failed: %v", err)
	}

	if pingErr := conn.Ping(); pingErr != nil {
		log.Fatalf("ping failed: %v", pingErr)
	}

	fmt.Printf("connected to %s\n", dsn)
	fmt.Println("ping: ok")
}
