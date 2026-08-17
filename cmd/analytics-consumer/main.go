package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/cotishq/eventmesh/internal/envelope"
	"github.com/cotishq/eventmesh/internal/idempotency"
	"github.com/cotishq/eventmesh/internal/kafkafanin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/segmentio/kafka-go"
)

const groupID = "analytics-group"

var (
	kafkaBroker = flag.String("kafka-broker", "localhost:9092", "Kafka broker address")
	topics      = flag.String("topics", "orders-events,user-events,misc-events", "comma-separated topics to consume")
	redisAddr   = flag.String("redis-addr", "localhost:6379", "Redis address for shared idempotency")
	metricsAddr = flag.String("metrics-addr", ":2113", "Prometheus metrics listen address")
)

type metrics struct {
	processed prometheus.CounterVec
	dlq       prometheus.CounterVec
	duplicate prometheus.CounterVec
}

func newMetrics(reg prometheus.Registerer) *metrics {
	return &metrics{
		processed: *promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
			Name: "eventmesh_analytics_events_processed_total",
			Help: "Events successfully processed, by type",
		}, []string{"type"}),
		dlq: *promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
			Name: "eventmesh_analytics_events_dlq_total",
			Help: "Events sent to the dead-letter topic after exhausting retries, by type",
		}, []string{"type"}),
		duplicate: *promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
			Name: "eventmesh_analytics_events_duplicate_total",
			Help: "Duplicate events skipped via the shared idempotency store",
		}, []string{"type"}),
	}
}

// knownEventTypes mirrors what schemas have been registered for these demo
// producers. An event whose type isn't recognized here is a genuine
// processing failure — analytics doesn't know how to count it — and after
// retries are exhausted it is routed to the dead-letter topic instead of
// being silently dropped.
var knownEventTypes = map[string]bool{
	"order.created": true,
	"user.signup":   true,
}

func processEvent(e envelope.Event, counts map[string]int) error {
	if !knownEventTypes[e.Type] {
		return fmt.Errorf("event %s has unrecognized type %q", e.ID, e.Type)
	}
	if len(e.Payload) == 0 {
		return fmt.Errorf("event %s has empty payload", e.ID)
	}

	counts[e.Type]++
	fmt.Printf("[analytics] %s count=%d\n", e.Type, counts[e.Type])
	return nil
}

func main() {
	flag.Parse()
	topicList := strings.Split(*topics, ",")

	dedup := idempotency.NewStore(*redisAddr, 24*time.Hour)
	defer dedup.Close()

	dlq := &kafka.Writer{
		Addr:     kafka.TCP(*kafkaBroker),
		Topic:    "dead-letter",
		Balancer: &kafka.LeastBytes{},
	}
	defer dlq.Close()

	reg := prometheus.NewRegistry()
	m := newMetrics(reg)

	go func() {
		http.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
		log.Printf("metrics server listening at %s", *metricsAddr)
		http.ListenAndServe(*metricsAddr, nil)
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	messages := kafkafanin.Fanin(ctx, []string{*kafkaBroker}, groupID, topicList)

	counts := make(map[string]int)
	for msg := range messages {
		var e envelope.Event
		if err := json.Unmarshal(msg.Value, &e); err != nil {
			log.Printf("[%s] failed to unmarshal event: %v", msg.Topic, err)
			continue
		}

		seen, err := dedup.SeenBefore(ctx, groupID, e.ID)
		if err != nil {
			log.Printf("idempotency check failed for %s: %v (processing anyway)", e.ID, err)
		} else if seen {
			m.duplicate.WithLabelValues(e.Type).Inc()
			fmt.Printf("[analytics] duplicate event skipped: %s\n", e.ID)
			continue
		}

		const maxRetries = 3
		var processErr error
		for attempt := 0; attempt < maxRetries; attempt++ {
			processErr = processEvent(e, counts)
			if processErr == nil {
				m.processed.WithLabelValues(e.Type).Inc()
				break
			}
			fmt.Printf("[analytics] attempt %d failed for %s: %v\n", attempt+1, e.ID, processErr)
			time.Sleep(time.Duration(attempt+1) * time.Second)
		}

		if processErr != nil {
			fmt.Printf("[analytics] all retries exhausted for %s, sending to DLQ\n", e.ID)
			raw, _ := json.Marshal(e)
			if err := dlq.WriteMessages(context.Background(), kafka.Message{
				Key:   []byte(e.ID),
				Value: raw,
			}); err != nil {
				log.Printf("failed to write %s to DLQ: %v", e.ID, err)
			}
			m.dlq.WithLabelValues(e.Type).Inc()
		}
	}

	fmt.Println("analytics-consumer stopped")
}
