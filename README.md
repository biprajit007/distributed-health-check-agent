# distributed-health-check-agent

A very small Go HTTP service that exposes a /health endpoint returning the host name, current time, and a static ok=true value.

## Key features

- Single endpoint health API
- Returns hostname and RFC3339 timestamp
- Tiny dependency-free binary

## Project structure

- `main.go` — HTTP server implementation
- `go.mod` — Go module definition

## Requirements

- Go 1.22+

## Setup

```bash
git clone https://github.com/biprajit007/distributed-health-check-agent.git
cd distributed-health-check-agent
go run .
```

## Usage

### Request health status

```bash
curl http://localhost:8081/health
```

## Sample output

```text
{"hostname":"node-1","time":"2026-03-24T12:00:00Z","ok":true}
```

## Limitations / next improvements

- No readiness checks, dependencies, or authentication
- Port 8081 is hard-coded
