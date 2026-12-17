# Stage 1: Build React frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /src
ARG APP_VERSION=
ARG CANVLOOM_GIT_COMMIT=unknown
ARG CANVLOOM_BUILD_CHANNEL=dev
ENV CANVLOOM_GIT_COMMIT=${CANVLOOM_GIT_COMMIT} \
    CANVLOOM_BUILD_CHANNEL=${CANVLOOM_BUILD_CHANNEL}
RUN corepack enable && corepack prepare pnpm@11 --activate
COPY VERSION ./VERSION
RUN VER="$(tr -d ' \r\n' < /src/VERSION)" && \
    if [ -n "${APP_VERSION}" ] && [ "${APP_VERSION}" != "${VER}" ]; then \
      echo "ERROR: APP_VERSION (${APP_VERSION}) != root VERSION (${VER})" >&2; exit 1; \
    fi
WORKDIR /src/frontend
COPY frontend/package.json frontend/pnpm-lock.yaml* frontend/pnpm-workspace.yaml* ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
RUN pnpm build

# Stage 2: Build Go backend (pure Go SQLite, zero CGO)
FROM golang:1.26-alpine AS backend-builder
WORKDIR /src
ARG APP_VERSION=
ARG CANVLOOM_GIT_COMMIT=unknown
ARG CANVLOOM_BUILD_DATE=unknown
ARG CANVLOOM_BUILD_CHANNEL=dev
COPY VERSION ./VERSION
COPY version_embed.go ./version_embed.go
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY migrations/ ./migrations/
RUN VER="$(tr -d ' \r\n' < /src/VERSION)" && \
    if [ -n "${APP_VERSION}" ] && [ "${APP_VERSION}" != "${VER}" ]; then \
      echo "ERROR: APP_VERSION (${APP_VERSION}) != root VERSION (${VER})" >&2; exit 1; \
    fi && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath \
      -ldflags="-s -w -X github.com/apizeno/Canvloom/internal/version.Version=${VER} -X github.com/apizeno/Canvloom/internal/version.GitCommit=${CANVLOOM_GIT_COMMIT} -X github.com/apizeno/Canvloom/internal/version.BuildDate=${CANVLOOM_BUILD_DATE} -X github.com/apizeno/Canvloom/internal/version.BuildChannel=${CANVLOOM_BUILD_CHANNEL}" \
      -o /out/canvloom ./cmd/server

# Stage 3: Minimal production runtime image with FFmpeg/FFprobe for MP4 export & video compose
FROM alpine:3.21
ARG APP_VERSION=
ARG CANVLOOM_GIT_COMMIT=unknown
ARG CANVLOOM_BUILD_DATE=unknown

LABEL org.opencontainers.image.title="Canvloom" \
      org.opencontainers.image.description="Local-first multimodal AI infinite canvas and Motion Studio" \
      org.opencontainers.image.source="https://github.com/apizeno/Canvloom" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${APP_VERSION}" \
      org.opencontainers.image.revision="${CANVLOOM_GIT_COMMIT}" \
      org.opencontainers.image.created="${CANVLOOM_BUILD_DATE}"

RUN apk add --no-cache ca-certificates tzdata ffmpeg && \
    addgroup -S canvloom && adduser -S -G canvloom canvloom && \
    mkdir -p /app /data /tmp && \
    chown -R canvloom:canvloom /app /data

WORKDIR /app
COPY --from=backend-builder --chown=canvloom:canvloom /out/canvloom /app/canvloom
COPY --from=frontend-builder --chown=canvloom:canvloom /src/frontend/dist /app/web

ENV CANVLOOM_ENV=production \
    CANVLOOM_ADDR=0.0.0.0:8080 \
    CANVLOOM_DATA_DIR=/data \
    CANVLOOM_STATIC_DIR=/app/web \
    CANVLOOM_MOTION_REFERENCES_DIR=/app/web/motion/references

VOLUME ["/data"]
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/api/v1/health >/dev/null || exit 1

USER canvloom
ENTRYPOINT ["/app/canvloom"]
