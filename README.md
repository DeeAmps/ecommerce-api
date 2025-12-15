# 🛒 Building a Scalable E-Commerce Platform with Go

> **From Monolith to Microservices: A 30-Chapter Journey**

Welcome to this comprehensive guide on building a production-ready, scalable e-commerce application using Go and PostgreSQL. This tutorial is designed for **junior developers** who want to learn how to build systems that can handle millions of requests.

## 🎯 What You'll Build

By the end of this course, you'll have built:
- A fully functional e-commerce API
- User authentication & authorization system
- Product catalog with search capabilities
- Shopping cart and checkout flow
- Order management system
- Payment processing integration
- Real-time notifications
- Admin dashboard API
- A distributed microservices architecture

## 🏗️ Architecture Evolution

```
Chapter 1-10:   Monolith (Single Application)
Chapter 11-20:  Modular Monolith (Prepared for splitting)
Chapter 21-30:  Microservices (Distributed System)
```

## 📚 Technology Stack

| Category | Technology |
|----------|------------|
| Language | Go 1.21+ |
| Database | PostgreSQL 15+ |
| Cache | Redis |
| Message Queue | RabbitMQ / Kafka |
| Search | Elasticsearch |
| API Gateway | Kong / Custom |
| Container | Docker |
| Orchestration | Kubernetes |
| Monitoring | Prometheus + Grafana |
| Tracing | Jaeger |
| CI/CD | GitHub Actions |

---

## 📖 Chapter Overview

### **Part 1: Foundation (Chapters 1-5)**
*Building the core of our monolith*

#### Chapter 1: Project Setup & Go Fundamentals
- Setting up the development environment
- Go modules and dependency management
- Project structure best practices
- Configuration management with Viper
- Logging with zerolog
- **Branch:** `chapter-01-project-setup`

#### Chapter 2: Database Design & PostgreSQL
- E-commerce database schema design
- PostgreSQL setup with Docker
- Database migrations with golang-migrate
- Connection pooling with pgx
- Understanding indexes and constraints
- **Branch:** `chapter-02-database-design`

#### Chapter 3: Building Your First REST API
- HTTP server with Chi router
- RESTful API design principles
- Request/Response handling
- JSON serialization
- Error handling patterns
- **Branch:** `chapter-03-rest-api-basics`

#### Chapter 4: User Management & Authentication
- User registration and login
- Password hashing with bcrypt
- JWT authentication
- Refresh token rotation
- Middleware for authentication
- **Branch:** `chapter-04-authentication`

#### Chapter 5: Input Validation & Error Handling
- Request validation with go-playground/validator
- Custom validation rules
- Structured error responses
- Error codes and messages
- Request ID tracking
- **Branch:** `chapter-05-validation-errors`

---

### **Part 2: Core Features (Chapters 6-10)**
*Building the e-commerce functionality*

#### Chapter 6: Product Catalog
- Product CRUD operations
- Categories and subcategories
- Product variants (size, color, etc.)
- Image handling strategies
- Pagination and filtering
- **Branch:** `chapter-06-product-catalog`

#### Chapter 7: Shopping Cart
- Cart management (add, update, remove)
- Session-based vs user-based carts
- Cart persistence strategies
- Price calculations
- Stock validation
- **Branch:** `chapter-07-shopping-cart`

#### Chapter 8: Order Processing
- Checkout flow
- Order creation and management
- Order status workflow
- Inventory management
- Transaction handling
- **Branch:** `chapter-08-order-processing`

#### Chapter 9: Payment Integration
- Payment gateway integration (Stripe)
- Handling payment webhooks
- Idempotency for payments
- Refund processing
- Payment security best practices
- **Branch:** `chapter-09-payment-integration`

#### Chapter 10: Testing Strategies
- Unit testing in Go
- Integration testing with testcontainers
- API testing
- Mocking and test doubles
- Test coverage and benchmarks
- **Branch:** `chapter-10-testing`

---

### **Part 3: Scaling the Monolith (Chapters 11-15)**
*Preparing for scale*

#### Chapter 11: Caching with Redis
- Redis setup and configuration
- Cache-aside pattern
- Cache invalidation strategies
- Session storage
- Rate limiting with Redis
- **Branch:** `chapter-11-redis-caching`

#### Chapter 12: Database Optimization
- Query optimization techniques
- Index strategies
- Connection pool tuning
- Read replicas
- Database partitioning basics
- **Branch:** `chapter-12-database-optimization`

#### Chapter 13: Background Jobs & Queues
- Message queues with RabbitMQ
- Worker pools in Go
- Job scheduling
- Retry mechanisms
- Dead letter queues
- **Branch:** `chapter-13-background-jobs`

#### Chapter 14: Search with Elasticsearch
- Elasticsearch setup
- Product search implementation
- Faceted search
- Search suggestions
- Relevance tuning
- **Branch:** `chapter-14-elasticsearch`

#### Chapter 15: API Security Hardening
- Rate limiting
- CORS configuration
- Security headers
- SQL injection prevention
- Input sanitization
- API versioning
- **Branch:** `chapter-15-api-security`

---

### **Part 4: Modular Monolith (Chapters 16-20)**
*Restructuring for microservices*

