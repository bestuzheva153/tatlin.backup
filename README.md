# DNS Manager

HTTP-сервис и CLI для управления DNS-серверами в `resolv.conf`.

## Команды

```bash
go build ./cmd/dns-server
go build ./cmd/dnsctl

DNS_SERVER_RESOLV_PATH=./resolv.conf ./dns-server

./dnsctl list
./dnsctl add 8.8.8.8
./dnsctl delete 8.8.8.8

go test ./...
```

## API

```bash
GET    /health
GET    /dns
POST   /dns    {"address":"8.8.8.8"}
DELETE /dns    {"address":"8.8.8.8"}
```

Настройки сервера задаются через env: `DNS_SERVER_ADDR`, `DNS_SERVER_RESOLV_PATH`, `DNS_SERVER_READ_TIMEOUT`, `DNS_SERVER_READ_HEADER_TIMEOUT`, `DNS_SERVER_WRITE_TIMEOUT`, `DNS_SERVER_IDLE_TIMEOUT`, `DNS_SERVER_MAX_BODY_BYTES`, `DNS_SERVER_MANAGER_SHARDS`.
