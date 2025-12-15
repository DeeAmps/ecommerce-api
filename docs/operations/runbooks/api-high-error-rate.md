# Runbook: API High Error Rate

## Alert
**APIHighErrorRate**: API error rate is above 5%

## Severity
Critical

## Impact
- Users cannot complete transactions
- Revenue loss
- Customer dissatisfaction

---

## Diagnosis Steps

### 1. Check Current Error Rate
```bash
# Query Prometheus
curl -g 'http://prometheus:9090/api/v1/query?query=sum(rate(http_requests_total{status=~"5.."}[5m]))/sum(rate(http_requests_total[5m]))'
```

### 2. Identify Affected Endpoints
```bash
# Check which endpoints are failing
kubectl logs -n ecommerce -l app=api --since=10m | grep -E "status=5[0-9]{2}" | head -50

# Query for top failing endpoints
curl -g 'http://prometheus:9090/api/v1/query?query=topk(10,sum(rate(http_requests_total{status=~"5.."}[5m]))by(handler))'
```

### 3. Check Pod Health
```bash
# List pods and their status
kubectl get pods -n ecommerce -l app=api

# Check for recent restarts
kubectl get pods -n ecommerce -l app=api -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.status.containerStatuses[0].restartCount}{"\n"}{end}'

# Check pod events
kubectl describe pods -n ecommerce -l app=api | grep -A 10 Events
```

### 4. Check Dependencies
```bash
# Check database connectivity
kubectl exec -n ecommerce deployment/api -- wget -qO- http://localhost:8080/api/v1/health

# Check Redis
kubectl exec -n ecommerce deployment/redis-0 -- redis-cli ping

# Check database
kubectl exec -n ecommerce deployment/postgres-0 -- pg_isready
```

### 5. Review Logs
```bash
# Get recent error logs
kubectl logs -n ecommerce -l app=api --since=10m | grep -i error | tail -100

# Check for patterns
kubectl logs -n ecommerce -l app=api --since=10m | grep -i "panic\|fatal\|connection refused"
```

---

## Common Causes & Remediation

### Database Connection Issues
**Symptoms**: `connection refused`, `too many connections`

**Fix**:
```bash
# Check connection count
kubectl exec -n ecommerce postgres-0 -- psql -U postgres -c "SELECT count(*) FROM pg_stat_activity;"

# Restart API pods to reset connections
kubectl rollout restart deployment/api -n ecommerce
```

### Memory/CPU Exhaustion
**Symptoms**: OOMKilled, high CPU usage

**Fix**:
```bash
# Check resource usage
kubectl top pods -n ecommerce -l app=api

# Scale up if needed
kubectl scale deployment/api -n ecommerce --replicas=5

# Or increase limits
kubectl patch deployment api -n ecommerce --patch '{"spec":{"template":{"spec":{"containers":[{"name":"api","resources":{"limits":{"memory":"1Gi"}}}]}}}}'
```

### Bad Deployment
**Symptoms**: Errors started after recent deployment

**Fix**:
```bash
# Rollback to previous version
kubectl rollout undo deployment/api -n ecommerce

# Verify rollback
kubectl rollout status deployment/api -n ecommerce
```

### External Service Failure
**Symptoms**: Errors related to Stripe, SendGrid, etc.

**Fix**:
```bash
# Check external service status pages
# Enable circuit breaker / feature flags to disable failing integration

# Update feature flag
kubectl patch configmap app-config -n ecommerce --patch '{"data":{"FEATURE_PAYMENTS_ENABLED":"false"}}'
```

---

## Escalation

If issue persists after 15 minutes:
1. Page backend on-call engineer
2. Notify engineering manager
3. Post in #incidents Slack channel

---

## Post-Incident

- [ ] Document root cause
- [ ] Create follow-up tickets
- [ ] Update this runbook if needed
- [ ] Schedule post-mortem

