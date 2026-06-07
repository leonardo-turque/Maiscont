FROM golang:1.22-bookworm AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/maiscont ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update \
  && apt-get install -y --no-install-recommends ca-certificates poppler-utils libreoffice-calc fonts-dejavu tzdata \
  && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=build /out/maiscont /usr/local/bin/maiscont
COPY web ./web
COPY migrations ./migrations

ENV APP_HOST=0.0.0.0 \
    APP_PORT=8080 \
    FRONTEND_DIR=/app/web/frontend \
    STORAGE_DIR=/app/data/outputs \
    UPLOAD_DIR=/app/data/uploads

RUN mkdir -p /app/data/uploads /app/data/outputs
EXPOSE 8080

CMD ["maiscont"]
