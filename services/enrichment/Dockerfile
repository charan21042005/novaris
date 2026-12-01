# Multi-stage build for NOVARIS Feature Enrichment Service
FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download || true

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /enrichment-worker .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/
COPY --from=builder /enrichment-worker .

ENTRYPOINT ["./enrichment-worker"]
