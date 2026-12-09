package main

import (
	"errors"
	"fmt"
	"time"
)

// Config groups all settings for a CacheClient.
// Keeping them in a struct makes it easy to pass configuration across package
// boundaries and to validate everything in one place inside the factory.
type Config struct {
	Host        string
	Port        int
	MaxIdle     int
	MaxActive   int
	DialTimeout time.Duration
}

// CacheClient is a simple in-memory cache.
// In production, replace the internal map with a real Redis connection pool.
type CacheClient struct {
	addr        string
	maxIdle     int
	maxActive   int
	dialTimeout time.Duration
	store       map[string]string
}

// NewCacheClient validates cfg and returns a ready-to-use CacheClient.
// All validation happens here so the caller never receives a partially configured client.
func NewCacheClient(cfg Config) (*CacheClient, error) {
	if cfg.Host == "" {
		return nil, errors.New("cache: host is required")
	}
	if cfg.Port <= 0 || cfg.Port > 65535 {
		return nil, fmt.Errorf("cache: invalid port %d", cfg.Port)
	}

	// Apply defaults for optional fields the caller did not set.
	if cfg.MaxIdle <= 0 {
		cfg.MaxIdle = 5
	}
	if cfg.MaxActive <= 0 {
		cfg.MaxActive = 20
	}
	if cfg.DialTimeout == 0 {
		cfg.DialTimeout = 3 * time.Second
	}

	return &CacheClient{
		addr:        fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		maxIdle:     cfg.MaxIdle,
		maxActive:   cfg.MaxActive,
		dialTimeout: cfg.DialTimeout,
		store:       make(map[string]string),
	}, nil
}

// Set stores a key-value pair in the cache.
func (c *CacheClient) Set(key, value string) {
	c.store[key] = value
}

// Get retrieves a value from the cache. The second return value is false on a miss.
func (c *CacheClient) Get(key string) (string, bool) {
	v, ok := c.store[key]
	return v, ok
}

func (c *CacheClient) String() string {
	return fmt.Sprintf("CacheClient{addr:%s maxIdle:%d maxActive:%d timeout:%s}",
		c.addr, c.maxIdle, c.maxActive, c.dialTimeout)
}

func main() {
	// Happy path: all required fields provided, optional fields use defaults.
	client, err := NewCacheClient(Config{
		Host:        "redis.internal",
		Port:        6379,
		MaxIdle:     10,
		MaxActive:   50,
		DialTimeout: 2 * time.Second,
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("connected:", client)

	client.Set("session:abc123", "user_id=42")
	if val, ok := client.Get("session:abc123"); ok {
		fmt.Println("get session:abc123 ->", val)
	}

	fmt.Println()

	// Optional fields left at zero value; factory fills in defaults.
	minimal, err := NewCacheClient(Config{
		Host: "redis.internal",
		Port: 6379,
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("minimal config:", minimal)

	fmt.Println()

	// Validation: missing host.
	_, err = NewCacheClient(Config{Port: 6379})
	fmt.Println("missing host:", err)

	// Validation: port out of range.
	_, err = NewCacheClient(Config{Host: "redis.internal", Port: -1})
	fmt.Println("bad port:", err)
}
