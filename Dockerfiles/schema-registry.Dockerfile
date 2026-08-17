FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/schema-registry ./cmd/schema-registry
RUN mkdir /data

FROM gcr.io/distroless/static:nonroot
WORKDIR /app
COPY --from=builder /app/bin/schema-registry .
COPY --from=builder --chown=nonroot:nonroot /data /data

EXPOSE 8080
USER nonroot:nonroot

ENTRYPOINT [ "/app/schema-registry", "-data-file=/data/schemas.json" ]
