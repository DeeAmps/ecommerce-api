# Runbook: Payment Processing Failures

## Alert
**PaymentProcessingFailure**: Payment failure rate is above 2%

## Severity
Critical

## Impact
- Revenue loss
- Customer checkout failures
- Potential chargebacks

---

## Immediate Actions

### 1. Check Payment Metrics
```bash
# Query current failure rate
curl -g 'http://prometheus:9090/api/v1/query?query=sum(rate(payments_failed_total[5m]))/sum(rate(payments_total[5m]))'

# Check by error type
curl -g 'http://prometheus:9090/api/v1/query?query=sum(rate(payments_failed_total[5m]))by(error_type)'
```

### 2. Check Stripe Status
```bash
# Visit Stripe status page
open https://status.stripe.com/

# Check Stripe API health from app
kubectl logs -n ecommerce -l app=payment-service --since=10m | grep -i stripe
```

### 3. Review Recent Payment Logs
```bash
# Get payment service logs
kubectl logs -n ecommerce -l app=payment-service --since=10m | grep -i "error\|failed"

# Check specific transaction IDs
kubectl logs -n ecommerce -l app=payment-service --since=10m | grep "payment_intent"
```

---

## Common Causes & Remediation

### Stripe API Issues
**Symptoms**: Stripe API errors, timeouts

**Fix**:
```bash
# Check Stripe webhook configuration
curl -u $STRIPE_SECRET_KEY: https://api.stripe.com/v1/webhook_endpoints

# If Stripe is down, enable fallback payment method
kubectl patch configmap app-config -n ecommerce --patch '{"data":{"FALLBACK_PAYMENT_ENABLED":"true"}}'

# Monitor and wait for Stripe recovery
```

### Invalid API Keys
**Symptoms**: `Authentication failed`, `Invalid API key`

**Fix**:
```bash
# Verify secret is set correctly
kubectl get secret stripe-secrets -n ecommerce -o jsonpath='{.data.STRIPE_SECRET_KEY}' | base64 -d

# Update secret if needed
kubectl create secret generic stripe-secrets \
  --from-literal=STRIPE_SECRET_KEY=$NEW_KEY \
  --dry-run=client -o yaml | kubectl apply -f -

# Restart payment service
kubectl rollout restart deployment/payment-service -n ecommerce
```

### Webhook Failures
**Symptoms**: Payments succeed but orders not updated

**Fix**:
```bash
# Check webhook logs
kubectl logs -n ecommerce -l app=api --since=30m | grep webhook

# Verify webhook endpoint is reachable
curl -X POST https://api.example.com/webhooks/stripe -d '{"test": true}'

# Reprocess failed webhooks in Stripe dashboard
# Go to Stripe Dashboard > Developers > Webhooks > Failed events
```

### Card Decline Rate High
**Symptoms**: Many `card_declined` errors

**Possible Causes**:
- Fraud detection triggering
- Testing cards in production
- Regional issues

**Actions**:
```bash
# Check decline reasons
kubectl logs -n ecommerce -l app=payment-service --since=30m | grep "decline_code"

# Review in Stripe Dashboard
# Radar rules may be too strict
```

### Idempotency Issues
**Symptoms**: Duplicate charges, missing orders

**Fix**:
```bash
# Check for duplicate transactions
kubectl exec -n ecommerce postgres-0 -- psql -U postgres -d ecommerce -c "
SELECT idempotency_key, count(*) 
FROM payments 
WHERE created_at > now() - interval '1 hour'
GROUP BY idempotency_key 
HAVING count(*) > 1;
"

# Reconcile with Stripe
# Manual review of affected orders
```

---

## Customer Communication

### If Checkout Failing
```
We're currently experiencing issues with payment processing. 
Our team is working to resolve this as quickly as possible.
Please try again in a few minutes. We apologize for the inconvenience.
```

### If Payment Taken But Order Not Created
```
We've received your payment but encountered an issue creating your order.
Our team has been notified and will ensure your order is processed.
You will receive a confirmation email shortly.
```

---

## Escalation

| Time | Action |
|------|--------|
| 0 min | On-call investigates |
| 10 min | Contact Stripe support if API issue |
| 15 min | Page payment team lead |
| 30 min | Enable fallback/maintenance mode |
| 1 hour | Executive notification |

---

## Recovery Verification

After fixing:
```bash
# Run test transaction (use test mode)
curl -X POST https://api.example.com/api/v1/payments/test

# Monitor metrics for 15 minutes
watch -n 30 'curl -s http://prometheus:9090/api/v1/query?query=sum(rate(payments_failed_total[5m]))/sum(rate(payments_total[5m]))'

# Verify webhook processing
kubectl logs -n ecommerce -l app=api -f | grep webhook
```

---

## Post-Incident

- [ ] Reconcile any failed payments
- [ ] Contact affected customers
- [ ] Review for any duplicate charges
- [ ] Document root cause
- [ ] Update monitoring/alerting

