# Multi-stage build for the bitmagnet inspector (Go backend + Angular Web UI).
# Stage 1: build the Angular web UI, which is embedded into the Go binary.
FROM node:20-alpine AS webui

WORKDIR /webui

COPY webui/package.json webui/package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY webui/ ./
RUN npm run build

# Stage 2: build the Go binary (embeds the web UI dist/).
FROM golang:1.23.6-alpine3.20 AS build

# VERSION is stamped into the binary; override with --build-arg VERSION=vX.Y.Z.
ARG VERSION=dev

RUN apk --update add \
    gcc \
    musl-dev \
    git

COPY . /build
COPY --from=webui /webui/dist /build/webui/dist

WORKDIR /build

RUN go build -ldflags "-s -w -X github.com/bitmagnet-io/bitmagnet/internal/version.GitTag=${VERSION}"

# Stage 3: minimal runtime image.
FROM alpine:3.21

RUN apk --update add \
    7zip \
    curl \
    iproute2-ss \
    tzdata \
    ca-certificates \
    && rm -rf /var/cache/apk/*

COPY --from=build /build/bitmagnet /usr/bin/bitmagnet
COPY scripts/send-alert.sh /usr/local/bin/send-alert.sh

# GeoIP databases and persistent state are mounted here.
VOLUME ["/data"]

ENV GEOIP_DIRECTORY=/data/geoip

EXPOSE 3333 3334/tcp 3334/udp 6881/tcp 6881/udp

HEALTHCHECK --interval=30s --timeout=5s --start-period=40s --retries=3 \
    CMD curl -fsS http://127.0.0.1:3333/api/health || exit 1

ENTRYPOINT ["bitmagnet"]
CMD ["worker", "run", "--all"]


