// orders-service is an example independent service in the mesh: it knows
// nothing about Kafka, consumers, or other producers — it only knows how
// to publish "order.*" events through the gateway.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/cotishq/eventmesh/internal/gatewayclient"
)

var (
	gatewayAddr = flag.String("gateway-addr", "localhost:50051", "gateway gRPC address")
	interval    = flag.Duration("interval", 5*time.Second, "how often to emit a synthetic order event")
)

type orderCreated struct {
	OrderID    string  `json:"order_id"`
	CustomerID string  `json:"customer_id"`
	Amount     float64 `json:"amount"`
}

func main() {
	flag.Parse()

	c, err := gatewayclient.Dial(*gatewayAddr, "orders-service")
	if err != nil {
		log.Fatalf("failed to connect to gateway: %v", err)
	}
	defer c.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	n := 0
	for {
		select {
		case <-ctx.Done():
			log.Println("orders-service shutting down")
			return
		case <-ticker.C:
			n++
			id := fmt.Sprintf("order-%d", n)
			payload := orderCreated{
				OrderID:    id,
				CustomerID: fmt.Sprintf("cust-%d", n%5),
				Amount:     float64(n%200) + 9.99,
			}

			pubCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			topic, err := c.Publish(pubCtx, id, "order.created", payload)
			cancel()
			if err != nil {
				log.Printf("failed to publish %s: %v", id, err)
				continue
			}
			log.Printf("published %s -> topic %s", id, topic)
		}
	}
}
