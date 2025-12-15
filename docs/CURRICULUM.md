# 📚 Complete Curriculum Overview

## Learning Path Structure

This curriculum is divided into 6 parts, progressively building from a simple monolith to a distributed microservices architecture capable of handling millions of requests.

---

## Part 1: Foundation (Chapters 1-5)
*Building the core of our monolith*

### Chapter 1: Project Setup & Go Fundamentals
**Skills:** Go modules, project structure, configuration, logging
```
📁 Files Created:
├── cmd/api/main.go
├── internal/config/config.go
├── internal/middleware/request_id.go
├── go.mod
├── Makefile
└── docker-compose.yml
```

### Chapter 2: Database Design & PostgreSQL
**Skills:** Schema design, migrations, pgx, connection pooling
```
📁 Files Created:
├── internal/database/postgres.go
├── migrations/000001_create_users_table.up.sql
├── migrations/000002_create_categories_table.up.sql
├── migrations/000003_create_products_table.up.sql
├── migrations/000004_create_addresses_table.up.sql
├── migrations/000005_create_carts_table.up.sql
└── migrations/000006_create_orders_table.up.sql
```

### Chapter 3: Building Your First REST API
**Skills:** HTTP handlers, routing, JSON, error handling
```
📁 Files Created:
├── internal/handlers/user_handler.go
├── internal/repository/user_repository.go
├── internal/services/user_service.go
├── internal/models/user.go
├── internal/models/common.go
└── internal/utils/response.go
```

### Chapter 4: User Management & Authentication
**Skills:** JWT, bcrypt, middleware, RBAC
```
📁 Files Created:
├── internal/services/auth_service.go
├── internal/middleware/auth.go
├── internal/handlers/auth_handler.go
└── internal/models/auth.go
```

### Chapter 5: Input Validation & Error Handling
**Skills:** Validation, custom rules, error codes
```
📁 Files Created:
├── internal/utils/validator.go
├── internal/errors/errors.go
└── internal/middleware/error_handler.go
```

---

## Part 2: Core Features (Chapters 6-10)
*Building the e-commerce functionality*

### Chapter 6: Product Catalog
**Skills:** CRUD, relationships, image handling
```
📁 Files Created:
├── internal/handlers/product_handler.go
├── internal/repository/product_repository.go
├── internal/services/product_service.go
└── internal/models/product.go
```

### Chapter 7: Shopping Cart
**Skills:** Session management, cart persistence
```
📁 Files Created:
├── internal/handlers/cart_handler.go
├── internal/repository/cart_repository.go
├── internal/services/cart_service.go
└── internal/models/cart.go
```

### Chapter 8: Order Processing
**Skills:** Transactions, state machines, inventory
```
📁 Files Created:
├── internal/handlers/order_handler.go
├── internal/repository/order_repository.go
├── internal/services/order_service.go
└── internal/models/order.go
```

### Chapter 9: Payment Integration
**Skills:** Stripe, webhooks, idempotency
```
📁 Files Created:
├── internal/services/payment_service.go
├── internal/handlers/payment_handler.go
├── internal/handlers/webhook_handler.go
└── internal/models/payment.go
```

### Chapter 10: Testing Strategies
**Skills:** Unit tests, integration tests, mocking
```
📁 Files Created:
├── internal/handlers/user_handler_test.go
├── internal/services/user_service_test.go
├── internal/repository/user_repository_test.go
├── tests/integration/api_test.go
└── tests/fixtures/
```

---

## Part 3: Scaling the Monolith (Chapters 11-15)
*Preparing for scale*

### Chapter 11: Caching with Redis
**Skills:** Cache patterns, invalidation, rate limiting
```
📁 Files Created:
├── internal/cache/redis.go
├── internal/cache/product_cache.go
├── internal/middleware/rate_limiter.go
└── internal/services/session_service.go
```

### Chapter 12: Database Optimization
**Skills:** Query optimization, indexing, replication
```
📁 Files Created:
├── internal/database/read_replica.go
├── migrations/000007_add_indexes.up.sql
└── docs/database-optimization.md
```

### Chapter 13: Background Jobs & Queues
**Skills:** RabbitMQ, workers, scheduling
```
📁 Files Created:
├── internal/queue/rabbitmq.go
├── internal/workers/email_worker.go
├── internal/workers/order_worker.go
└── cmd/worker/main.go
```

