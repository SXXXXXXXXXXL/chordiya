# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS builder

WORKDIR /src

# backend/proxy/go.mod uses `replace he-ketiyama/backend/local => ../local`,
# so the build context must be the repository root containing both modules.
COPY backend/local/go.mod backend/local/go.sum ./backend/local/
COPY backend/proxy/go.mod ./backend/proxy/

RUN cd backend/local && go mod download && \
    cd ../proxy && go mod download

COPY backend/local ./backend/local
COPY backend/proxy ./backend/proxy

RUN cd backend/proxy && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/he-ketiyama-proxy ./cmd/proxy

FROM alpine:3.21 AS runtime

RUN apk --no-cache add ca-certificates && \
    addgroup -S -g 10001 appgroup && \
    adduser -S -u 10001 -G appgroup -H -D appuser

WORKDIR /app

COPY --from=builder --chown=appuser:appgroup /out/he-ketiyama-proxy /usr/local/bin/he-ketiyama-proxy

ENV PORT=8080 \
    CACHE_TTL_SECONDS=300 \
    RATE_LIMIT_RPM=60 \
    ALLOWED_ORIGINS=

EXPOSE 8080

USER appuser:appgroup

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:${PORT:-8080}/api/v1/health" || exit 1

ENTRYPOINT ["/usr/local/bin/he-ketiyama-proxy"]
