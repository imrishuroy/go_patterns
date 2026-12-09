// Real-world example: an HTTP request builder using the fluent interface pattern.
//
// Libraries like go-resty and similar HTTP clients use this exact shape.
// In production, replace the simulated execute with http.DefaultClient.Do(req)
// using the assembled http.Request.
package main

import (
	"fmt"
)

// Request is an HTTP request under construction.
// Every builder method returns the same pointer so calls can chain.
type Request struct {
	method  string
	url     string
	headers map[string]string
	body    string
	timeout int // seconds
}

// NewRequest starts building a request with defaults.
func NewRequest() *Request {
	return &Request{
		method:  "GET",
		headers: make(map[string]string),
		timeout: 30,
	}
}

// GET sets the method to GET and the target URL.
func (r *Request) GET(url string) *Request {
	r.method = "GET"
	r.url = url
	return r
}

// POST sets the method to POST and the target URL.
func (r *Request) POST(url string) *Request {
	r.method = "POST"
	r.url = url
	return r
}

// Header adds or replaces a request header.
func (r *Request) Header(key, value string) *Request {
	r.headers[key] = value
	return r
}

// Bearer sets the Authorization header to a bearer token.
func (r *Request) Bearer(token string) *Request {
	r.headers["Authorization"] = "Bearer " + token
	return r
}

// ContentType sets the Content-Type header.
func (r *Request) ContentType(ct string) *Request {
	r.headers["Content-Type"] = ct
	return r
}

// Body sets the request body.
func (r *Request) Body(body string) *Request {
	r.body = body
	return r
}

// Timeout sets the per-request timeout in seconds.
func (r *Request) Timeout(seconds int) *Request {
	r.timeout = seconds
	return r
}

// Execute is the terminal method. It prints what would be sent and returns a simulated response.
// In production, build an *http.Request here and call http.Client.Do.
func (r *Request) Execute() (string, error) {
	fmt.Printf("%s %s\n", r.method, r.url)
	for k, v := range r.headers {
		fmt.Printf("  %s: %s\n", k, v)
	}
	if r.body != "" {
		fmt.Printf("  body: %s\n", r.body)
	}
	fmt.Printf("  timeout: %ds\n", r.timeout)
	return "[simulated 200 OK]", nil
}

func main() {
	// GET request with bearer auth.
	fmt.Println("--- GET request ---")
	resp, _ := NewRequest().
		GET("https://api.example.com/v1/orders").
		Bearer("eyJhbGciOiJSUzI1NiJ9").
		Header("Accept", "application/json").
		Timeout(10).
		Execute()
	fmt.Println("response:", resp)

	fmt.Println()

	// POST request with JSON body.
	fmt.Println("--- POST request ---")
	resp, _ = NewRequest().
		POST("https://api.example.com/v1/orders").
		Bearer("eyJhbGciOiJSUzI1NiJ9").
		ContentType("application/json").
		Body(`{"item":"laptop","qty":1}`).
		Timeout(5).
		Execute()
	fmt.Println("response:", resp)
}
