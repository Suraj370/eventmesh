FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/analytics-consumer ./cmd/analytics-consumer

FROM gcr.io/distroless/static:nonroot
WORKDIR /app
COPY --from=builder /app/bin/analytics-consumer .

EXPOSE 2113
USER nonroot:nonroot

ENTRYPOINT [ "/app/analytics-consumer" ]