### Chapter 14: Search with Elasticsearch
**Skills:** Full-text search, facets, suggestions
```
📁 Files Created:
├── internal/search/elasticsearch.go
├── internal/search/product_search.go
├── internal/handlers/search_handler.go
└── scripts/index-products.go
```

### Chapter 15: API Security Hardening
**Skills:** Rate limiting, CORS, security headers
```
📁 Files Created:
├── internal/middleware/security.go
├── internal/middleware/cors.go
├── internal/middleware/rate_limit.go
└── docs/security-checklist.md
```

---

## Part 4: Modular Monolith (Chapters 16-20)
*Restructuring for microservices*

### Chapter 16: Domain-Driven Design Principles
**Skills:** Bounded contexts, aggregates, domain events
```
📁 Files Created:
├── docs/ddd-overview.md
├── internal/domain/user/
├── internal/domain/product/
├── internal/domain/order/
└── internal/domain/events/
```

### Chapter 17: Modular Architecture
**Skills:** Module boundaries, DI, feature flags
```
📁 Files Created:
├── internal/modules/user/
├── internal/modules/product/
├── internal/modules/order/
├── internal/di/wire.go
└── internal/features/flags.go
```

### Chapter 18: Event-Driven Architecture
**Skills:** Event sourcing, handlers, sagas
```
📁 Files Created:
├── internal/events/publisher.go
├── internal/events/subscriber.go
├── internal/events/handlers/
└── internal/saga/order_saga.go
```

### Chapter 19: API Gateway Pattern
**Skills:** Gateway, routing, transformation
```
📁 Files Created:
├── cmd/gateway/main.go
├── internal/gateway/router.go
├── internal/gateway/middleware/
└── internal/gateway/proxy.go
```

### Chapter 20: Monitoring & Observability
**Skills:** Prometheus, Jaeger, logging
```
📁 Files Created:
├── internal/metrics/prometheus.go
├── internal/tracing/jaeger.go
├── internal/logging/structured.go
└── docker/grafana/dashboards/
```

---

## Part 5: Microservices (Chapters 21-25)
*Breaking apart the monolith*

### Chapter 21: Service Decomposition
**Skills:** Service boundaries, gRPC, service mesh
```
📁 Files Created:
├── services/user-service/
├── services/shared/proto/
├── services/shared/pkg/
└── docker-compose.microservices.yml
```

### Chapter 22: Product Service
**Skills:** Service extraction, catalog management
```
📁 Files Created:
├── services/product-service/
│   ├── cmd/
│   ├── internal/
│   ├── proto/
│   └── Dockerfile
```

### Chapter 23: Order Service
**Skills:** Saga pattern, distributed transactions
```
📁 Files Created:
├── services/order-service/
│   ├── cmd/
│   ├── internal/
│   ├── proto/
│   └── Dockerfile
```

### Chapter 24: Payment Service
**Skills:** PCI compliance, idempotency
```
📁 Files Created:
├── services/payment-service/
│   ├── cmd/
│   ├── internal/
│   └── Dockerfile
```

### Chapter 25: Notification Service
**Skills:** Email, push notifications, templates
```
📁 Files Created:
├── services/notification-service/
│   ├── cmd/
│   ├── internal/
│   ├── templates/
│   └── Dockerfile
```

---

## Part 6: Production Ready (Chapters 26-30)
*Deploying and operating at scale*

### Chapter 26: Containerization with Docker
**Skills:** Dockerfile, multi-stage builds, compose
```
📁 Files Created:
├── Dockerfile
├── Dockerfile.dev
├── docker-compose.prod.yml
└── .dockerignore
```

### Chapter 27: Kubernetes Deployment
**Skills:** K8s resources, HPA, secrets
```
📁 Files Created:
├── deployments/kubernetes/
│   ├── namespace.yaml
│   ├── api-deployment.yaml
│   ├── api-service.yaml
│   ├── ingress.yaml
│   ├── configmap.yaml
│   ├── secrets.yaml
│   └── hpa.yaml
```

