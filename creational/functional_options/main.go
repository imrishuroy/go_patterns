package main

import (
	"fmt"
	"time"
)

// Server holds configuration for an HTTP server.
// All fields are unexported so callers must use the provided option functions.
type Server struct {
	host           string
	port           int
	readTimeout    time.Duration
	writeTimeout   time.Duration
	maxConnections int
}

// Option is a function that sets one configuration value on a Server.
// New options can be added in the future without changing NewServer.
type Option func(*Server)

// NewServer creates a Server with defaults, then applies each option in order.
// Options applied later override earlier ones.
func NewServer(opts ...Option) *Server {
	// Start from safe defaults so callers only specify what they want to change.
	s := &Server{
		host:           "localhost",
		port:           8080,
		readTimeout:    5 * time.Second,
		writeTimeout:   10 * time.Second,
		maxConnections: 100,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// WithHost overrides the host the server listens on.
func WithHost(host string) Option {
	return func(s *Server) { s.host = host }
}

// WithPort overrides the listening port.
func WithPort(port int) Option {
	return func(s *Server) { s.port = port }
}

// WithReadTimeout sets how long the server waits to read a full request.
func WithReadTimeout(d time.Duration) Option {
	return func(s *Server) { s.readTimeout = d }
}

// WithWriteTimeout sets how long the server waits to write a full response.
func WithWriteTimeout(d time.Duration) Option {
	return func(s *Server) { s.writeTimeout = d }
}

// WithMaxConnections caps the number of simultaneous connections.
func WithMaxConnections(n int) Option {
	return func(s *Server) { s.maxConnections = n }
}

func (s *Server) String() string {
	return fmt.Sprintf("host=%s port=%d readTimeout=%s writeTimeout=%s maxConns=%d",
		s.host, s.port, s.readTimeout, s.writeTimeout, s.maxConnections)
}

func main() {
	// No options: all defaults apply.
	defaultSrv := NewServer()
	fmt.Println("default:    ", defaultSrv)

	// Production server: only the fields that differ from defaults are listed.
	// Every unmentioned field keeps its default without the caller having to repeat it.
	prodSrv := NewServer(
		WithHost("0.0.0.0"),
		WithPort(443),
		WithReadTimeout(2*time.Second),
		WithWriteTimeout(5*time.Second),
		WithMaxConnections(10000),
	)
	fmt.Println("production: ", prodSrv)

	// Development server: only the port differs from the default.
	devSrv := NewServer(
		WithPort(3000),
	)
	fmt.Println("development:", devSrv)
}
