FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/audit-consumer ./cmd/audit-consumer

FROM gcr.io/distroless/static:nonroot
WORKDIR /app
COPY --from=builder /app/bin/audit-consumer .

USER nonroot:nonroot
ENTRYPOINT [ "/app/audit-consumer" ]
