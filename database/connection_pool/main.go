package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Conn is a single database connection.
// In production this wraps a real driver.Conn obtained via sql.Open.
type Conn struct {
	id        int
	createdAt time.Time
}

// Exec simulates a query with realistic latency.
func (c *Conn) Exec(_ string) {
	time.Sleep(10 * time.Millisecond)
}

// Pool manages a bounded set of reusable connections.
// It mirrors the behaviour of sql.DB:
//
//	db.SetMaxOpenConns(n)          --> Pool.maxOpen
//	db.SetMaxIdleConns(n)          --> Pool.maxIdle (capacity of the idle channel)
//	db.SetConnMaxLifetime(d)       --> Pool.maxLife (enforced at release time)
//	db.SetConnMaxIdleTime(d)       --> enforced by sql.DB's background reaper (not shown)
type Pool struct {
	idle    chan *Conn     // idle connections ready to reuse
	maxOpen int           // hard cap on simultaneous open connections
	maxLife time.Duration // discard connections older than this
	mu      sync.Mutex
	open    int // current total (idle + in-use)
	nextID  int

	acquired atomic.Int64 // total Acquire calls
	created  atomic.Int64 // new connections opened
	reused   atomic.Int64 // idle connections reused
}

// NewPool creates a pool with the given limits.
// maxIdle is the number of connections held warm between requests.
// Connections beyond maxIdle are closed when released.
func NewPool(maxOpen, maxIdle int, maxLife time.Duration) *Pool {
	return &Pool{
		idle:    make(chan *Conn, maxIdle),
		maxOpen: maxOpen,
		maxLife: maxLife,
	}
}

// Acquire returns a connection. If idle connections exist the cheapest one is reused.
// If the pool is at capacity, Acquire blocks until a connection is released or ctx is cancelled.
func (p *Pool) Acquire(ctx context.Context) (*Conn, error) {
	p.acquired.Add(1)

	// Fast path: grab a healthy idle connection without touching the mutex.
	select {
	case c := <-p.idle:
		p.reused.Add(1)
		return c, nil
	default:
	}

	// Slow path: open a new connection if under the limit.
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

	// At the limit: block until another goroutine releases a connection.
	select {
	case c := <-p.idle:
		p.reused.Add(1)
		return c, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Release returns c to the idle queue.
// If the queue is full or the connection has expired, c is closed (discarded).
func (p *Pool) Release(c *Conn) {
	if time.Since(c.createdAt) >= p.maxLife {
		p.mu.Lock()
		p.open--
		p.mu.Unlock()
		return
	}
	select {
	case p.idle <- c:
		// Returned to idle pool.
	default:
		// Idle queue full: close the excess connection.
		p.mu.Lock()
		p.open--
		p.mu.Unlock()
	}
}

// Stats returns a one-line summary of pool counters.
func (p *Pool) Stats() string {
	p.mu.Lock()
	open, idle := p.open, len(p.idle)
	p.mu.Unlock()
	return fmt.Sprintf("open=%-3d idle=%-3d acquired=%-4d created=%-3d reused=%d",
		open, idle, p.acquired.Load(), p.created.Load(), p.reused.Load())
}

func main() {
	// A production API service: allow up to 25 simultaneous connections,
	// keep 10 warm between requests, retire connections after 5 minutes.
	//
	// sql.DB equivalent:
	//   db.SetMaxOpenConns(25)
	//   db.SetMaxIdleConns(10)
	//   db.SetConnMaxLifetime(5 * time.Minute)
	//   db.SetConnMaxIdleTime(2 * time.Minute)
	pool := NewPool(25, 10, 5*time.Minute)

	fmt.Println("pool config: maxOpen=25  maxIdle=10  maxLife=5m")
	fmt.Println()

	// Burst: 20 workers each run 3 queries concurrently.
	// Peak concurrency = 20, well under maxOpen=25, so no blocking.
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			ctx := context.Background()
			for range 3 {
				c, err := pool.Acquire(ctx)
				if err != nil {
					fmt.Printf("worker %d: acquire error: %v\n", workerID, err)
					return
				}
				c.Exec("SELECT * FROM orders WHERE worker_id = ?")
				pool.Release(c)
			}
		}(i)
	}
	wg.Wait()
	fmt.Println("after burst (20 workers x 3 queries):")
	fmt.Println(" ", pool.Stats())
	// Expect: created~20, reused~40 (each worker reuses its connection for query 2 and 3)

	// Sequential queries reuse idle connections: 0 new connections opened.
	fmt.Println()
	ctx := context.Background()
	for range 5 {
		c, _ := pool.Acquire(ctx)
		c.Exec("SELECT NOW()")
		pool.Release(c)
	}
	fmt.Println("after 5 sequential queries (should be 0 new connections created):")
	fmt.Println(" ", pool.Stats())

	fmt.Println()
	fmt.Println("sql.DB production settings reference:")
	fmt.Println("  db.SetMaxOpenConns(25)                 // hard cap; requests block when reached")
	fmt.Println("  db.SetMaxIdleConns(10)                 // warm connections after a burst dies down")
	fmt.Println("  db.SetConnMaxLifetime(5 * time.Minute) // avoid stale connections after DB restart")
	fmt.Println("  db.SetConnMaxIdleTime(2 * time.Minute) // reclaim connections idle longer than this")
	fmt.Println()
	fmt.Println("common mistakes:")
	fmt.Println("  MaxOpenConns=0 (default) means unlimited -- can exhaust DB connection slots")
	fmt.Println("  MaxIdleConns=0           means no reuse  -- every query pays connection overhead")
	fmt.Println("  no ConnMaxLifetime       means connections live forever through DB failovers")
}