#### Chapter 16: Domain-Driven Design Principles
- Bounded contexts
- Aggregates and entities
- Value objects
- Domain events
- Ubiquitous language
- **Branch:** `chapter-16-ddd-principles`

#### Chapter 17: Modular Architecture
- Module boundaries
- Internal vs external APIs
- Dependency injection with Wire
- Module communication patterns
- Feature flags
- **Branch:** `chapter-17-modular-architecture`

#### Chapter 18: Event-Driven Architecture
- Event sourcing basics
- Publishing domain events
- Event handlers
- Eventual consistency
- Saga pattern introduction
- **Branch:** `chapter-18-event-driven`

#### Chapter 19: API Gateway Pattern
- Gateway responsibilities
- Request routing
- Authentication at the gateway
- Rate limiting
- Request/Response transformation
- **Branch:** `chapter-19-api-gateway`

#### Chapter 20: Monitoring & Observability
- Structured logging
- Metrics with Prometheus
- Distributed tracing with Jaeger
- Health checks
- Alerting basics
- **Branch:** `chapter-20-observability`

---

### **Part 5: Microservices (Chapters 21-25)**
*Breaking apart the monolith*

#### Chapter 21: Service Decomposition
- Identifying service boundaries
- User Service extraction
- Database per service
- Service communication patterns
- gRPC for internal communication
- **Branch:** `chapter-21-service-decomposition`

#### Chapter 22: Product Service
- Extracting product functionality
- Product service API
- Catalog management
- Inventory sync
- Service-to-service auth
- **Branch:** `chapter-22-product-service`

#### Chapter 23: Order Service
- Order service extraction
- Saga pattern for orders
- Compensating transactions
- Order event streaming
- Cross-service queries
- **Branch:** `chapter-23-order-service`

#### Chapter 24: Payment Service
- Payment service extraction
- PCI compliance considerations
- Webhook handling
- Payment state machine
- Retry and idempotency
- **Branch:** `chapter-24-payment-service`

#### Chapter 25: Notification Service
- Email notifications
- Push notifications
- SMS integration
- Notification templates
- Delivery tracking
- **Branch:** `chapter-25-notification-service`

---

### **Part 6: Production Ready (Chapters 26-30)**
*Deploying and operating at scale*

#### Chapter 26: Containerization with Docker
- Dockerfile best practices
- Multi-stage builds
- Docker Compose for development
- Container security
- Image optimization
- **Branch:** `chapter-26-docker`

#### Chapter 27: Kubernetes Deployment
- Kubernetes basics
- Deployment manifests
- Services and Ingress
- ConfigMaps and Secrets
- Horizontal Pod Autoscaling
- **Branch:** `chapter-27-kubernetes`

#### Chapter 28: CI/CD Pipeline
- GitHub Actions setup
- Automated testing
- Container registry
- Deployment strategies
- Rollback procedures
- **Branch:** `chapter-28-cicd`

#### Chapter 29: Performance & Load Testing
- Load testing with k6
- Performance profiling
- Identifying bottlenecks
- Optimization techniques
- Capacity planning
- **Branch:** `chapter-29-performance`

#### Chapter 30: Production Operations
- Production checklist
- Disaster recovery
- Scaling strategies
- Cost optimization
- Future improvements
- **Branch:** `chapter-30-production`

---

## 🚀 Getting Started

### Prerequisites

```bash
# Required software
- Go 1.21+
- Docker & Docker Compose
- PostgreSQL 15+ (or use Docker)
- Git
- Make (optional but recommended)
```

### Quick Start

```bash
# Clone the repository
git clone https://github.com/yourusername/go-ecommerce.git
cd go-ecommerce

# Start with Chapter 1
git checkout chapter-01-project-setup

# Copy environment file
cp .env.example .env

# Start dependencies
docker-compose up -d

# Run the application
go run cmd/api/main.go
```

### Branch Navigation

Each chapter has its own branch. To follow along:

```bash
# List all chapters
git branch -a | grep chapter

# Switch to a specific chapter
git checkout chapter-01-project-setup

# See changes from previous chapter
git diff chapter-01-project-setup chapter-02-database-design
```

---

## 📁 Project Structure

```
go-ecommerce/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/                  # Configuration management
│   ├── database/                # Database connection & migrations
│   ├── handlers/                # HTTP handlers
│   ├── middleware/              # HTTP middleware
│   ├── models/                  # Data models
│   ├── repository/              # Data access layer
│   ├── services/                # Business logic
│   └── utils/                   # Utility functions
├── pkg/                         # Public packages
├── migrations/                  # Database migrations
├── scripts/                     # Build and utility scripts
├── docs/                        # Documentation
│   └── chapters/                # Chapter-specific docs
├── docker/                      # Docker configurations
├── deployments/                 # Kubernetes manifests
├── .github/                     # GitHub Actions
├── docker-compose.yml
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

---

## 🤝 Contributing

This is an educational resource. If you find errors or want to improve explanations:

1. Fork the repository
2. Create a feature branch
3. Submit a pull request

---

## 📄 License

MIT License - Feel free to use this for learning and teaching.

---

## 🙏 Acknowledgments

Built with ❤️ for the Go community and aspiring backend developers everywhere.

---

**Ready to start? Head to [Chapter 1: Project Setup](docs/chapters/chapter-01.md)!**

