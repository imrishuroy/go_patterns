// Real-world example: consuming from a message queue using the Generator pattern.
//
// A generator wraps the polling loop, turning it into a channel of messages.
// The caller only sees a clean stream of Message values.
// In production, replace pollQueue() with a real client (SQS, Kafka, RabbitMQ).
package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

// Message represents one item read from the queue.
type Message struct {
	ID      int
	Payload string
	At      time.Time
}

// messageQueue polls a queue and streams messages into a channel.
// It stops when ctx is cancelled. The buffer allows the poller to run
// slightly ahead of the processor.
func messageQueue(ctx context.Context) <-chan Message {
	ch := make(chan Message, 10)
	go func() {
		defer close(ch)
		id := 0
		for {
			msgs := pollQueue() // simulates one network round-trip to the queue
			for _, msg := range msgs {
				msg.ID = id
				id++
				select {
				case <-ctx.Done():
					return
				case ch <- msg:
				}
			}
		}
	}()
	return ch
}

// pollQueue simulates one poll to a remote message queue.
// In production: call sqs.ReceiveMessage, kafka.ReadMessage, etc.
func pollQueue() []Message {
	time.Sleep(100 * time.Millisecond) // simulate network latency
	count := rand.Intn(4)              // 0 to 3 messages per poll
	msgs := make([]Message, count)
	for i := range msgs {
		msgs[i] = Message{
			Payload: fmt.Sprintf("job-%d", rand.Intn(1000)),
			At:      time.Now(),
		}
	}
	return msgs
}

func processMessage(msg Message) {
	time.Sleep(30 * time.Millisecond)
	fmt.Printf("  [%s] processed msg %d: %s\n",
		msg.At.Format("15:04:05.000"), msg.ID, msg.Payload)
}

func main() {
	fmt.Println("consuming from message queue (runs for 1 second)...")
	fmt.Println()

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	count := 0
	for msg := range messageQueue(ctx) {
		processMessage(msg)
		count++
	}

	fmt.Printf("\nprocessed %d messages total\n", count)
}
