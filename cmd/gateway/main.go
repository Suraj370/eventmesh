package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/cotishq/eventmesh/internal/envelope"
	"github.com/cotishq/eventmesh/internal/routing"
	"github.com/cotishq/eventmesh/proto"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	port           = flag.Int("port", 50051, "gRPC listen port")
	metricsAddr    = flag.String("metrics-addr", ":2112", "Prometheus metrics listen address")
	kafkaBroker    = flag.String("kafka-broker", "localhost:9092", "Kafka broker address")
	routesFile     = flag.String("routes-file", "config/routes.yaml", "path to the routing config")
	schemaRegistry = flag.String("schema-registry", "http://localhost:8080", "schema registry base URL")
)

type metrics struct {
	published prometheus.CounterVec
	rejected  prometheus.CounterVec
}

func newMetrics(reg prometheus.Registerer) *metrics {
	return &metrics{
		published: *promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
			Name: "eventmesh_gateway_events_published_total",
			Help: "Events accepted and published to Kafka, by topic",
		}, []string{"topic", "source"}),
		rejected: *promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
			Name: "eventmesh_gateway_events_rejected_total",
			Help: "Events rejected by schema validation, by event type",
		}, []string{"type"}),
	}
}

type gatewayServer struct {
	proto.UnimplementedGatewayServiceServer
	writer   *kafka.Writer
	routes   *routing.Table
	registry string
	httpc    *http.Client
	metrics  *metrics
}

func (s *gatewayServer) validate(ctx context.Context, eventType string, payload json.RawMessage) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/validate/%s", s.registry, eventType), bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build validation request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpc.Do(req)
	if err != nil {
		return fmt.Errorf("schema registry unreachable: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Valid  bool   `json:"valid"`
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode validation response: %w", err)
	}
	if !result.Valid {
		return fmt.Errorf("schema validation failed: %s", result.Reason)
	}
	return nil
}

func (s *gatewayServer) PublishEvent(ctx context.Context, req *proto.PublishEventRequest) (*proto.PublishEventResponse, error) {
	if req.GetType() == "" || req.GetSource() == "" {
		return nil, status.Error(codes.InvalidArgument, "type and source are required")
	}

	payload := json.RawMessage(req.GetPayload())
	if !json.Valid(payload) {
		s.metrics.rejected.WithLabelValues(req.GetType()).Inc()
		return nil, status.Error(codes.InvalidArgument, "payload must be valid JSON")
	}

	if err := s.validate(ctx, req.GetType(), payload); err != nil {
		s.metrics.rejected.WithLabelValues(req.GetType()).Inc()
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}

	e := envelope.Event{
		ID:        req.GetId(),
		Type:      req.GetType(),
		Source:    req.GetSource(),
		Payload:   payload,
		Timestamp: time.Now(),
	}

	bytes, err := json.Marshal(e)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "marshal event: %v", err)
	}

	topic := s.routes.TopicFor(e.Type)
	err = s.writer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   []byte(e.Type),
		Value: bytes,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "publish to kafka: %v", err)
	}

	s.metrics.published.WithLabelValues(topic, e.Source).Inc()
	log.Printf("published %s from %s -> topic %s", e.Type, e.Source, topic)

	return &proto.PublishEventResponse{
		Status: "ok",
		Topic:  topic,
	}, nil
}

func main() {
	flag.Parse()

	routes, err := routing.Load(*routesFile)
	if err != nil {
		log.Fatalf("failed to load routing config: %v", err)
	}

	reg := prometheus.NewRegistry()
	m := newMetrics(reg)

	go func() {
		http.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
		log.Printf("metrics server listening at %s", *metricsAddr)
		http.ListenAndServe(*metricsAddr, nil)
	}()

	w := &kafka.Writer{
		Addr:     kafka.TCP(*kafkaBroker),
		Balancer: &kafka.LeastBytes{},
	}
	defer w.Close()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	srv := grpc.NewServer()
	proto.RegisterGatewayServiceServer(srv, &gatewayServer{
		writer:   w,
		routes:   routes,
		registry: *schemaRegistry,
		httpc:    &http.Client{Timeout: 5 * time.Second},
		metrics:  m,
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		log.Println("shutting down gateway")
		srv.GracefulStop()
	}()

	log.Printf("gateway listening at %v", lis.Addr())
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
