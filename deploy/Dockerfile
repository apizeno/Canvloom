# Stage 1: Build React frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /src/frontend
RUN corepack enable
COPY frontend/package.json frontend/pnpm-lock.yaml* ./
RUN pnpm install --frozen-lockfile || pnpm install
COPY frontend/ ./
RUN pnpm build

# Stage 2: Build Go backend (pure Go SQLite, zero CGO)
FROM golang:1.26-alpine AS backend-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY migrations/ ./migrations/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/canvloom ./cmd/server

# Stage 3: Minimal runtime image
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend-builder /out/canvloom /app/canvloom
COPY --from=frontend-builder /src/frontend/dist /app/web

ENV CANVLOOM_ENV=production \
    CANVLOOM_ADDR=0.0.0.0:8080 \
    CANVLOOM_DATA_DIR=/data \
    CANVLOOM_STATIC_DIR=/app/web

VOLUME ["/data"]
EXPOSE 8080

ENTRYPOINT ["/app/canvloom"]
