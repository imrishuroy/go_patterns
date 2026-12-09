// Real-world example: a push notification client configured with functional options.
//
// In production, replace the simulated send with a real HTTP call to
// Firebase FCM, Apple APNs, or a service like Twilio Notify.
// The functional options pattern keeps the constructor signature stable
// as new features (retries, auth, rate limiting) are added over time.
package main

import (
	"fmt"
	"time"
)

// NotificationClient sends push notifications to mobile devices.
type NotificationClient struct {
	endpoint   string
	authToken  string
	timeout    time.Duration
	maxRetries int
	dryRun     bool
}

// ClientOption configures a NotificationClient.
type ClientOption func(*NotificationClient)

// NewNotificationClient returns a client with safe defaults applied first.
func NewNotificationClient(opts ...ClientOption) *NotificationClient {
	c := &NotificationClient{
		endpoint:   "https://fcm.googleapis.com/fcm/send",
		timeout:    10 * time.Second,
		maxRetries: 3,
		dryRun:     false,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// WithAuthToken sets the bearer token for authenticating with the push service.
func WithAuthToken(token string) ClientOption {
	return func(c *NotificationClient) { c.authToken = token }
}

// WithTimeout overrides the per-request deadline.
func WithTimeout(d time.Duration) ClientOption {
	return func(c *NotificationClient) { c.timeout = d }
}

// WithMaxRetries sets how many times to retry a failed send before giving up.
func WithMaxRetries(n int) ClientOption {
	return func(c *NotificationClient) { c.maxRetries = n }
}

// WithDryRun enables dry-run mode: notifications are logged but never sent.
// Useful for staging environments.
func WithDryRun(enabled bool) ClientOption {
	return func(c *NotificationClient) { c.dryRun = enabled }
}

// WithEndpoint overrides the push service URL (useful for self-hosted or test servers).
func WithEndpoint(url string) ClientOption {
	return func(c *NotificationClient) { c.endpoint = url }
}

// Notification is the payload sent to a device.
type Notification struct {
	DeviceToken string
	Title       string
	Body        string
}

// Send delivers a notification. In dry-run mode it logs instead of sending.
func (c *NotificationClient) Send(n Notification) error {
	if c.dryRun {
		fmt.Printf("[dry-run] would send to %s: %q / %q\n", n.DeviceToken, n.Title, n.Body)
		return nil
	}
	// In production: POST to c.endpoint with bearer c.authToken, retry up to c.maxRetries times.
	fmt.Printf("[send] to %s via %s (timeout=%s retries=%d): %q\n",
		n.DeviceToken, c.endpoint, c.timeout, c.maxRetries, n.Title)
	return nil
}

func main() {
	// Production client: auth token, tighter timeout, fewer retries.
	prodClient := NewNotificationClient(
		WithAuthToken("AAAA-prod-token"),
		WithTimeout(5*time.Second),
		WithMaxRetries(2),
	)
	prodClient.Send(Notification{
		DeviceToken: "device-token-abc",
		Title:       "Your order shipped",
		Body:        "Estimated delivery: tomorrow",
	})

	// Staging client: same settings as production but dry-run so nothing actually sends.
	stagingClient := NewNotificationClient(
		WithAuthToken("AAAA-staging-token"),
		WithDryRun(true),
	)
	stagingClient.Send(Notification{
		DeviceToken: "device-token-xyz",
		Title:       "Test notification",
		Body:        "Checking staging pipeline",
	})

	// Test client: points at a local mock server, no auth needed.
	testClient := NewNotificationClient(
		WithEndpoint("http://localhost:9090/push"),
		WithDryRun(false),
	)
	testClient.Send(Notification{
		DeviceToken: "mock-device",
		Title:       "Integration test",
		Body:        "Verifying delivery pipeline",
	})
}
