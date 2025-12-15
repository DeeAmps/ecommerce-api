# Chapter 29: Production Monitoring

## Learning Objectives

By the end of this chapter, you will:
- Implement comprehensive Prometheus metrics collection
- Create Grafana dashboards for API and business metrics
- Configure Alertmanager for intelligent alerting
- Set up SLI/SLO-based monitoring
- Implement advanced health checks
- Create alerting rules for infrastructure and applications

## Prerequisites

- Chapter 28 completed (CI/CD)
- Understanding of Prometheus metrics
- Basic knowledge of Grafana
- Kubernetes cluster running

## 29.1 Monitoring Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                      Production Monitoring Stack                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│   ┌─────────────────────────────────────────────────────────────────┐  │
│   │                        Applications                              │  │
│   │  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────┐            │  │
│   │  │   API   │  │ Product │  │  Order  │  │ Payment │            │  │
│   │  │ /metrics│  │ /metrics│  │ /metrics│  │ /metrics│            │  │
│   │  └────┬────┘  └────┬────┘  └────┬────┘  └────┬────┘            │  │
│   └───────┼────────────┼────────────┼────────────┼──────────────────┘  │
│           │            │            │            │                      │
│           └────────────┴─────┬──────┴────────────┘                      │
│                              ▼                                          │
│   ┌───────────────────────────────────────────────────────────────┐    │
│   │                      Prometheus                                │    │
│   │  • Scrape metrics every 15s                                   │    │
│   │  • Evaluate alert rules                                       │    │
│   │  • Store time-series data (15 days)                          │    │
│   └──────────────────────┬────────────────────────────────────────┘    │
│                          │                                              │
│          ┌───────────────┼───────────────┐                              │
│          ▼               ▼               ▼                              │
│   ┌────────────┐  ┌────────────┐  ┌────────────┐                       │
│   │  Grafana   │  │Alertmanager│  │  PagerDuty │                       │
│   │ Dashboards │  │   Routes   │  │   Slack    │                       │
│   └────────────┘  └────────────┘  └────────────┘                       │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

## 29.2 Directory Structure

```
deployments/monitoring/
├── prometheus/
│   ├── prometheus.yml           # Main config
│   └── rules/
│       ├── application.yml      # App alert rules
│       └── infrastructure.yml   # Infra alert rules
├── grafana/
│   ├── dashboards/
│   │   ├── api-overview.json    # API dashboard
│   │   └── business-metrics.json # Business dashboard
│   └── provisioning/
│       └── dashboards/
│           └── dashboards.yml   # Dashboard provisioning
└── alertmanager/
    ├── alertmanager.yml         # Main config
    └── templates/
        ├── slack.tmpl           # Slack templates
        └── pagerduty.tmpl       # PagerDuty templates
```

## 29.3 Prometheus Configuration

### Main Configuration

```yaml
# deployments/monitoring/prometheus/prometheus.yml
global:
  scrape_interval: 15s
  evaluation_interval: 15s
  external_labels:
    cluster: 'ecommerce-production'

alerting:
  alertmanagers:
    - static_configs:
        - targets: ['alertmanager:9093']

rule_files:
  - /etc/prometheus/rules/*.yml

scrape_configs:
  - job_name: 'api-gateway'
    kubernetes_sd_configs:
      - role: pod
        namespaces:
          names: ['ecommerce']
    relabel_configs:
      - source_labels: [__meta_kubernetes_pod_label_app_kubernetes_io_name]
        regex: api
        action: keep
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_scrape]
        regex: "true"
        action: keep
```

## 29.4 Application Alert Rules

### API Availability Alerts

```yaml
# deployments/monitoring/prometheus/rules/application.yml
groups:
  - name: api_availability
    interval: 30s
    rules:
      - alert: APIHighErrorRate
        expr: |
          (
            sum(rate(http_requests_total{job="api-gateway",status=~"5.."}[5m]))
            /
            sum(rate(http_requests_total{job="api-gateway"}[5m]))
          ) > 0.05
        for: 5m
        labels:
          severity: critical
          team: backend
        annotations:
          summary: "High API error rate detected"
          description: "API error rate is {{ $value | humanizePercentage }}"
          runbook_url: "https://runbooks.example.com/api-errors"

      - alert: APIHighLatency
        expr: |
          histogram_quantile(0.95, 
            sum(rate(http_request_duration_seconds_bucket{job="api-gateway"}[5m])) by (le)
          ) > 0.5
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High API latency"
          description: "P95 latency is {{ $value | humanizeDuration }}"
```

### Business Metrics Alerts

