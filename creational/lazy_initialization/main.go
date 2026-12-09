package main

import (
	"fmt"
	"sync"
)

// Config holds the database connection settings.
type Config struct {
	DSN          string
	MaxOpenConns int
}

// DB represents a database connection pool.
// In production, this wraps *sql.DB or a similar pool.
type DB struct {
	dsn          string
	maxOpenConns int
}

// Query simulates running a database query.
func (db *DB) Query(sql string) string {
	return fmt.Sprintf("[%s] rows from %s", sql, db.dsn)
}

var (
	instance *DB
	once     sync.Once
)

// InitDB opens the connection pool exactly once. Call this at application startup,
// before any call to GetDB. Subsequent calls are safe but have no effect.
func InitDB(cfg Config) {
	once.Do(func() {
		fmt.Println("  [init] opening connection pool to", cfg.DSN)
		// In production:
		//   db, err := sql.Open("postgres", cfg.DSN)
		//   db.SetMaxOpenConns(cfg.MaxOpenConns)
		instance = &DB{dsn: cfg.DSN, maxOpenConns: cfg.MaxOpenConns}
	})
}

// GetDB returns the shared DB instance. InitDB must be called before GetDB.
func GetDB() *DB {
	return instance
}

func main() {
	cfg := Config{DSN: "postgres://app:secret@db:5432/prod", MaxOpenConns: 25}

	fmt.Println("--- init at startup (runs once) ---")
	InitDB(cfg)
	InitDB(cfg) // safe to call again; has no effect

	fmt.Println("\n--- first use ---")
	db1 := GetDB()
	fmt.Println(db1.Query("SELECT version()"))

	fmt.Println("\n--- second use (same instance) ---")
	db2 := GetDB()
	fmt.Println(db2.Query("SELECT count(*) FROM orders"))

	fmt.Printf("\nsame instance: %v\n", db1 == db2)

	// GetDB is safe to call from any goroutine after InitDB completes.
	fmt.Println("\n--- concurrent access ---")
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			d := GetDB()
			fmt.Printf("  goroutine %d got pointer %p\n", id, d)
		}(i)
	}
	wg.Wait()
}
