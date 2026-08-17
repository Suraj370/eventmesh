FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/gateway ./cmd/gateway

FROM gcr.io/distroless/static:nonroot
WORKDIR /app
COPY --from=builder /app/bin/gateway .
COPY --from=builder /app/config ./config

EXPOSE 50051 2112
USER nonroot:nonroot

ENTRYPOINT [ "/app/gateway" ]
