# Yanti Store: one container serving the shop, API and admin panel.
#   docker build -t yanti-store .
#   docker run -p 8080:8080 -v yanti-data:/data -e ADMIN_PASSWORD=... yanti-store

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
# Pure-Go SQLite: no C compiler needed, fully static binary.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 10001 yanti \
    && mkdir -p /data && chown yanti /data
WORKDIR /app
COPY --from=build /out/server /app/server
COPY frontend/ /app/frontend/
USER yanti
ENV PORT=8080 DATA_DIR=/data FRONTEND_DIR=/app/frontend
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/app/server"]
