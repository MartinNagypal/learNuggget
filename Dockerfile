# --- 1. Frontend bauen ---
FROM node:22-alpine AS web
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY index.html vite.config.js svelte.config.js jsconfig.json ./
COPY public ./public
COPY src ./src
RUN npm run build

# --- 2. Backend bauen (ohne CGO, der SQLite-Treiber ist reines Go) ---
FROM golang:1.27-alpine AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/backend .

# --- 3. Kleines Laufzeit-Image ---
FROM alpine:3.22
RUN apk add --no-cache tzdata \
    && adduser -D -H -u 10001 learnuggget \
    && mkdir /data && chown learnuggget:learnuggget /data
COPY --from=api /out/backend /app/backend
COPY --from=web /src/dist /app/dist

ENV APP_ENV=production \
    LISTEN_ADDR=:3000 \
    STATIC_DIR=/app/dist \
    DB_PATH=/data/learNuggget.db \
    BACKUP_DIR=/data/backups \
    BACKUP_RETENTION_DAYS=7

USER learnuggget
WORKDIR /data
VOLUME /data
EXPOSE 3000
ENTRYPOINT ["/app/backend"]
