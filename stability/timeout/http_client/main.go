// Real-world example: an HTTP client with per-request timeouts via context.
//
// Two scenarios are shown against a local test server:
//   1. The server responds within the deadline: request succeeds.
//   2. The server takes longer than the deadline: request is cancelled.
//
// The per-request context deadline is the idiomatic way to enforce timeouts
// in Go HTTP clients, because it propagates through the entire call stack and
// can be tuned independently for each request (tighter for health checks,
// looser for large uploads) without replacing the client.
//
// In production you would also set http.Client.Timeout as a hard ceiling on
// the total exchange time (dial + TLS + send + receive + body read), so that
// a misconfigured or missing context does not cause an indefinite hang.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

// get performs an HTTP GET with a per-request deadline.
// The deadline is enforced via context, which the http package passes to
// the underlying transport so the connection is torn down promptly on cancel.
func get(client *http.Client, url string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", fmt.Errorf("deadline exceeded after %v", timeout)
		}
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read body: %w", err)
	}
	return string(body), nil
}

func main() {
	// Test server: /fast responds in 50ms, /slow responds in 500ms.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/fast":
			time.Sleep(50 * time.Millisecond)
			fmt.Fprint(w, `{"status":"ok","service":"inventory"}`)
		case "/slow":
			time.Sleep(500 * time.Millisecond)
			fmt.Fprint(w, `{"status":"ok"}`)
		}
	}))
	defer server.Close()

	client := &http.Client{
		// Hard ceiling on the full exchange; per-request context can be tighter.
		Timeout: 5 * time.Second,
	}

	fmt.Println("--- Request 1: fast endpoint, 200ms deadline (should succeed) ---")
	body, err := get(client, server.URL+"/fast", 200*time.Millisecond)
	if err != nil {
		fmt.Printf("  error: %v\n", err)
	} else {
		fmt.Printf("  response: %s\n", body)
	}

	fmt.Println("\n--- Request 2: slow endpoint, 200ms deadline (should time out) ---")
	body, err = get(client, server.URL+"/slow", 200*time.Millisecond)
	if err != nil {
		fmt.Printf("  error: %v\n", err)
	} else {
		fmt.Printf("  response: %s\n", body)
	}

	fmt.Println("\n--- Request 3: slow endpoint, 1s deadline (should succeed) ---")
	body, err = get(client, server.URL+"/slow", 1*time.Second)
	if err != nil {
		fmt.Printf("  error: %v\n", err)
	} else {
		fmt.Printf("  response: %s\n", body)
	}
}
