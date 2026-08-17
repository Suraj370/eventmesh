# EventMesh

A multi-service event mesh in Go: independent services publish events through
a shared gateway, which validates them against a schema registry and routes
them to Kafka topics by a config-driven routing table — not one hardcoded
producer/topic/consumer chain.

It's designed around a few hard-learned rules for pub/sub systems with more
than one producer and more than one consumer replica:

- **Topic routing is config, not code.** A new event type gets a routing
  entry, not a gateway code change.
- **Payloads are validated, not trusted.** The schema registry checks
  structured JSON payloads per event type before anything hits Kafka.
- **Dedup has to survive multiple replicas.** Duplicate detection lives in
  Redis (`SETNX` + TTL) instead of a per-process in-memory map, so it's
  shared across every replica of a consumer group and doesn't grow forever.
- **The DLQ path has to actually be reachable.** Consumers genuinely reject
  unrecognized event types and malformed payloads, so retries and the
  dead-letter write are real code paths, not dead ones.
- **One consumer can span the whole mesh.** `kafkafanin` lets a single
  consumer subscribe across every topic instead of being pinned to one.

## Architecture

```text
                     ┌──────────────────┐
orders-service ────▶ │                  │
                     │      gateway     │──validate──▶ schema-registry
users-service  ────▶ │  (gRPC ingest)   │
                     └────────┬─────────┘
                              │ routes by event type (config/routes.yaml)
                 ┌────────────┼────────────┐
                 ▼            ▼            ▼
          orders-events  user-events  misc-events      (Kafka topics)
                 │            │            │
                 └─────┬──────┴──────┬─────┘
                        ▼             ▼
              analytics-consumer  audit-consumer      (subscribe to all topics)
                        │
                  retries, then
                        ▼
                  dead-letter topic ──▶ dlq-consumer

Redis: shared idempotency store (dedup across analytics-consumer replicas)
```

## Stack

| Layer | Tech |
|-------|------|
| API | gRPC + Protocol Buffers |
| Messaging | Kafka (multi-topic) |
| Schema contracts | Custom lightweight registry (HTTP, JSON) |
| Idempotency | Redis (`SETNX` + TTL), shared across replicas |
| Language | Go |
| Containers | Docker |
| Observability | Prometheus, Grafana |

## Project Structure

```text
cmd/
  gateway/              gRPC ingest point: validates via schema-registry, routes to Kafka
  schema-registry/      HTTP service: register/fetch/validate event schemas
  orders-service/       example producer — emits order.* events
  users-service/        example producer — emits user.* events
  analytics-consumer/   subscribes across topics, dedups via Redis, retries then DLQs
  audit-consumer/       subscribes across topics, prints an audit trail
  dlq-consumer/         reads the dead-letter topic

internal/
  envelope/             shared Event wire format (structured JSON payload)
  routing/               event-type -> topic routing table, loaded from config/routes.yaml
  schema/                lightweight schema validation (required fields + types)
  idempotency/           Redis-backed shared dedup store
  kafkafanin/            fan-in reader: one consumer, many Kafka topics
  gatewayclient/         shared gRPC client used by every producer service

proto/                  gateway.proto — the one contract every producer speaks
config/routes.yaml       event-type -> topic routing table
scripts/register-schemas.sh   seeds the demo schemas into a running registry
```

## Development phases

This repo is being built as a sequence of phases, each its own commit:

1. **Contracts & routing** — `proto/gateway.proto`, the `Event` envelope, and the
   config-driven routing table. Establishes that new event types are a config
   change, not a code change.
2. **Producers** — `gatewayclient` plus two independent example services
   (`orders-service`, `users-service`) to prove the mesh works with more than
   one uncoordinated publisher.
3. **Consumers** — shared Redis-backed idempotency, multi-topic fan-in, and a
   `processEvent` that can genuinely fail so the DLQ path is real.
4. **Local dev stack** *(this phase)* — Dockerfiles for every service, a full
   `docker-compose.yml` (Kafka, Redis, schema-registry, gateway, producers,
   consumers, Prometheus, Grafana), and Prometheus scrape config.
5. **Kubernetes** *(next)* — Helm chart for all seven services + Redis, with
   resource requests/limits and health probes from the start.
6. **GCP infrastructure** *(next)* — Terraform for GKE + Artifact Registry +
   VPC, GCP-native from the start.
7. **GitOps** *(next)* — ArgoCD Application manifest for auto-sync on push.

## Local Setup

```bash
# start the full stack (Kafka, Redis, schema-registry, gateway,
# both producers, all three consumers, Prometheus, Grafana)
docker compose up -d --build

# schemas are seeded automatically by the seed-schemas one-shot container;
# to re-seed manually against a registry exposed on localhost:
./scripts/register-schemas.sh

# watch it work
docker compose logs -f analytics-consumer audit-consumer dlq-consumer

# access Grafana / Prometheus
# Grafana:    http://localhost:3001  (admin/admin by default)
# Prometheus: http://localhost:9091
```

To run a service against a malformed/unrecognized event type and watch it
land in the DLQ, publish directly through the gateway with an event type that
has no registered schema and isn't in `analytics-consumer`'s
`knownEventTypes` — e.g. `type=payment.refunded` — and follow it in
`dlq-consumer`'s logs.
