# DNS Manager

Client-server application for managing DNS servers through `/etc/resolv.conf`.

## Build

```bash
go build ./cmd/dns-server
go build ./cmd/dnsctl
```

## Run server

```bash
sudo ./dns-server --addr :8080 --resolv /etc/resolv.conf
```

For local development use a temporary file:

```bash
./dns-server --addr :8080 --resolv ./resolv.conf
```

The server writes structured JSON logs to stdout. This helps diagnose incorrect behavior during runtime: each request includes method, path, status, duration, and server-side errors.

## CLI

```bash
./dnsctl --help
./dnsctl --server http://127.0.0.1:8080 list
./dnsctl --server http://127.0.0.1:8080 add 8.8.8.8
./dnsctl --server http://127.0.0.1:8080 delete 8.8.8.8
```

## REST API

- `GET /health` returns server health.
- `GET /dns` returns `{"servers":["8.8.8.8"]}`.
- `POST /dns` with `{"address":"8.8.8.8"}` adds a DNS server.
- `DELETE /dns` with `{"address":"8.8.8.8"}` removes a DNS server.

Invalid JSON, unknown fields, invalid IP addresses, duplicates, and missing DNS servers are returned as JSON errors with appropriate HTTP status codes.

## Test

```bash
go test ./...
```
