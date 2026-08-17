FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/orders-service ./cmd/orders-service

FROM gcr.io/distroless/static:nonroot
WORKDIR /app
COPY --from=builder /app/bin/orders-service .

USER nonroot:nonroot
ENTRYPOINT [ "/app/orders-service" ]
