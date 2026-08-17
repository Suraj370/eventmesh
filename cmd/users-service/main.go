// users-service is a second, independent example producer: it emits
// "user.*" events. It shares no code path with orders-service beyond the
// generic gateway client, demonstrating that onboarding a new service onto
// the mesh needs no changes to the gateway or to other services.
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
	interval    = flag.Duration("interval", 7*time.Second, "how often to emit a synthetic signup event")
)

type userSignup struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
}

func main() {
	flag.Parse()

	c, err := gatewayclient.Dial(*gatewayAddr, "users-service")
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
			log.Println("users-service shutting down")
			return
		case <-ticker.C:
			n++
			id := fmt.Sprintf("signup-%d", n)
			payload := userSignup{
				UserID: fmt.Sprintf("user-%d", n),
				Email:  fmt.Sprintf("user%d@example.com", n),
			}

			pubCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			topic, err := c.Publish(pubCtx, id, "user.signup", payload)
			cancel()
			if err != nil {
				log.Printf("failed to publish %s: %v", id, err)
				continue
			}
			log.Printf("published %s -> topic %s", id, topic)
		}
	}
}
