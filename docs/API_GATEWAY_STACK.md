# 🚀 API Gateway Stack - Final List

## Core
• Go (Golang)

## HTTP & Routing
• net/http
• github.com/go-chi/chi/v5

## Reverse Proxy
• net/http/httputil (ReverseProxy)

## WebSocket
• github.com/gorilla/websocket

## Service Discovery
• Consul
• github.com/hashicorp/consul/api

## Load Balancing
• Custom implementation (Round Robin / Least Connection)

## Authentication
• github.com/golang-jwt/jwt/v5

## Rate Limiting
• Redis
• github.com/redis/go-redis/v9

## Circuit Breaker
• github.com/sony/gobreaker

## Logging
• go.uber.org/zap

## Metrics
• Prometheus
• github.com/prometheus/client_golang/prometheus
• github.com/prometheus/client_golang/prometheus/promhttp

## Tracing
• OpenTelemetry
• go.opentelemetry.io/otel
• go.opentelemetry.io/otel/trace
• go.opentelemetry.io/otel/exporters/jaeger

## Configuration
• github.com/spf13/viper

## Utilities
• github.com/go-chi/cors
• github.com/google/uuid

---

## 📦 Installation Commands

```bash
# Core routing
go get github.com/go-chi/chi/v5

# WebSocket
go get github.com/gorilla/websocket

# Service Discovery
go get github.com/hashicorp/consul/api

# Authentication
go get github.com/golang-jwt/jwt/v5

# Redis
go get github.com/redis/go-redis/v9

# Circuit Breaker
go get github.com/sony/gobreaker

# Logging
go get go.uber.org/zap

# Prometheus
go get github.com/prometheus/client_golang/prometheus
go get github.com/prometheus/client_golang/prometheus/promhttp

# OpenTelemetry
go get go.opentelemetry.io/otel
go get go.opentelemetry.io/otel/trace
go get go.opentelemetry.io/otel/exporters/jaeger

# Configuration
go get github.com/spf13/viper

# Utilities
go get github.com/go-chi/cors
go get github.com/google/uuid
```

---

## 🎯 Purpose

This stack is designed for:
- **Scalable microservices** (multiple instances, high traffic)
- **Distributed deployments** (dynamic service discovery)
- **High availability** (circuit breaker, load balancing)
- **Observability** (logging, metrics, tracing)
- **Security** (JWT authentication, rate limiting)
