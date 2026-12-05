# Raw UDP DNS Resolver (Go)

A lightweight CLI DNS resolver written from scratch in Go using only the standard library (`net`, `flag`, `strings`, `time`). It crafts raw RFC 1035 DNS query packets over UDP without relying on external DNS packages.

## Features

- Zero external dependencies (Go standard library only)
- Supports **IPv4 (`A`)** and **IPv6 (`AAAA`)** record queries
- Custom DNS resolver provider support (defaults to `1.1.1.1`)
- Built-in query latency measurement

## Usage

```bash
# Default query (tesla.com, IPv4, 1.1.1.1)
go run main.go

# Query a specific domain
go run main.go -domain google.com

# Query IPv6 (AAAA record) using Google DNS
go run main.go -domain cloudflare.com -type ipv6 -provider 8.8.8.8
