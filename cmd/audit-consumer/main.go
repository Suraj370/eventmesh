package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/cotishq/eventmesh/internal/envelope"
	"github.com/cotishq/eventmesh/internal/kafkafanin"
)

const groupID = "audit-group"

var (
	kafkaBroker = flag.String("kafka-broker", "localhost:9092", "Kafka broker address")
	topics      = flag.String("topics", "orders-events,user-events,misc-events", "comma-separated topics to audit")
)

func main() {
	flag.Parse()
	topicList := strings.Split(*topics, ",")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	messages := kafkafanin.Fanin(ctx, []string{*kafkaBroker}, groupID, topicList)

	for msg := range messages {
		var e envelope.Event
		if err := json.Unmarshal(msg.Value, &e); err != nil {
			fmt.Printf("[audit] failed to unmarshal from %s: %v\n", msg.Topic, err)
			continue
		}
		fmt.Printf("[audit] %s: source=%s type=%s topic=%s\n", time.Now().Format(time.RFC3339), e.Source, e.Type, msg.Topic)
	}

	fmt.Println("audit-consumer stopped")
}
