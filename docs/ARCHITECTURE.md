# System Architecture

## Go E-Commerce Platform - Final Architecture

---

## High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                                   CLIENTS                                            │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐            │
│  │   Web App    │  │  Mobile App  │  │   Admin UI   │  │  Third-Party │            │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘            │
└─────────┼──────────────────┼──────────────────┼──────────────────┼──────────────────┘
          │                  │                  │                  │
          └──────────────────┴────────┬─────────┴──────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                              INGRESS / API GATEWAY                                   │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                         Nginx Ingress Controller                             │   │
│  │  • TLS Termination     • Rate Limiting      • Load Balancing                │   │
│  │  • Request Routing     • CORS               • Security Headers              │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                              APPLICATION LAYER                                       │
│                                                                                     │
│  ┌───────────────────────────────────────────────────────────────────────────────┐ │
│  │                            API Gateway Service                                 │ │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐            │ │
│  │  │   Auth      │ │   Users     │ │  Products   │ │   Search    │            │ │
│  │  │  Middleware │ │  Handler    │ │  Handler    │ │  Handler    │            │ │
│  │  └─────────────┘ └─────────────┘ └─────────────┘ └─────────────┘            │ │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐            │ │
│  │  │   Cart      │ │   Orders    │ │  Payments   │ │  Webhooks   │            │ │
│  │  │  Handler    │ │  Handler    │ │  Handler    │ │  Handler    │            │ │
│  │  └─────────────┘ └─────────────┘ └─────────────┘ └─────────────┘            │ │
│  └───────────────────────────────────────────────────────────────────────────────┘ │
│                                      │                                              │
│                    ┌─────────────────┼─────────────────┐                           │
│                    │                 │                 │                           │
│                    ▼                 ▼                 ▼                           │
│  ┌─────────────────────┐ ┌─────────────────────┐ ┌─────────────────────┐         │
│  │   Product Service   │ │    Order Service    │ │   Payment Service   │         │
│  │   (gRPC + HTTP)     │ │   (gRPC + HTTP)     │ │   (gRPC + HTTP)     │         │
│  │                     │ │                     │ │                     │         │
│  │  • Product CRUD     │ │  • Order Processing │ │  • Stripe Integration│        │
│  │  • Inventory        │ │  • Saga Orchestrator│ │  • Refunds          │         │
│  │  • Categories       │ │  • Status Tracking  │ │  • Webhooks         │         │
│  └──────────┬──────────┘ └──────────┬──────────┘ └──────────┬──────────┘         │
│             │                       │                       │                     │
│             └───────────────────────┼───────────────────────┘                     │
│                                     │                                              │
│                                     ▼                                              │
│  ┌─────────────────────────────────────────────────────────────────────────────┐  │
│  │                        Notification Service                                  │  │
│  │  • Email (SendGrid)    • SMS (Twilio)    • Push Notifications               │  │
│  │  • Template Engine     • User Preferences    • Deduplication                │  │
│  └─────────────────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                              DATA LAYER                                              │
│                                                                                     │
│  ┌─────────────────────┐  ┌─────────────────────┐  ┌─────────────────────┐        │
│  │     PostgreSQL      │  │       Redis         │  │   Elasticsearch     │        │
│  │                     │  │                     │  │                     │        │
│  │  • Users            │  │  • Sessions         │  │  • Product Search   │        │
│  │  • Products         │  │  • Cache            │  │  • Full-text Search │        │
│  │  • Orders           │  │  • Rate Limiting    │  │  • Aggregations     │        │
│  │  • Payments         │  │  • Feature Flags    │  │  • Analytics        │        │
│  │  • Audit Logs       │  │  • Pub/Sub          │  │                     │        │
│  └─────────────────────┘  └─────────────────────┘  └─────────────────────┘        │
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐  │
│  │                           RabbitMQ                                           │  │
│  │  • Order Events    • Payment Events    • Notification Queue    • DLQ        │  │
│  └─────────────────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                           OBSERVABILITY LAYER                                        │
│                                                                                     │
│  ┌─────────────────────┐  ┌─────────────────────┐  ┌─────────────────────┐        │
│  │     Prometheus      │  │       Grafana       │  │       Jaeger        │        │
│  │                     │  │                     │  │                     │        │
│  │  • Metrics Scraping │  │  • Dashboards       │  │  • Distributed      │        │
│  │  • Alert Rules      │  │  • Alerting UI      │  │    Tracing          │        │
│  │  • Service Discovery│  │  • Visualization    │  │  • Span Analysis    │        │
│  └─────────────────────┘  └─────────────────────┘  └─────────────────────┘        │
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐  │
│  │                          Alertmanager                                        │  │
│  │  • Alert Routing    • PagerDuty    • Slack    • Email                       │  │
│  └─────────────────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Technology Stack

### Core Technologies
| Component | Technology | Purpose |
|-----------|------------|---------|
| Language | Go 1.21+ | Application development |
| Framework | chi router | HTTP routing |
| Database | PostgreSQL 15 | Primary data store |
| Cache | Redis 7 | Caching, sessions |
| Search | Elasticsearch 8 | Full-text search |
| Queue | RabbitMQ | Async messaging |

### Infrastructure
| Component | Technology | Purpose |
|-----------|------------|---------|
| Container | Docker | Application packaging |
| Orchestration | Kubernetes | Container orchestration |
| Ingress | Nginx | Load balancing, TLS |
| CI/CD | GitHub Actions | Automated pipelines |

