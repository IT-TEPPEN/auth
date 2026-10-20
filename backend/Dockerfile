# API サーバー（Go 版）のイメージ。
# 現行の Python 版と同じく、ポート 8000 で待ち受ける。
FROM golang:1.23-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/auth-server ./cmd/server

FROM alpine:3.20

RUN adduser -D -u 10001 app
USER app

COPY --from=build /out/auth-server /usr/local/bin/auth-server

ENV PORT=8000 \
    FRONTEND_DIR="" \
    GIN_MODE=release
EXPOSE 8000

ENTRYPOINT ["/usr/local/bin/auth-server"]