```yaml
  - name: business_metrics
    rules:
      - alert: OrderProcessingFailure
        expr: |
          (sum(rate(orders_failed_total[5m])) / sum(rate(orders_total[5m]))) > 0.01
        for: 5m
        labels:
          severity: critical
          business_impact: high
        annotations:
          summary: "High order failure rate"
          description: "Order failure rate is {{ $value | humanizePercentage }}"

      - alert: PaymentProcessingFailure
        expr: |
          (sum(rate(payments_failed_total[5m])) / sum(rate(payments_total[5m]))) > 0.02
        for: 3m
        labels:
          severity: critical
          team: payment
        annotations:
          summary: "High payment failure rate"
```

## 29.5 Infrastructure Alerts

### Database Alerts

```yaml
# deployments/monitoring/prometheus/rules/infrastructure.yml
groups:
  - name: database
    rules:
      - alert: PostgresDown
        expr: pg_up == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "PostgreSQL is down"
          runbook_url: "https://runbooks.example.com/postgres-down"

      - alert: PostgresHighConnections
        expr: |
          (pg_stat_activity_count / pg_settings_max_connections) > 0.8
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "PostgreSQL connection pool near capacity"
```

### Redis Alerts

```yaml
  - name: redis
    rules:
      - alert: RedisDown
        expr: redis_up == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Redis is down"

      - alert: RedisHighMemory
        expr: redis_memory_used_bytes / redis_memory_max_bytes > 0.9
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Redis memory usage high"
```

## 29.6 Business Metrics Implementation

### Business Metrics in Go

```go
// internal/observability/business_metrics.go
type BusinessMetrics struct {
    OrdersCreated     *prometheus.CounterVec
    OrdersFailed      *prometheus.CounterVec
    OrderValue        *prometheus.CounterVec
    OrderProcessTime  *prometheus.HistogramVec
    
    PaymentsTotal     *prometheus.CounterVec
    PaymentsFailed    *prometheus.CounterVec
    PaymentDuration   *prometheus.HistogramVec
    
    CartsCreated      prometheus.Counter
    CartsAbandoned    prometheus.Counter
    CartsConverted    prometheus.Counter
    
    UserRegistrations *prometheus.CounterVec
    UserLogins        *prometheus.CounterVec
}

// Recording order metrics
func (m *BusinessMetrics) RecordOrderCreated(status string, value int64, duration time.Duration) {
    m.OrdersCreated.WithLabelValues(status).Inc()
    m.OrderValue.WithLabelValues("USD").Add(float64(value))
    m.OrderProcessTime.WithLabelValues(status).Observe(duration.Seconds())
}
```

### SLI Metrics

```go
// SLI (Service Level Indicator) Metrics
type SLIMetrics struct {
    AvailabilityErrors *prometheus.CounterVec
    AvailabilityTotal  *prometheus.CounterVec
    LatencyBucket      *prometheus.HistogramVec
    ErrorBudgetRemaining *prometheus.GaugeVec
}

func (s *SLIMetrics) RecordRequest(service string, isError bool, latency time.Duration) {
    s.AvailabilityTotal.WithLabelValues(service).Inc()
    if isError {
        s.AvailabilityErrors.WithLabelValues(service).Inc()
    }
    s.LatencyBucket.WithLabelValues(service).Observe(latency.Seconds())
}
```

## 29.7 Alertmanager Configuration

### Routing Configuration

```yaml
# deployments/monitoring/alertmanager/alertmanager.yml
global:
  resolve_timeout: 5m
  slack_api_url: '${SLACK_WEBHOOK_URL}'

route:
  receiver: 'default-receiver'
  group_by: ['alertname', 'service', 'severity']
  group_wait: 30s
  group_interval: 5m
  repeat_interval: 4h
  
  routes:
    # Critical alerts - PagerDuty + Slack
    - match:
        severity: critical
      receiver: 'critical-alerts'
      group_wait: 10s
      repeat_interval: 1h
    
    # Payment team alerts
    - match:
        team: payment
      receiver: 'payment-team'
    
    # Business impact alerts
    - match:
        business_impact: high
      receiver: 'business-alerts'

receivers:
  - name: 'critical-alerts'
    pagerduty_configs:
      - service_key: '${PAGERDUTY_SERVICE_KEY}'
        severity: critical
    slack_configs:
      - channel: '#alerts-critical'
        send_resolved: true
        title: '🚨 CRITICAL: {{ .GroupLabels.alertname }}'

  - name: 'payment-team'
    slack_configs:
      - channel: '#team-payment-alerts'
        send_resolved: true
    email_configs:
      - to: 'payment-team@example.com'

inhibit_rules:
  - source_match:
      severity: 'critical'
    target_match:
      severity: 'warning'
    equal: ['alertname', 'service']
```

## 29.8 Grafana Dashboards

### API Overview Dashboard

