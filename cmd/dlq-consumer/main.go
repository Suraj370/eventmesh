package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/cotishq/eventmesh/internal/envelope"
	"github.com/segmentio/kafka-go"
)

var (
	kafkaBroker = flag.String("kafka-broker", "localhost:9092", "Kafka broker address")
)

func main() {
	flag.Parse()

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{*kafkaBroker},
		Topic:   "dead-letter",
		GroupID: "dlq-group",
	})
	defer r.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	for {
		m, err := r.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				fmt.Println("\nshutting down dlq-consumer")
				break
			}
			fmt.Println("failed to read message:", err)
			continue
		}

		var e envelope.Event
		if err := json.Unmarshal(m.Value, &e); err != nil {
			fmt.Println("failed to unmarshal:", err)
			continue
		}

		fmt.Printf("[DLQ] failed event received: source=%s type=%s id=%s\n", e.Source, e.Type, e.ID)
	}
}
