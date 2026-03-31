# API Gateway

Go-based API gateway for routing HTTP traffic to backend services, with service discovery, load balancing, resilience, and observability. The intended technology stack and dependency list are documented in **[docs/API_GATEWAY_STACK.md](docs/API_GATEWAY_STACK.md)**.

## Stack (summary)

| Area | Choices |
|------|---------|
| Runtime | Go |
| HTTP / routing | `net/http`, [chi](https://github.com/go-chi/chi) |
| Reverse proxy | `net/http/httputil.ReverseProxy` |
| WebSockets | [gorilla/websocket](https://github.com/gorilla/websocket) |
| Service discovery | Consul, [hashicorp/consul/api](https://github.com/hashicorp/consul) |
| Load balancing | Custom (round robin, least connection) |
| Auth | [golang-jwt/jwt](https://github.com/golang-jwt/jwt) |
| Rate limiting | Redis, [go-redis](https://github.com/redis/go-redis) |
| Circuit breaker | [sony/gobreaker](https://github.com/sony/gobreaker) |
| Logging | [zap](https://github.com/uber-go/zap) |
| Metrics | Prometheus client, `promhttp` |
| Tracing | OpenTelemetry (including Jaeger exporter) |
| Config | [viper](https://github.com/spf13/viper) |
| Utilities | chi CORS, Google UUID |

See the stack doc for installation `go get` lines and design goals (scale, HA, observability, security).

## Repository layout

```
api-gateway/
├── api/
│   └── routes/          # HTTP route registration
├── cmd/
│   └── gateway/         # Application entrypoint (main)
├── deployments/
│   ├── docker/          # Container image
│   └── kubernetes/      # ConfigMap, Deployment, Service
├── docs/
│   └── API_GATEWAY_STACK.md
├── internal/            # Private application code
│   ├── config/          # Viper config + defaults
│   ├── handlers/        # Health, metrics, proxy, websocket
│   ├── middleware/      # Auth, CORS, logging, rate limit, recovery, tracing
│   ├── models/          # Request / service models
│   ├── services/
│   │   ├── cache/       # Redis
│   │   ├── circuitbreaker/
│   │   ├── discovery/   # Consul
│   │   └── loadbalancer/
│   └── utils/
├── pkg/
│   └── telemetry/       # Shared logger, metrics, tracer
├── scripts/             # build, migrate, run helpers
├── docker-compose.yml
├── Makefile
├── .env.example
├── go.mod
└── go.sum
```

## Configuration

- Default/example settings: `internal/config/config.yaml`
- Environment template: `.env.example`

## Run and deploy

- **Local scripts**: `scripts/build.sh`, `scripts/run.sh`, `scripts/migrate.sh`
- **Make**: see targets in `Makefile`
- **Docker**: `deployments/docker/Dockerfile` and root `docker-compose.yml`
- **Kubernetes**: manifests under `deployments/kubernetes/`

Adjust commands once `go.mod` and the application entrypoint are populated with module path and implementation.

## Documentation

- [API_GATEWAY_STACK.md](docs/API_GATEWAY_STACK.md) — full stack list, `go get` commands, and purpose
