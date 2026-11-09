# One image: the Go server, which also serves the built frontend.
# Listens on port 8000, like the Python version.

FROM node:22-alpine AS frontend
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

FROM golang:1.27-alpine AS backend
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/auth-server ./cmd/server

FROM alpine:3.24
RUN adduser -D -u 10001 app
USER app
COPY --from=backend /out/auth-server /usr/local/bin/auth-server
COPY --from=frontend /src/dist /app/frontend
ENV PORT=8000 \
    FRONTEND_DIR=/app/frontend \
    GIN_MODE=release
EXPOSE 8000
ENTRYPOINT ["/usr/local/bin/auth-server"]
