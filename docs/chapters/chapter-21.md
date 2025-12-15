# Chapter 21: Service Decomposition

## Learning Objectives

By the end of this chapter, you will:
- Understand the principles of service decomposition
- Learn to define service boundaries using Protocol Buffers
- Implement gRPC services for inter-service communication
- Build a service registry for discovery
- Apply common gRPC patterns and interceptors

## Introduction to Service Decomposition

As our e-commerce application grows, we need to transition from a monolith to microservices. This chapter introduces the patterns and tools needed for this transition.

### Why Decompose?

1. **Independent Deployment** - Services can be deployed independently
2. **Team Autonomy** - Teams can own individual services
3. **Technology Flexibility** - Each service can use appropriate tech
4. **Scalability** - Services can scale independently
5. **Fault Isolation** - Failures are contained to individual services

## Defining Service Boundaries

### Our Service Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        API Gateway                              │
└─────────────────────────────────────────────────────────────────┘
                │                    │                    │
        ┌───────┴───────┐    ┌───────┴───────┐    ┌───────┴───────┐
        │  User Service │    │Product Service│    │ Order Service │
        └───────────────┘    └───────────────┘    └───────────────┘
                │                    │                    │
        ┌───────┴───────┐    ┌───────┴───────┐    ┌───────┴───────┐
        │Payment Service│    │Notif. Service │    │   Inventory   │
        └───────────────┘    └───────────────┘    └───────────────┘
```

### Service Responsibilities

| Service | Responsibilities |
|---------|-----------------|
| User Service | Authentication, user profiles, addresses |
| Product Service | Catalog, categories, inventory |
| Order Service | Order processing, cart, checkout |
| Payment Service | Payment processing, refunds |
| Notification Service | Email, SMS, push notifications |

## Protocol Buffers

Protocol Buffers (protobuf) define our service contracts.

### User Service Definition

```protobuf
syntax = "proto3";
package user;

service UserService {
  rpc GetUser(GetUserRequest) returns (GetUserResponse);
  rpc CreateUser(CreateUserRequest) returns (CreateUserResponse);
  rpc UpdateUser(UpdateUserRequest) returns (UpdateUserResponse);
  rpc ValidateCredentials(ValidateCredentialsRequest) returns (ValidateCredentialsResponse);
}

