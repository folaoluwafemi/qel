# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/qeld ./cmd/qeld

# Alpine rather than distroless: ingestion shells out to pdftotext and ffmpeg, backups to pg_dump.
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata ffmpeg poppler-utils postgresql17-client \
    && adduser -D -u 65532 qel
COPY --from=builder /out/qeld /qeld

USER qel
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=10s --start-period=20s CMD wget -qO- http://127.0.0.1:8080/health >/dev/null || exit 1
ENTRYPOINT ["/qeld"]