### Chapter 28: CI/CD Pipeline
**Skills:** GitHub Actions, testing, deployment
```
📁 Files Created:
├── .github/workflows/
│   ├── ci.yml
│   ├── cd.yml
│   └── release.yml
```

### Chapter 29: Performance & Load Testing
**Skills:** k6, profiling, optimization
```
📁 Files Created:
├── tests/load/
│   ├── smoke.js
│   ├── load.js
│   └── stress.js
├── docs/performance-tuning.md
└── scripts/profile.go
```

### Chapter 30: Production Operations
**Skills:** Runbooks, disaster recovery, scaling
```
📁 Files Created:
├── docs/runbooks/
│   ├── deployment.md
│   ├── incident-response.md
│   ├── scaling.md
│   └── disaster-recovery.md
├── docs/production-checklist.md
└── scripts/backup.sh
```

---

## 🎓 Skills Matrix

| Skill | Chapters |
|-------|----------|
| Go Fundamentals | 1, 3, 4 |
| Database Design | 2, 12 |
| REST APIs | 3, 15 |
| Authentication | 4 |
| Testing | 10 |
| Caching | 11 |
| Message Queues | 13 |
| Search | 14 |
| DDD | 16, 17 |
| Event-Driven | 18 |
| Microservices | 21-25 |
| Docker | 26 |
| Kubernetes | 27 |
| CI/CD | 28 |
| Performance | 29 |
| Operations | 30 |

---

## 📊 Architecture Evolution

```
Chapters 1-10: Monolith
┌─────────────────────────────────────┐
│           Go Application            │
│  ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐   │
│  │Users│ │Prods│ │Cart │ │Order│   │
│  └─────┘ └─────┘ └─────┘ └─────┘   │
│              │                      │
│         PostgreSQL                  │
└─────────────────────────────────────┘

Chapters 11-15: Scaled Monolith
┌─────────────────────────────────────┐
│        Load Balancer                │
│              │                      │
│  ┌───────────┼───────────┐          │
│  │           │           │          │
│  ▼           ▼           ▼          │
│ ┌───┐      ┌───┐      ┌───┐        │
│ │App│      │App│      │App│        │
│ └───┘      └───┘      └───┘        │
│     │          │          │         │
│     └────┬─────┴──────┬───┘         │
│          │            │             │
│     PostgreSQL     Redis            │
└─────────────────────────────────────┘

Chapters 16-20: Modular Monolith
┌─────────────────────────────────────┐
│ ┌─────────────────────────────────┐ │
│ │        API Gateway              │ │
│ └─────────────────────────────────┘ │
│              │                      │
│ ┌────────────┼────────────┐         │
│ │    Modular Monolith     │         │
│ │ ┌──────┐ ┌──────┐ ┌────┐│         │
│ │ │User  │ │Product│ │Ord ││         │
│ │ │Module│ │Module │ │Mod ││         │
│ │ └──────┘ └──────┘ └────┘│         │
│ └────────────┬────────────┘         │
│              │                      │
│  PostgreSQL  Redis  RabbitMQ  ES    │
└─────────────────────────────────────┘

Chapters 21-30: Microservices
┌─────────────────────────────────────┐
│         API Gateway / Kong          │
│              │                      │
│  ┌───────────┼───────────┐          │
│  │           │           │          │
│  ▼           ▼           ▼          │
│┌────┐    ┌─────┐    ┌──────┐        │
││User│    │Prod │    │Order │        │
││Svc │    │Svc  │    │Svc   │        │
│└──┬─┘    └──┬──┘    └──┬───┘        │
│   │         │          │            │
│   ▼         ▼          ▼            │
│┌────┐   ┌─────┐   ┌──────┐          │
││ DB │   │ DB  │   │  DB  │          │
│└────┘   └─────┘   └──────┘          │
│                                     │
│    Kafka / RabbitMQ (Events)        │
│    Redis (Cache/Sessions)           │
│    Elasticsearch (Search)           │
└─────────────────────────────────────┘
```

---

## 🚀 Getting Started

```bash
# Clone and start with Chapter 1
git clone https://github.com/yourusername/go-ecommerce.git
cd go-ecommerce
git checkout chapter-01-project-setup

# Follow along with the documentation
open docs/chapters/chapter-01.md
```

Happy Learning! 🎉