message User {
  string id = 1;
  string email = 2;
  string first_name = 3;
  string last_name = 4;
  string role = 5;
  google.protobuf.Timestamp created_at = 6;
}
```

### Generating Go Code

```bash
# Install protoc compiler and Go plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate Go code
protoc --go_out=. --go-grpc_out=. services/shared/proto/*.proto
```

## gRPC Server Implementation

### Server Setup

```go
package grpc

import (
    "google.golang.org/grpc"
    "google.golang.org/grpc/health"
    "google.golang.org/grpc/reflection"
)

type Server struct {
    config       *ServerConfig
    server       *grpc.Server
    healthServer *health.Server
}

func NewServer(config *ServerConfig, interceptors ...grpc.UnaryServerInterceptor) *Server {
    opts := []grpc.ServerOption{
        grpc.MaxRecvMsgSize(config.MaxRecvMsgSize),
        grpc.ChainUnaryInterceptor(interceptors...),
    }

    server := grpc.NewServer(opts...)
    
    // Enable reflection for debugging
    reflection.Register(server)
    
    return &Server{
        config: config,
        server: server,
    }
}
```

## gRPC Interceptors

Interceptors provide cross-cutting concerns for gRPC services.

### Logging Interceptor

```go
func LoggingInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
    return func(
        ctx context.Context,
        req interface{},
        info *grpc.UnaryServerInfo,
        handler grpc.UnaryHandler,
    ) (interface{}, error) {
        start := time.Now()
        
        resp, err := handler(ctx, req)
        
        duration := time.Since(start)
        logger.Info("gRPC request",
            "method", info.FullMethod,
            "duration_ms", duration.Milliseconds(),
            "error", err,
        )
        
        return resp, err
    }
}
```

### Authentication Interceptor

```go
func AuthInterceptor(validator AuthValidator, publicMethods map[string]bool) grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        if publicMethods[info.FullMethod] {
            return handler(ctx, req)
        }

        md, ok := metadata.FromIncomingContext(ctx)
        if !ok {
            return nil, status.Error(codes.Unauthenticated, "missing metadata")
        }

        token := extractToken(md)
        userID, err := validator.ValidateToken(ctx, token)
        if err != nil {
            return nil, status.Error(codes.Unauthenticated, "invalid token")
        }

        ctx = context.WithValue(ctx, UserIDKey, userID)
        return handler(ctx, req)
    }
}
```

## Service Discovery

### Service Registry

```go
type ServiceInfo struct {
    ID       string
    Name     string
    Address  string
    Port     int
    Health   HealthStatus
}

type Registry interface {
    Register(ctx context.Context, info *ServiceInfo) error
    Deregister(ctx context.Context, serviceID string) error
    Discover(ctx context.Context, serviceName string) ([]*ServiceInfo, error)
    Watch(ctx context.Context, serviceName string) (<-chan []*ServiceInfo, error)
}
```

### Load Balancing

```go
type RoundRobinBalancer struct {
    mu      sync.Mutex
    current map[string]int
}

func (b *RoundRobinBalancer) Select(services []*ServiceInfo) *ServiceInfo {
    if len(services) == 0 {
        return nil
    }

    b.mu.Lock()
    defer b.mu.Unlock()

    name := services[0].Name
    idx := b.current[name]
    b.current[name] = (idx + 1) % len(services)

    return services[idx%len(services)]
}
```

## Service Communication Patterns

### Synchronous (gRPC)

Best for:
- Real-time data needs
- Request-response patterns
- Low latency requirements

```go
// Direct gRPC call
resp, err := userClient.GetUser(ctx, &pb.GetUserRequest{Id: userID})
```

### Asynchronous (Events)

Best for:
- Eventual consistency
- Fire-and-forget operations
- Decoupled services

```go
// Publish event for async processing
eventBus.Publish(ctx, &OrderCreatedEvent{OrderID: order.ID})
```

## Project Structure

```
services/
├── shared/
│   ├── proto/               # Protocol Buffer definitions
│   │   ├── user.proto
│   │   ├── product.proto
│   │   ├── order.proto
│   │   ├── payment.proto
│   │   └── notification.proto
│   ├── grpc/                # Shared gRPC utilities
│   │   ├── server.go
│   │   └── interceptors.go
│   └── service/
│       └── registry.go      # Service discovery
├── user/                    # User microservice
├── product/                 # Product microservice
├── order/                   # Order microservice
├── payment/                 # Payment microservice
└── notification/            # Notification microservice
```

## Best Practices

### 1. API Versioning

```protobuf
package user.v1;

service UserServiceV1 {
  // v1 methods
}

package user.v2;

service UserServiceV2 {
  // v2 methods with breaking changes
}
```

### 2. Error Handling

```go
import "google.golang.org/grpc/status"

// Return proper gRPC status codes
if user == nil {
    return nil, status.Error(codes.NotFound, "user not found")
}

if err := validate(req); err != nil {
    return nil, status.Error(codes.InvalidArgument, err.Error())
}
```

### 3. Graceful Shutdown

```go
func (s *Server) Stop() {
    s.logger.Info("Stopping gRPC server")
    
    // Mark service as not serving
    s.healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING)
    
    // Give load balancers time to notice
    time.Sleep(5 * time.Second)
    
    // Gracefully stop
    s.server.GracefulStop()
}
```

## Exercises

1. **Define a new service**: Create protocol buffer definitions for an Inventory service
2. **Implement an interceptor**: Create a rate limiting interceptor
3. **Service discovery**: Implement a Consul-based service registry
4. **Load balancing**: Implement weighted round-robin load balancing

## Summary

In this chapter, we learned:
- How to decompose a monolith into microservices
- Defining service contracts with Protocol Buffers
- Building gRPC servers with common interceptors
- Implementing service discovery and load balancing
- Communication patterns between services

## Next Steps

In Chapter 22, we'll build out the Product Service as our first standalone microservice.

