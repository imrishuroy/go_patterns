// Real-world example: preventing a cache stampede using singleflight + Redis.
//
// PROBLEM (cache stampede / thundering herd):
//   A cache entry for "user:42" expires. At that exact moment, 50 concurrent
//   HTTP requests arrive for the same user. All 50 miss the cache and hit the
//   database simultaneously. The database gets slammed with 50 identical queries.
//
// SOLUTION:
//   Wrap the "cache miss -> DB query -> cache write" path in singleflight.
//   Only 1 of the 50 goroutines queries the database. The other 49 wait and
//   share the result. The database sees exactly 1 query.
//
// TO RUN:
//   Start Redis locally first:
//     docker run -p 6379:6379 redis:alpine
//     -- or --
//     brew services start redis
//
//   Then run this example:
//     go run ./concurrency/synchronization/singleflight/redis_cache/
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

// UserService fetches user data with a Redis cache in front of the database.
// It uses singleflight to collapse concurrent cache misses for the same key
// into a single database query.
type UserService struct {
	rdb   *redis.Client
	group singleflight.Group
}

func NewUserService(rdb *redis.Client) *UserService {
	return &UserService{rdb: rdb}
}

// GetUser returns user data for the given ID.
//
// Fast path  (cache hit):  read from Redis, return immediately.
// Slow path  (cache miss): one goroutine queries the DB and writes to Redis.
//                           All other concurrent callers for the same ID wait
//                           and share that single result.
func (s *UserService) GetUser(ctx context.Context, userID string) (string, error) {
	cacheKey := "user:" + userID

	// Fast path: Redis hit.
	val, err := s.rdb.Get(ctx, cacheKey).Result()
	if err == nil {
		return val, nil // served from cache
	}
	if !errors.Is(err, redis.Nil) {
		return "", fmt.Errorf("redis get: %w", err) // unexpected error
	}

	// Slow path: Redis miss.
	// group.Do ensures only ONE goroutine runs the function for this key,
	// no matter how many goroutines reach this point concurrently.
	result, err, shared := s.group.Do(cacheKey, func() (any, error) {
		// Query the database (the expensive operation).
		data, err := queryDB(userID)
		if err != nil {
			return nil, err
		}

		// Write to Redis so the next request (after this call completes)
		// hits the fast path instead of reaching the database again.
		if err := s.rdb.Set(ctx, cacheKey, data, 5*time.Minute).Err(); err != nil {
			// Cache write failure is non-fatal: return the data anyway.
			fmt.Printf("  [warn] redis set failed for %s: %v\n", cacheKey, err)
		}

		return data, nil
	})
	if err != nil {
		return "", err
	}

	if shared {
		// This goroutine waited for another goroutine's DB call.
		// It never touched the database.
		fmt.Printf("  [singleflight] %s: result shared (no DB call made)\n", cacheKey)
	}

	return result.(string), nil
}

// --- Simulated database ---

var (
	dbCallCount int
	dbMu        sync.Mutex
)

// queryDB simulates a slow database query.
// In production: replace with sql.DB query, gRPC call, HTTP request, etc.
func queryDB(userID string) (string, error) {
	dbMu.Lock()
	dbCallCount++
	n := dbCallCount
	dbMu.Unlock()

	fmt.Printf("  [DB] query #%d: SELECT * FROM users WHERE id = '%s'\n", n, userID)
	time.Sleep(150 * time.Millisecond) // simulate DB round-trip latency
	return fmt.Sprintf("user-data-for-%s", userID), nil
}

// --- Demo ---

func main() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer rdb.Close()

	// Verify the Redis connection before starting.
	if err := rdb.Ping(ctx).Err(); err != nil {
		fmt.Printf("cannot connect to Redis at localhost:6379: %v\n\n", err)
		fmt.Println("Start Redis first:")
		fmt.Println("  docker run -p 6379:6379 redis:alpine")
		fmt.Println("  -- or --")
		fmt.Println("  brew services start redis")
		return
	}
	fmt.Println("connected to Redis at localhost:6379")

	svc := NewUserService(rdb)

	// --- Scenario 1: cold cache (no entry in Redis) ---
	// Simulate the moment a cache entry expires:
	// all goroutines miss and would normally stampede the database.

	rdb.Del(ctx, "user:42") // ensure the cache is empty
	dbCallCount = 0

	fmt.Println("\n--- Scenario 1: 10 concurrent requests, cold cache ---")
	fmt.Println("(all 10 goroutines miss Redis at the same time)")
	fmt.Println()

	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			val, err := svc.GetUser(ctx, "42")
			if err != nil {
				fmt.Printf("  goroutine %2d: error: %v\n", id, err)
				return
			}
			fmt.Printf("  goroutine %2d: got %q\n", id, val)
		}(i)
	}

	wg.Wait()
	fmt.Printf("\nresult: %d DB call(s) for 10 concurrent requests (took %dms)\n",
		dbCallCount, time.Since(start).Milliseconds())
	fmt.Println("(without singleflight this would be 10 DB calls)")

	// --- Scenario 2: warm cache ---
	// After the first scenario, the cache is populated.
	// All subsequent requests are served from Redis with zero DB calls.

	dbCallCount = 0
	fmt.Println("\n--- Scenario 2: 10 concurrent requests, warm cache ---")
	fmt.Println()

	start = time.Now()
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			val, err := svc.GetUser(ctx, "42")
			if err != nil {
				fmt.Printf("  goroutine %2d: error: %v\n", id, err)
				return
			}
			fmt.Printf("  goroutine %2d: cache hit: %q\n", id, val)
		}(i)
	}

	wg.Wait()
	fmt.Printf("\nresult: %d DB call(s) for 10 concurrent requests (took %dms)\n",
		dbCallCount, time.Since(start).Milliseconds())
	fmt.Println("all 10 served from Redis cache")
}
