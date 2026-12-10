// Real-world example: an API service that configures its connection pool
// differently for development, staging, and production environments.
//
// In production, replace Pool with *sql.DB from database/sql and apply the
// same four settings shown at the bottom of main().
package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Conn simulates a database connection.
type Conn struct {
	id        int
	createdAt time.Time
}

func (c *Conn) Query(_ string) string {
	time.Sleep(5 * time.Millisecond) // simulate query latency
	return "ok"
}

// Pool is the connection pool (mirrors sql.DB internals).
type Pool struct {
	idle    chan *Conn
	maxOpen int
	maxLife time.Duration
	mu      sync.Mutex
	open    int
	nextID  int

	acquired atomic.Int64
	created  atomic.Int64
	reused   atomic.Int64
	waited   atomic.Int64
}

func NewPool(maxOpen, maxIdle int, maxLife time.Duration) *Pool {
	return &Pool{
		idle:    make(chan *Conn, maxIdle),
		maxOpen: maxOpen,
		maxLife: maxLife,
	}
}

func (p *Pool) Acquire(ctx context.Context) (*Conn, error) {
	p.acquired.Add(1)
	select {
	case c := <-p.idle:
		p.reused.Add(1)
		return c, nil
	default:
	}
	p.mu.Lock()
	if p.open < p.maxOpen {
		p.open++
		p.nextID++
		id := p.nextID
		p.mu.Unlock()
		p.created.Add(1)
		return &Conn{id: id, createdAt: time.Now()}, nil
	}
	p.mu.Unlock()
	p.waited.Add(1)
	select {
	case c := <-p.idle:
		p.reused.Add(1)
		return c, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *Pool) Release(c *Conn) {
	if time.Since(c.createdAt) >= p.maxLife {
		p.mu.Lock()
		p.open--
		p.mu.Unlock()
		return
	}
	select {
	case p.idle <- c:
	default:
		p.mu.Lock()
		p.open--
		p.mu.Unlock()
	}
}

func (p *Pool) Stats() string {
	p.mu.Lock()
	open, idle := p.open, len(p.idle)
	p.mu.Unlock()
	return fmt.Sprintf(
		"open=%-3d idle=%-3d acquired=%-4d created=%-3d reused=%-3d waited=%d",
		open, idle,
		p.acquired.Load(), p.created.Load(), p.reused.Load(), p.waited.Load(),
	)
}

// Config holds pool settings for a given environment.
type Config struct {
	Name        string
	MaxOpen     int
	MaxIdle     int
	MaxLifetime time.Duration
	// sql.DB equivalent:
	// db.SetMaxOpenConns(MaxOpen)
	// db.SetMaxIdleConns(MaxIdle)
	// db.SetConnMaxLifetime(MaxLifetime)
}

var configs = map[string]Config{
	"development": {
		Name:        "development",
		MaxOpen:     5,
		MaxIdle:     2,
		MaxLifetime: 10 * time.Minute,
	},
	"staging": {
		Name:        "staging",
		MaxOpen:     15,
		MaxIdle:     5,
		MaxLifetime: 5 * time.Minute,
	},
	"production": {
		Name:        "production",
		MaxOpen:     25,
		MaxIdle:     10,
		MaxLifetime: 5 * time.Minute,
	},
}

// simulateLoad runs concurrentWorkers workers, each executing queriesPerWorker queries.
func simulateLoad(ctx context.Context, pool *Pool, concurrentWorkers, queriesPerWorker int) {
	var wg sync.WaitGroup
	for i := range concurrentWorkers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for range queriesPerWorker {
				c, err := pool.Acquire(ctx)
				if err != nil {
					return
				}
				c.Query("SELECT * FROM user_sessions WHERE id = ?")
				pool.Release(c)
			}
		}(i)
	}
	wg.Wait()
}

func main() {
	ctx := context.Background()

	for _, env := range []string{"development", "staging", "production"} {
		cfg := configs[env]
		pool := NewPool(cfg.MaxOpen, cfg.MaxIdle, cfg.MaxLifetime)

		fmt.Printf("=== %s ===\n", env)
		fmt.Printf("  config: maxOpen=%-3d maxIdle=%-3d maxLife=%s\n",
			cfg.MaxOpen, cfg.MaxIdle, cfg.MaxLifetime)

		// Low load: 3 workers, 5 queries each.
		simulateLoad(ctx, pool, 3, 5)
		fmt.Printf("  low load  (3w x 5q): %s\n", pool.Stats())

		// High load: 30 workers (may exceed maxOpen for smaller environments).
		simulateLoad(ctx, pool, 30, 3)
		fmt.Printf("  high load (30w x 3q): %s\n", pool.Stats())
		fmt.Println()
	}

	fmt.Println("key observations:")
	fmt.Println("  development: low maxOpen means high load causes connection waiting")
	fmt.Println("  production: enough capacity that 30 concurrent workers rarely wait")
	fmt.Println("  reused count grows over time -- this is the pool paying off")
	fmt.Println()
	fmt.Println("production sql.DB setup:")
	fmt.Println("  db.SetMaxOpenConns(25)")
	fmt.Println("  db.SetMaxIdleConns(10)")
	fmt.Println("  db.SetConnMaxLifetime(5 * time.Minute)")
	fmt.Println("  db.SetConnMaxIdleTime(2 * time.Minute)")
}