Key panels:
- **Stat Panels**: Instances up, Requests/sec, Error rate, P95/P99 latency
- **Time Series**: Request rate by method, Latency distribution
- **Status Codes**: Stacked chart showing 2xx, 4xx, 5xx distribution
- **Top Endpoints**: Highest traffic endpoints

### Business Metrics Dashboard

Key panels:
- **Orders**: Orders today, Order failure rate, Revenue, Avg order value
- **Payments**: Payment failure rate, Payment latency, Payments by provider
- **User Activity**: Registrations, Logins, Cart funnel

## 29.9 Advanced Health Checks

### Comprehensive Health Checker

```go
// internal/observability/advanced_health.go
type AdvancedHealthChecker struct {
    dependencies map[string]DependencyChecker
    version      string
    startTime    time.Time
}

type DependencyHealth struct {
    Name        string            `json:"name"`
    Status      HealthStatus      `json:"status"`
    Latency     time.Duration     `json:"latency_ms"`
    Message     string            `json:"message,omitempty"`
    Details     map[string]string `json:"details,omitempty"`
    Critical    bool              `json:"critical"`
}

func (h *AdvancedHealthChecker) Check(ctx context.Context) *AdvancedHealthResponse {
    // Check all dependencies concurrently
    var wg sync.WaitGroup
    depChan := make(chan *DependencyHealth, len(h.dependencies))
    
    for name, checker := range h.dependencies {
        wg.Add(1)
        go func(n string, c DependencyChecker) {
            defer wg.Done()
            depHealth := c(ctx)
            depHealth.Name = n
            depChan <- depHealth
        }(name, checker)
    }
    
    // Collect and aggregate results
    // ...
}
```

### Dependency Checkers

```go
// PostgreSQL checker
func PostgresChecker(pingFunc func(ctx context.Context) error) DependencyChecker {
    return func(ctx context.Context) *DependencyHealth {
        health := &DependencyHealth{Status: HealthStatusUp, Critical: true}
        start := time.Now()
        
        if err := pingFunc(ctx); err != nil {
            health.Status = HealthStatusDown
            health.Message = err.Error()
            return health
        }
        
        health.Latency = time.Since(start)
        return health
    }
}
```

## 29.10 Kubernetes Monitoring Stack

### Deploy monitoring stack:

```bash
# Apply monitoring manifests
kubectl apply -f deployments/kubernetes/base/monitoring.yaml

# Verify deployments
kubectl get pods -n ecommerce -l app.kubernetes.io/component=monitoring

# Port forward Grafana
kubectl port-forward -n ecommerce svc/grafana 3000:3000

# Port forward Prometheus
kubectl port-forward -n ecommerce svc/prometheus 9090:9090
```

## 29.11 SLO Definition

### Example SLOs

| Service | SLI | SLO Target | Error Budget (30d) |
|---------|-----|------------|-------------------|
| API | Availability | 99.9% | 43.2 minutes |
| API | P95 Latency | < 200ms | - |
| Payments | Success Rate | 99.5% | 3.6 hours |
| Orders | Processing Time | < 5s (P95) | - |

### Error Budget Calculation

```yaml
# Prometheus recording rule for error budget
- record: sli:error_budget_remaining:ratio
  expr: |
    1 - (
      (1 - sli:availability:ratio) / (1 - 0.999)
    )
```

## 29.12 Best Practices

### 1. Alert Design
- Use meaningful severity levels (critical, warning, info)
- Include runbook URLs in annotations
- Set appropriate `for` durations to avoid flapping
- Group related alerts

### 2. Metrics Cardinality
- Avoid high-cardinality labels (user IDs, request IDs)
- Use bounded label values
- Monitor metric count

### 3. Dashboard Design
- Use consistent time ranges
- Include stat panels for quick overview
- Add annotations for deployments
- Use template variables

### 4. On-Call
- Define clear escalation paths
- Use inhibition rules
- Implement alert deduplication
- Regular review of alert effectiveness

## Summary

In this chapter, we implemented:
1. Prometheus configuration with Kubernetes service discovery
2. Comprehensive alerting rules for applications and infrastructure
3. Business metrics for orders, payments, and user activity
4. SLI/SLO metrics implementation
5. Alertmanager with routing and notification channels
6. Grafana dashboards for API and business metrics
7. Advanced health checks with dependency tracking
8. Kubernetes monitoring stack deployment

## Exercises

1. Add custom metrics for search performance
2. Create a dashboard for inventory metrics
3. Implement error budget alerting
4. Add distributed tracing correlation to dashboards
5. Create an on-call runbook for critical alerts

## Next Chapter Preview

In Chapter 30, we'll finalize the project with production deployment best practices, performance optimization, and a complete system review.

