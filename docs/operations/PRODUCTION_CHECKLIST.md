# Production Deployment Checklist

## Chapter 30: Production Best Practices

Use this checklist before deploying to production.

---

## Pre-Deployment

### Code Quality
- [ ] All tests passing (`make test`)
- [ ] Linting passing (`make lint`)
- [ ] Security scan clean (`make security`)
- [ ] No TODO/FIXME in critical paths
- [ ] Code reviewed and approved

### Configuration
- [ ] Environment variables documented
- [ ] Secrets rotated and secure
- [ ] Feature flags configured
- [ ] Rate limits set appropriately
- [ ] Timeouts configured

### Database
- [ ] Migrations tested on staging
- [ ] Backup verified
- [ ] Rollback plan documented
- [ ] Connection pool sized correctly
- [ ] Indexes reviewed

### Infrastructure
- [ ] Resource limits set (CPU, memory)
- [ ] Horizontal Pod Autoscaler configured
- [ ] Pod Disruption Budget set
- [ ] Network policies in place
- [ ] TLS certificates valid

---

## Deployment

### Pre-Deployment Steps
- [ ] Notify team of deployment
- [ ] Check monitoring dashboards
- [ ] Verify staging deployment successful
- [ ] Confirm rollback procedure

### Deployment Steps
- [ ] Deploy to production (`make k8s-apply-prod`)
- [ ] Monitor rollout status
- [ ] Verify health checks passing
- [ ] Check error rates
- [ ] Validate key user flows

### Post-Deployment Steps
- [ ] Monitor for 15 minutes
- [ ] Check business metrics
- [ ] Verify no alert spikes
- [ ] Update deployment log
- [ ] Notify team of completion

---

## Rollback Procedure

### When to Rollback
- Error rate > 5%
- P95 latency > 2x baseline
- Critical functionality broken
- Database errors
- Payment processing failures

### Rollback Steps
```bash
# Immediate rollback
make k8s-rollback-api

# Verify rollback
kubectl rollout status deployment/api -n ecommerce

# Check health
curl https://api.example.com/api/v1/health
```

---

## Emergency Contacts

| Role | Name | Contact |
|------|------|---------|
| On-Call Engineer | - | PagerDuty |
| Backend Lead | - | Slack @backend-lead |
| Platform Team | - | Slack #platform |
| Database Admin | - | Slack @dba |

---

## Sign-Off

| Step | Owner | Date | Signature |
|------|-------|------|-----------|
| Code Review | | | |
| QA Approval | | | |
| Security Review | | | |
| Production Deploy | | | |

