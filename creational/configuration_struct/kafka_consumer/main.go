// Real-world example: a Kafka consumer group configured from a Config struct.
//
// In production, replace the simulated poll loop with calls to
// github.com/confluentinc/confluent-kafka-go or github.com/segmentio/kafka-go.
// The Config struct pattern suits Kafka because the full set of settings
// (brokers, group ID, topics, offsets) is naturally grouped and validated together
// before the consumer connects.
package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ConsumerConfig holds all settings for a Kafka consumer group.
type ConsumerConfig struct {
	Brokers         []string      // required: at least one broker address
	GroupID         string        // required: consumer group name
	Topics          []string      // required: topics to subscribe to
	AutoOffsetReset string        // "earliest" or "latest"; defaults to "latest"
	PollTimeout     time.Duration // per-poll deadline; defaults to 1s
	MaxPollRecords  int           // max records per poll; defaults to 500
}

// Consumer reads messages from one or more Kafka topics.
type Consumer struct {
	brokers        string
	groupID        string
	topics         []string
	offsetReset    string
	pollTimeout    time.Duration
	maxPollRecords int
}

// NewConsumer validates cfg, applies defaults, and returns a ready Consumer.
func NewConsumer(cfg ConsumerConfig) (*Consumer, error) {
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("kafka: at least one broker is required")
	}
	if cfg.GroupID == "" {
		return nil, errors.New("kafka: GroupID is required")
	}
	if len(cfg.Topics) == 0 {
		return nil, errors.New("kafka: at least one topic is required")
	}

	if cfg.AutoOffsetReset == "" {
		cfg.AutoOffsetReset = "latest"
	}
	if cfg.AutoOffsetReset != "earliest" && cfg.AutoOffsetReset != "latest" {
		return nil, fmt.Errorf("kafka: AutoOffsetReset must be 'earliest' or 'latest', got %q", cfg.AutoOffsetReset)
	}
	if cfg.PollTimeout == 0 {
		cfg.PollTimeout = time.Second
	}
	if cfg.MaxPollRecords == 0 {
		cfg.MaxPollRecords = 500
	}

	return &Consumer{
		brokers:        strings.Join(cfg.Brokers, ","),
		groupID:        cfg.GroupID,
		topics:         cfg.Topics,
		offsetReset:    cfg.AutoOffsetReset,
		pollTimeout:    cfg.PollTimeout,
		maxPollRecords: cfg.MaxPollRecords,
	}, nil
}

// Message represents a Kafka record.
type Message struct {
	Topic     string
	Partition int
	Offset    int64
	Key       string
	Value     string
}

// Poll simulates fetching a batch of messages from Kafka.
func (c *Consumer) Poll() []Message {
	// In production, this calls the real client's Poll() or ReadMessage().
	return []Message{
		{Topic: c.topics[0], Partition: 0, Offset: 100, Key: "order-1", Value: `{"id":1,"status":"placed"}`},
		{Topic: c.topics[0], Partition: 1, Offset: 55, Key: "order-2", Value: `{"id":2,"status":"shipped"}`},
	}
}

func (c *Consumer) String() string {
	return fmt.Sprintf("Consumer{brokers:%s group:%s topics:%v offsetReset:%s pollTimeout:%s maxRecords:%d}",
		c.brokers, c.groupID, c.topics, c.offsetReset, c.pollTimeout, c.maxPollRecords)
}

func main() {
	// Production consumer: start from latest offset, 100ms poll deadline.
	consumer, err := NewConsumer(ConsumerConfig{
		Brokers:        []string{"kafka-1:9092", "kafka-2:9092", "kafka-3:9092"},
		GroupID:        "order-processor",
		Topics:         []string{"orders"},
		PollTimeout:    100 * time.Millisecond,
		MaxPollRecords: 250,
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(consumer)
	fmt.Println()

	messages := consumer.Poll()
	for _, m := range messages {
		fmt.Printf("  topic=%-10s partition=%d offset=%d key=%s value=%s\n",
			m.Topic, m.Partition, m.Offset, m.Key, m.Value)
	}
	fmt.Println()

	// Backfill consumer: starts from the earliest offset to replay all history.
	backfill, err := NewConsumer(ConsumerConfig{
		Brokers:         []string{"kafka-1:9092"},
		GroupID:         "order-backfill",
		Topics:          []string{"orders"},
		AutoOffsetReset: "earliest",
		MaxPollRecords:  1000,
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("backfill:", backfill)
	fmt.Println()

	// Validation: missing required fields.
	_, err = NewConsumer(ConsumerConfig{Brokers: []string{"kafka:9092"}})
	fmt.Println("missing GroupID:", err)

	// Validation: invalid AutoOffsetReset value.
	_, err = NewConsumer(ConsumerConfig{
		Brokers: []string{"kafka:9092"}, GroupID: "g", Topics: []string{"t"},
		AutoOffsetReset: "beginning",
	})
	fmt.Println("bad offset reset:", err)
}
