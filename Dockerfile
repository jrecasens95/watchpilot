# Web build
FROM node:20-alpine AS web-builder
WORKDIR /src/apps/web

COPY apps/web/package*.json ./
RUN npm ci

COPY apps/web/ ./

ENV VITE_API_URL=""
RUN npm run build


# API build
FROM golang:1.23-alpine AS api-builder
RUN apk add --no-cache build-base

WORKDIR /src/apps/api

COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download

COPY apps/api/ ./

RUN CGO_ENABLED=1 go build \
    -ldflags="-s -w" \
    -trimpath \
    -o /out/watchpilot \
    ./cmd/server


# Final image
FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget

WORKDIR /app

COPY --from=api-builder /out/watchpilot /app/watchpilot
COPY --from=web-builder /src/apps/web/dist /app/web

ENV PORT=3000
ENV WEB_DIR=/app/web
ENV DATABASE_URL=file:/data/watchpilot.db?cache=shared&_fk=1
ENV WATCHPILOT_CONTAINER=true

VOLUME ["/data"]
EXPOSE 3000

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:${PORT}/health || exit 1

CMD ["/app/watchpilot"]