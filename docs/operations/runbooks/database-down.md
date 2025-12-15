# Runbook: Database Down

## Alert
**PostgresDown**: PostgreSQL is not responding

## Severity
Critical

## Impact
- Complete service outage
- All API requests fail
- Data writes impossible

---

## Immediate Actions

### 1. Verify Database Status
```bash
# Check pod status
kubectl get pods -n ecommerce -l app=postgres

# Check if postgres is accepting connections
kubectl exec -n ecommerce postgres-0 -- pg_isready -U postgres

# Check pod logs
kubectl logs -n ecommerce postgres-0 --tail=100
```

### 2. Check Pod Events
```bash
# Get detailed pod info
kubectl describe pod -n ecommerce postgres-0

# Check events
kubectl get events -n ecommerce --sort-by='.lastTimestamp' | grep postgres
```

### 3. Check PVC Status
```bash
# Verify PVC is bound
kubectl get pvc -n ecommerce -l app=postgres

# Check if storage is full
kubectl exec -n ecommerce postgres-0 -- df -h /var/lib/postgresql/data
```

---

## Common Causes & Remediation

### Pod CrashLooping
**Symptoms**: Pod status `CrashLoopBackOff`

**Fix**:
```bash
# Check crash reason
kubectl logs -n ecommerce postgres-0 --previous

# Common issues:
# - Configuration error: Fix configmap
# - Corrupted data: Restore from backup
# - Resource limits: Increase memory

# Delete and let StatefulSet recreate
kubectl delete pod -n ecommerce postgres-0
```

### Storage Full
**Symptoms**: `No space left on device`

**Fix**:
```bash
# Connect to pod and clean up
kubectl exec -it -n ecommerce postgres-0 -- bash

# Inside pod:
# Clear old WAL files
pg_archivecleanup /var/lib/postgresql/data/pg_wal <oldest_wal_file>

# Vacuum database
psql -U postgres -c "VACUUM FULL;"
```

### Connection Limit Reached
**Symptoms**: `too many connections for role`

**Fix**:
```bash
# Terminate idle connections
kubectl exec -n ecommerce postgres-0 -- psql -U postgres -c "
SELECT pg_terminate_backend(pid) 
FROM pg_stat_activity 
WHERE state = 'idle' 
AND query_start < now() - interval '10 minutes';
"

# Restart API pods to reset connection pool
kubectl rollout restart deployment/api -n ecommerce
```

### Node Failure
**Symptoms**: Pod stuck in `Pending`, node `NotReady`

**Fix**:
```bash
# Check node status
kubectl get nodes

# Force pod to reschedule
kubectl delete pod -n ecommerce postgres-0 --force --grace-period=0

# If data loss is acceptable, delete PVC and recreate
# WARNING: This will lose data!
kubectl delete pvc postgres-data-postgres-0 -n ecommerce
```

---

## Data Recovery

### Restore from Backup
```bash
# List available backups
aws s3 ls s3://ecommerce-backups/postgres/

# Download latest backup
aws s3 cp s3://ecommerce-backups/postgres/latest.sql.gz /tmp/

# Restore
gunzip -c /tmp/latest.sql.gz | kubectl exec -i -n ecommerce postgres-0 -- psql -U postgres
```

### Point-in-Time Recovery
```bash
# Stop API to prevent writes
kubectl scale deployment/api -n ecommerce --replicas=0

# Restore to specific timestamp
kubectl exec -n ecommerce postgres-0 -- psql -U postgres -c "
SELECT pg_wal_replay_resume();
"

# Restart API
kubectl scale deployment/api -n ecommerce --replicas=3
```

---

## Communication

1. Update status page
2. Notify customer support
3. Post in #incidents channel
4. Email stakeholders if outage > 15 minutes

---

## Escalation Path

| Time | Action |
|------|--------|
| 0 min | On-call engineer investigates |
| 15 min | Page DBA |
| 30 min | Escalate to engineering manager |
| 1 hour | Executive notification |

---

## Post-Incident

- [ ] Verify all data integrity
- [ ] Check replication status
- [ ] Document root cause
- [ ] Update backup procedures if needed
- [ ] Schedule post-mortem

