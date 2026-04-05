FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 go build -o /agent ./cmd/agent

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates libsqlite3-0 && rm -rf /var/lib/apt/lists/*

WORKDIR /workspace

COPY --from=builder /agent /usr/local/bin/agent

ENV HONEYPOT_DB_PATH=/workspace/var/lib/honeypot/honeytokens.db
ENV HONEYPOT_LOG_PATH=/workspace/var/log/honeypot/activations.log
ENV HONEYPOT_REGISTRY_DIR=/workspace/var/mock-registry
ENV HONEYPOT_BROWSER_DIR=/workspace/var/browser-credentials

ENTRYPOINT ["/usr/local/bin/agent"]