### Observability
| Component | Technology | Purpose |
|-----------|------------|---------|
| Metrics | Prometheus | Time-series metrics |
| Visualization | Grafana | Dashboards |
| Tracing | Jaeger | Distributed tracing |
| Logging | Zap | Structured logging |

### External Services
| Service | Provider | Purpose |
|---------|----------|---------|
| Payments | Stripe | Payment processing |
| Email | SendGrid | Transactional email |
| SMS | Twilio | SMS notifications |

---

## Data Flow

### Order Processing Flow
```
┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
│  User   │────▶│   API   │────▶│  Order  │────▶│ Payment │────▶│ Notify  │
│ Request │     │ Gateway │     │ Service │     │ Service │     │ Service │
└─────────┘     └─────────┘     └─────────┘     └─────────┘     └─────────┘
                    │                │                │                │
                    ▼                ▼                ▼                ▼
               ┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
               │Validate │     │  Create │     │  Charge │     │  Send   │
               │  JWT    │     │  Order  │     │  Card   │     │  Email  │
               └─────────┘     └─────────┘     └─────────┘     └─────────┘
                                    │                │
                                    ▼                ▼
                              ┌─────────┐     ┌─────────┐
                              │Postgres │     │ Stripe  │
                              └─────────┘     └─────────┘
```

### Event-Driven Architecture
```
┌─────────────┐                    ┌─────────────┐
│   Service   │ ──publish──▶      │  RabbitMQ   │
│   (Order)   │                    │   Exchange  │
└─────────────┘                    └──────┬──────┘
                                          │
                    ┌─────────────────────┼─────────────────────┐
                    │                     │                     │
                    ▼                     ▼                     ▼
              ┌──────────┐          ┌──────────┐          ┌──────────┐
              │ Payment  │          │Inventory │          │  Notify  │
              │  Queue   │          │  Queue   │          │  Queue   │
              └────┬─────┘          └────┬─────┘          └────┬─────┘
                   │                     │                     │
                   ▼                     ▼                     ▼
              ┌──────────┐          ┌──────────┐          ┌──────────┐
              │ Payment  │          │ Product  │          │  Notify  │
              │ Service  │          │ Service  │          │ Service  │
              └──────────┘          └──────────┘          └──────────┘
```

---

## Security Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                          Security Layers                                 │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │ Network Layer                                                    │   │
│  │  • TLS 1.3 encryption    • Network policies    • Ingress rules  │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                         │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │ Application Layer                                                │   │
│  │  • JWT authentication    • RBAC authorization    • Rate limiting│   │
│  │  • Input validation      • Output encoding       • CORS         │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                         │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │ Data Layer                                                       │   │
│  │  • Encryption at rest    • Parameterized queries  • PII masking │   │
│  │  • Secret management     • Audit logging          • Backups     │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                         │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │ Infrastructure Layer                                             │   │
│  │  • Non-root containers   • Read-only filesystem   • RBAC        │   │
│  │  • Resource limits       • Pod security policies  • Scanning    │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## Deployment Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        Kubernetes Cluster                                │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  Namespace: ecommerce                                                   │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │ Deployments (Stateless)                                          │   │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐   │   │
│  │  │   API   │ │ Product │ │  Order  │ │ Payment │ │ Notify  │   │   │
│  │  │ (3 pods)│ │ (2 pods)│ │ (2 pods)│ │ (2 pods)│ │ (2 pods)│   │   │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘ └─────────┘   │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                         │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │ StatefulSets (Stateful)                                          │   │
│  │  ┌─────────────────┐  ┌─────────────────┐                       │   │
│  │  │   PostgreSQL    │  │      Redis      │                       │   │
│  │  │   (1 primary)   │  │   (1 primary)   │                       │   │
│  │  │   + PVC 10Gi    │  │   + PVC 2Gi     │                       │   │
│  │  └─────────────────┘  └─────────────────┘                       │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                         │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │ Horizontal Pod Autoscalers                                       │   │
│  │  • API: 2-10 pods (CPU 70%, Memory 80%)                         │   │
│  │  • Services: 2-6 pods each                                       │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                         │
│  Namespace: monitoring                                                  │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │  Prometheus    Grafana    Alertmanager    Jaeger                │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## API Endpoints Summary

### Public Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/auth/register | User registration |
| POST | /api/v1/auth/login | User login |
| GET | /api/v1/products | List products |
| GET | /api/v1/products/{id} | Get product |
| GET | /api/v1/products/search | Search products |

### Authenticated Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/users/me | Get current user |
| GET/POST | /api/v1/cart | Cart operations |
| POST | /api/v1/orders | Create order |
| GET | /api/v1/orders | List user orders |

### Admin Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/admin/products | Create product |
| PUT | /api/v1/admin/products/{id} | Update product |
| GET | /api/v1/admin/orders | List all orders |

### Internal/System Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/health | Health check |
| GET | /metrics | Prometheus metrics |
| POST | /webhooks/stripe | Stripe webhooks |

---

## Performance Characteristics

| Metric | Target | Notes |
|--------|--------|-------|
| P50 Latency | < 50ms | API response time |
| P95 Latency | < 200ms | API response time |
| P99 Latency | < 500ms | API response time |
| Throughput | 1000+ RPS | Per API instance |
| Availability | 99.9% | Monthly uptime |
| Error Rate | < 0.1% | 5xx responses |

