# Disaster Recovery Plan

## Chapter 30: Production Best Practices

---

## 1. Overview

### Recovery Objectives
| Metric | Target | Description |
|--------|--------|-------------|
| **RTO** | 1 hour | Recovery Time Objective - max downtime |
| **RPO** | 15 minutes | Recovery Point Objective - max data loss |

### Critical Systems
1. **PostgreSQL Database** - All business data
2. **Redis Cache** - Sessions, rate limiting
3. **API Services** - Customer-facing operations
4. **Payment Service** - Financial transactions

---

## 2. Backup Strategy

### Database Backups
```bash
# Automated daily backups
# Stored in S3 with 30-day retention

# Backup script (runs via CronJob)
#!/bin/bash
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="postgres_backup_${TIMESTAMP}.sql.gz"

# Create backup
pg_dump -h postgres-service -U postgres ecommerce | gzip > /tmp/${BACKUP_FILE}

# Upload to S3
aws s3 cp /tmp/${BACKUP_FILE} s3://ecommerce-backups/postgres/daily/

# Upload to secondary region
aws s3 cp /tmp/${BACKUP_FILE} s3://ecommerce-backups-dr/postgres/daily/ --region us-west-2

# Cleanup
rm /tmp/${BACKUP_FILE}
```

### Continuous WAL Archiving
```yaml
# PostgreSQL configuration for WAL archiving
archive_mode = on
archive_command = 'aws s3 cp %p s3://ecommerce-backups/postgres/wal/%f'
archive_timeout = 300  # 5 minutes
```

### Application State Backups
```bash
# Kubernetes resources backup
velero backup create ecommerce-backup \
  --include-namespaces ecommerce \
  --include-resources deployments,services,configmaps,secrets,pvc
```

---

## 3. Disaster Scenarios

### Scenario 1: Database Corruption
**Impact**: Data integrity issues, application errors

**Recovery Steps**:
```bash
# 1. Stop all writes
kubectl scale deployment/api -n ecommerce --replicas=0

# 2. Identify corruption time
kubectl logs -n ecommerce postgres-0 --since=1h | grep -i "corruption\|error"

# 3. Restore from backup before corruption
aws s3 cp s3://ecommerce-backups/postgres/daily/postgres_backup_20241215.sql.gz /tmp/

# 4. Restore database
gunzip /tmp/postgres_backup_20241215.sql.gz
kubectl exec -i -n ecommerce postgres-0 -- psql -U postgres < /tmp/postgres_backup_20241215.sql

# 5. Apply WAL files for point-in-time recovery
kubectl exec -n ecommerce postgres-0 -- pg_restore --target-time="2024-12-15 14:00:00"

# 6. Verify data integrity
kubectl exec -n ecommerce postgres-0 -- psql -U postgres -c "SELECT COUNT(*) FROM orders;"

# 7. Restart services
kubectl scale deployment/api -n ecommerce --replicas=3
```

### Scenario 2: Complete Cluster Failure
**Impact**: Total service outage

**Recovery Steps**:
```bash
# 1. Provision new cluster (or failover to DR region)
terraform apply -target=module.kubernetes_cluster

# 2. Restore Kubernetes resources
velero restore create --from-backup ecommerce-backup

# 3. Restore database
# Download latest backup
aws s3 cp s3://ecommerce-backups-dr/postgres/daily/latest.sql.gz /tmp/

# Create new PostgreSQL StatefulSet
kubectl apply -f deployments/kubernetes/base/postgres-statefulset.yaml

# Wait for pod ready
kubectl wait --for=condition=ready pod/postgres-0 -n ecommerce --timeout=300s

# Restore data
gunzip -c /tmp/latest.sql.gz | kubectl exec -i -n ecommerce postgres-0 -- psql -U postgres

# 4. Update DNS to new cluster
aws route53 change-resource-record-sets --hosted-zone-id $ZONE_ID --change-batch file://dns-failover.json

# 5. Verify services
curl https://api.example.com/api/v1/health
```

### Scenario 3: Ransomware/Security Breach
**Impact**: Compromised data, potential data exfiltration

