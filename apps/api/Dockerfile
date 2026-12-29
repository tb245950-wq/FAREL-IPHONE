
# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/vulnsight-api \
    ./cmd/server

RUN CGO_ENABLED=0 GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/vulnsight-migrate \
    ./cmd/migrate

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/vulnsight-provision ./cmd/provision
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/vulnsight-bootstrap ./cmd/bootstrap
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/vulnsight-evidence-reconcile ./cmd/evidence-reconcile

FROM alpine:3.22 AS runner

RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app \
    && mkdir -p /var/lib/vulnsight/evidence \
    && chown app:app /var/lib/vulnsight/evidence

WORKDIR /app

COPY --from=builder /out/vulnsight-api ./vulnsight-api
COPY --from=builder /out/vulnsight-migrate ./vulnsight-migrate
COPY --from=builder /out/vulnsight-provision ./vulnsight-provision
COPY --from=builder /out/vulnsight-bootstrap ./vulnsight-bootstrap
COPY --from=builder /out/vulnsight-evidence-reconcile ./vulnsight-evidence-reconcile

USER app

EXPOSE 8080

CMD ["./vulnsight-api"]
