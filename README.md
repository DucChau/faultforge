# ⚡ faultforge

**A concurrent HTTP chaos proxy — inject latency, errors, drops, and corruption into any upstream service from localhost.**

> Scheduled and created by [hellohaven.ai](https://hellohaven.ai)

---

## Why faultforge?

Testing how your application handles failure is critical, but hard to do well locally. Most chaos engineering tools target Kubernetes or cloud infrastructure. **faultforge** sits between your client and any HTTP service, injecting configurable faults so you can test resilience from your laptop — no cloud required.

### Features

- 🎯 **Declarative YAML rules** — define fault patterns once, reuse everywhere
- ⏱️ **Latency injection** — add artificial delays to specific endpoints
- 🚫 **Error injection** — return configurable HTTP error codes
- 💥 **Connection abort** — simulate network failures by dropping connections
- 🔀 **Response corruption** — garble response bodies to test parsing resilience
- 🎲 **Probabilistic firing** — each rule fires at a configurable percentage (0-100%)
- 📊 **Stats endpoint** — track total requests, faults applied, per-rule hit counts
- 🏗️ **Path glob matching** — target specific URL patterns
- 🔍 **Method & header matching** — fine-grained control over which requests get faulted
- 🐳 **Docker-ready** — includes Dockerfile for containerized usage

---

## Architecture

```mermaid
flowchart TB
    Client["🖥️ Client / Browser / curl"]
    FF["⚡ faultforge proxy\n:9090"]
    Upstream["🎯 Upstream Service\n:8080"]

    Client -->|"HTTP Request"| FF

    subgraph faultforge ["faultforge internals"]
        direction TB
        Matcher["Rule Matcher\n(path, method, headers)"]
        Dice["Probability Engine\n(percentage roll)"]
        Faults["Fault Applicator"]
        Forwarder["Reverse Proxy"]

        Matcher --> Dice
        Dice -->|"fault fires"| Faults
        Dice -->|"fault skipped\nor latency-only"| Forwarder
    end

    FF --> Matcher
    Faults -->|"error/abort/corrupt"| Client
    Forwarder -->|"proxy request"| Upstream
    Upstream -->|"response"| Forwarder
    Forwarder -->|"proxied response"| Client
```

### Request Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant F as faultforge
    participant U as Upstream

    C->>F: GET /api/users
    F->>F: Match rules (path, method, headers)
    alt Rule matched & dice roll succeeds
        alt Fault type = latency
            F->>F: sleep(latency_ms)
            F->>U: Forward request
            U-->>F: Response
            F-->>C: Delayed response
        else Fault type = error
            F-->>C: HTTP 503 {"error":"injected"}
        else Fault type = abort
            F--xC: Connection dropped
        else Fault type = corrupt
            F-->>C: Garbled response body
        end
    else No rule matched
        F->>U: Forward request
        U-->>F: Response
        F-->>C: Normal response
    end
```

---

## How It Works

1. **faultforge** starts as a reverse proxy listening on a configurable port (default `:9090`)
2. Every incoming HTTP request is evaluated against rules in `faultforge.yaml` (first match wins)
3. Each matching rule has a **percentage** (probability of firing) — faultforge rolls the dice
4. If the fault fires, it applies one of four fault types: **latency**, **error**, **abort**, or **corrupt**
5. If no fault fires (or the fault is latency-only), the request is forwarded to the upstream service
6. All requests are logged with timing and rule match information

---

## Project Structure

```
faultforge/
├── cmd/
│   ├── faultforge/          # Main proxy binary
│   │   └── main.go
│   └── demo-upstream/       # Demo target server for testing
│       └── main.go
├── internal/
│   ├── config/              # YAML config parser
│   │   ├── config.go
│   │   └── config_test.go
│   └── proxy/               # Core proxy, matcher, faults, stats
│       ├── proxy.go
│       ├── matcher.go
│       ├── faults.go
│       ├── stats.go
│       └── proxy_test.go
├── faultforge.yaml          # Example config
├── Dockerfile
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

---

## Setup

### Prerequisites

- **Go 1.22+** installed ([download](https://go.dev/dl/))

### Build

```bash
git clone https://github.com/DucChau/faultforge.git
cd faultforge
go build -o faultforge ./cmd/faultforge
```

Or use the Makefile:

```bash
make build
```

---

## Usage

### 1. Start the demo upstream (optional)

```bash
go run ./cmd/demo-upstream
# Listening on :8080
```

### 2. Configure fault rules

Edit `faultforge.yaml` to point at your target service and define rules:

```yaml
upstream: http://localhost:8080

rules:
  - name: slow-api
    match:
      path: "/api/*"
    fault:
      type: latency
      latency_ms: 500
    percentage: 30
```

### 3. Start faultforge

```bash
./faultforge -config faultforge.yaml -listen :9090
```

### 4. Send requests through the proxy

```bash
# Normal request — proxied to upstream
curl http://localhost:9090/api/users

# This might be delayed by 500ms (30% chance)
curl -w "\nTotal time: %{time_total}s\n" http://localhost:9090/api/users

# POST to orders — will get 503 (per config)
curl -X POST http://localhost:9090/api/orders

# Health check — might get connection dropped (10% chance)
curl http://localhost:9090/health
```

### 5. Run tests

```bash
make test
# or
go test -v -race ./...
```

---

## Configuration Reference

### Top-level

| Field      | Type   | Required | Description                    |
|------------|--------|----------|--------------------------------|
| `upstream` | string | ✅       | URL of the target HTTP service |
| `rules`    | array  | ✅       | List of fault injection rules  |

### Rule

| Field        | Type   | Default | Description                          |
|--------------|--------|---------|--------------------------------------|
| `name`       | string | —       | Human-readable rule identifier       |
| `match`      | object | —       | Request matching criteria            |
| `fault`      | object | —       | Fault to inject                      |
| `percentage` | int    | 100     | Probability (0-100) the fault fires  |

### Match

| Field     | Type     | Description                                  |
|-----------|----------|----------------------------------------------|
| `path`    | string   | Glob pattern (e.g., `/api/*`)                |
| `methods` | []string | HTTP methods to match (empty = all)          |
| `headers` | map      | Required header key-value pairs              |

### Fault Types

| Type      | Description                              | Extra Fields           |
|-----------|------------------------------------------|------------------------|
| `latency` | Adds delay, then proxies normally        | `latency_ms`           |
| `error`   | Returns HTTP error, stops proxy          | `status_code`, `body`  |
| `abort`   | Drops TCP connection (simulates failure) | —                      |
| `corrupt` | Returns garbled response body            | `body` (source text)   |

---

## Docker

```bash
docker build -t faultforge .
docker run -p 9090:9090 -v $(pwd)/faultforge.yaml:/etc/faultforge/faultforge.yaml faultforge
```

---

## Future Improvements

- 📈 Prometheus metrics exporter
- 🔄 Hot-reload config on SIGHUP
- 🌐 gRPC fault injection support
- 📋 Web dashboard for live rule management
- 🧪 Record/replay mode for regression testing
- 🔗 Chained faults (e.g., latency + corruption)
- 📦 Homebrew formula for easy installation

---

## License

MIT — see [LICENSE](LICENSE) file.

---

*Built with ⚡ by [hellohaven.ai](https://hellohaven.ai)*