**Recovery Steps**:
```bash
# 1. IMMEDIATE: Isolate affected systems
kubectl cordon --all
kubectl drain --all --force --ignore-daemonsets

# 2. Preserve evidence
kubectl logs -n ecommerce --all-containers > /evidence/logs_$(date +%s).txt
kubectl get events -A > /evidence/events_$(date +%s).txt

# 3. Rotate all credentials
./scripts/production/rotate-all-secrets.sh

# 4. Restore from known-good backup
# Use backup from BEFORE breach date

# 5. Deploy with updated security
kubectl apply -k deployments/kubernetes/overlays/production

# 6. Notify security team and legal
```

---

## 4. Failover Procedures

### Database Failover
```bash
# Promote replica to primary (if using replication)
kubectl exec -n ecommerce postgres-replica-0 -- pg_ctl promote

# Update service endpoint
kubectl patch service postgres-service -n ecommerce \
  -p '{"spec":{"selector":{"statefulset.kubernetes.io/pod-name":"postgres-replica-0"}}}'
```

### Region Failover
```bash
# 1. Verify DR region health
kubectl --context=dr-cluster get nodes

# 2. Scale up DR services
kubectl --context=dr-cluster scale deployment/api -n ecommerce --replicas=5

# 3. Update global load balancer
aws globalaccelerator update-endpoint-group \
  --endpoint-group-arn $ENDPOINT_ARN \
  --endpoint-configurations EndpointId=$DR_ALB_ARN,Weight=100

# 4. Update DNS TTL (lower for faster failover)
aws route53 change-resource-record-sets --change-batch '{
  "Changes": [{
    "Action": "UPSERT",
    "ResourceRecordSet": {
      "Name": "api.example.com",
      "Type": "A",
      "TTL": 60,
      "AliasTarget": {
        "DNSName": "dr-alb.us-west-2.elb.amazonaws.com",
        "EvaluateTargetHealth": true
      }
    }
  }]
}'
```

---

## 5. Testing Schedule

| Test | Frequency | Last Tested | Next Test |
|------|-----------|-------------|-----------|
| Backup Restore | Monthly | - | - |
| Failover Drill | Quarterly | - | - |
| Full DR Exercise | Annually | - | - |

### Backup Restore Test
```bash
# Monthly test procedure
# 1. Spin up test environment
kubectl create namespace dr-test

# 2. Restore backup to test namespace
kubectl exec -i -n dr-test postgres-0 -- psql -U postgres < backup.sql

# 3. Run verification queries
./scripts/production/verify-backup.sh

# 4. Cleanup
kubectl delete namespace dr-test
```

---

## 6. Communication Plan

### Incident Severity Levels
| Level | Description | Communication |
|-------|-------------|---------------|
| SEV1 | Complete outage | All hands, exec notification |
| SEV2 | Major feature down | Team leads, status page |
| SEV3 | Minor degradation | Team Slack channel |

### Communication Templates

**Initial Notification**:
```
🚨 INCIDENT: [Brief description]
Impact: [What customers see]
Status: Investigating
ETA: Unknown
Updates: Every 15 minutes
```

**Status Update**:
```
📊 UPDATE: [Incident name]
Status: [Investigating/Identified/Monitoring/Resolved]
Progress: [What's been done]
Next steps: [What's happening next]
ETA: [If known]
```

**Resolution**:
```
✅ RESOLVED: [Incident name]
Duration: [Total downtime]
Root cause: [Brief summary]
Next: Post-mortem scheduled for [date]
```

---

## 7. Contact Information

| Role | Primary | Backup |
|------|---------|--------|
| On-Call Engineer | PagerDuty | - |
| Engineering Manager | - | - |
| DBA | - | - |
| Security Team | - | - |
| VP Engineering | - | - |

### External Contacts
- AWS Support: Case portal
- Stripe Support: support@stripe.com
- Domain Registrar: -

---

## 8. Post-Incident Review

### Checklist
- [ ] Timeline documented
- [ ] Root cause identified
- [ ] Customer impact quantified
- [ ] Action items created
- [ ] Runbooks updated
- [ ] Monitoring improved
- [ ] Post-mortem scheduled

