# Chapter 27: Kubernetes Deployment

## Learning Objectives

By the end of this chapter, you will:
- Understand Kubernetes core concepts (Pods, Deployments, Services)
- Deploy the e-commerce platform to Kubernetes
- Configure StatefulSets for databases
- Implement Horizontal Pod Autoscaling (HPA)
- Use Kustomize for environment-specific configurations
- Manage secrets and ConfigMaps effectively
- Set up Ingress for external access

## Prerequisites

- Chapter 26 completed (Docker containerization)
- kubectl installed and configured
- Access to a Kubernetes cluster (minikube, kind, or cloud provider)
- Understanding of Docker concepts

## 27.1 Kubernetes Architecture Overview

Kubernetes orchestrates containerized applications across multiple nodes:

```
┌─────────────────────────────────────────────────────────────────┐
│                      Kubernetes Cluster                         │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────────────────────────────────────────────────┐   │
│  │                    Control Plane                         │   │
│  │  ┌─────────┐ ┌──────────────┐ ┌──────────────────────┐  │   │
│  │  │API      │ │etcd          │ │Scheduler              │  │   │
│  │  │Server   │ │(key-value)   │ │Controller Manager     │  │   │
│  │  └─────────┘ └──────────────┘ └──────────────────────┘  │   │
│  └─────────────────────────────────────────────────────────┘   │
│                                                                 │
│  ┌─────────────────────┐  ┌─────────────────────┐             │
│  │     Worker Node 1    │  │     Worker Node 2    │             │
│  │  ┌────┐ ┌────┐      │  │  ┌────┐ ┌────┐      │             │
│  │  │Pod │ │Pod │      │  │  │Pod │ │Pod │      │             │
│  │  │API │ │DB  │      │  │  │API │ │Cache│     │             │
│  │  └────┘ └────┘      │  │  └────┘ └────┘      │             │
│  │  kubelet, kube-proxy│  │  kubelet, kube-proxy│             │
│  └─────────────────────┘  └─────────────────────┘             │
└─────────────────────────────────────────────────────────────────┘
```

## 27.2 Directory Structure

```
deployments/
└── kubernetes/
    ├── base/                           # Base manifests
    │   ├── kustomization.yaml          # Kustomize configuration
    │   ├── namespace.yaml              # Namespace definition
    │   ├── configmap.yaml              # Configuration
    │   ├── secrets.yaml                # Sensitive data
    │   ├── api-deployment.yaml         # Main API
    │   ├── product-deployment.yaml     # Product service
    │   ├── order-deployment.yaml       # Order service
    │   ├── payment-deployment.yaml     # Payment service
    │   ├── notification-deployment.yaml # Notification service
    │   ├── postgres-statefulset.yaml   # Database
    │   ├── redis-statefulset.yaml      # Cache
    │   ├── ingress.yaml                # External access
    │   └── hpa.yaml                    # Autoscaling
    └── overlays/
        ├── development/                # Dev-specific overrides
        │   └── kustomization.yaml
        └── production/                 # Prod-specific overrides
            └── kustomization.yaml
```

## 27.3 Namespace Configuration

`deployments/kubernetes/base/namespace.yaml`:

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: ecommerce
  labels:
    app.kubernetes.io/name: ecommerce
    app.kubernetes.io/part-of: go-ecommerce
    environment: production
  annotations:
    description: "Go E-Commerce Platform"
```

**Why namespaces?**
- Resource isolation between environments
- RBAC scoping (role-based access control)
- Resource quota management
- Easier cleanup (`kubectl delete namespace`)

## 27.4 ConfigMaps and Secrets

### ConfigMaps for Non-Sensitive Data

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
  namespace: ecommerce
data:
  APP_ENV: "production"
  APP_PORT: "8080"
  LOG_LEVEL: "info"
  DB_PORT: "5432"
  DB_NAME: "ecommerce"
```

### Secrets for Sensitive Data

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: app-secrets
  namespace: ecommerce
type: Opaque
data:
  # Base64 encoded values
  DB_USER: ZWNvbW1lcmNl
  DB_PASSWORD: Y2hhbmdlLW1lLWluLXByb2R1Y3Rpb24=
  JWT_SECRET: c3VwZXItc2VjcmV0LWp3dC1rZXk=
```

**Production Secret Management:**
- Use external secret managers (Vault, AWS Secrets Manager)
- Enable encryption at rest for etcd
- Use sealed-secrets or external-secrets operator
- Never commit secrets to version control

## 27.5 Deployment Configuration

### API Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  namespace: ecommerce
spec:
  replicas: 3
  selector:
    matchLabels:
      app.kubernetes.io/name: api
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1        # Extra pods during update
      maxUnavailable: 0  # Always keep all running
  template:
    metadata:
      labels:
        app.kubernetes.io/name: api
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8080"
    spec:
      serviceAccountName: ecommerce-api
      securityContext:
        runAsNonRoot: true
        runAsUser: 1001
      
      affinity:
        podAntiAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
            - weight: 100
              podAffinityTerm:
                labelSelector:
                  matchLabels:
                    app.kubernetes.io/name: api
                topologyKey: kubernetes.io/hostname
      
      containers:
        - name: api
          image: go-ecommerce-api:latest
          ports:
            - containerPort: 8080
          
          env:
            - name: DB_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: DB_PASSWORD
          
          resources:
            requests:
              cpu: "100m"
              memory: "128Mi"
            limits:
              cpu: "500m"
              memory: "512Mi"
          
          livenessProbe:
            httpGet:
              path: /api/v1/health
              port: 8080
            initialDelaySeconds: 15
            periodSeconds: 20
          
          readinessProbe:
            httpGet:
              path: /api/v1/health
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 10
          
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop: [ALL]
```

### Service Configuration

```yaml
apiVersion: v1
kind: Service
metadata:
  name: api-service
  namespace: ecommerce
spec:
  type: ClusterIP
  ports:
    - port: 8080
      targetPort: 8080
  selector:
    app.kubernetes.io/name: api
```

## 27.6 StatefulSets for Databases

StatefulSets provide:
- Stable, unique network identifiers
- Stable, persistent storage
- Ordered, graceful deployment/scaling
- Ordered, automated rolling updates

### PostgreSQL StatefulSet

```yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgres
  namespace: ecommerce
spec:
  serviceName: postgres-headless
  replicas: 1
  selector:
    matchLabels:
      app.kubernetes.io/name: postgres
  template:
    spec:
      containers:
        - name: postgres
          image: postgres:15-alpine
          ports:
            - containerPort: 5432
          env:
            - name: POSTGRES_DB
              valueFrom:
                configMapKeyRef:
                  name: app-config
                  key: DB_NAME
          volumeMounts:
            - name: postgres-data
              mountPath: /var/lib/postgresql/data
  
  volumeClaimTemplates:
    - metadata:
        name: postgres-data
      spec:
        accessModes: [ReadWriteOnce]
        storageClassName: standard
        resources:
          requests:
            storage: 10Gi
```

## 27.7 Horizontal Pod Autoscaling

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: api-hpa
  namespace: ecommerce
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: api
  minReplicas: 2
  maxReplicas: 10
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 300  # Wait 5 min before scaling down
      policies:
        - type: Percent
          value: 10
          periodSeconds: 60
    scaleUp:
      stabilizationWindowSeconds: 60
      policies:
        - type: Percent
          value: 100
          periodSeconds: 15
```

## 27.8 Ingress Configuration

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: ecommerce-ingress
  namespace: ecommerce
  annotations:
    kubernetes.io/ingress.class: nginx
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/limit-rps: "100"
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
spec:
  ingressClassName: nginx
  tls:
    - hosts:
        - api.ecommerce.example.com
      secretName: ecommerce-tls
  rules:
    - host: api.ecommerce.example.com
      http:
        paths:
          - path: /api/
            pathType: Prefix
            backend:
              service:
                name: api-service
                port:
                  number: 8080
```

## 27.9 Kustomize for Environment Management

### Base Kustomization

```yaml
# deployments/kubernetes/base/kustomization.yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

namespace: ecommerce

resources:
  - namespace.yaml
  - configmap.yaml
  - secrets.yaml
  - postgres-statefulset.yaml
  - redis-statefulset.yaml
  - api-deployment.yaml
  - product-deployment.yaml
  - order-deployment.yaml
  - payment-deployment.yaml
  - notification-deployment.yaml
  - ingress.yaml
  - hpa.yaml

images:
  - name: go-ecommerce-api
    newTag: latest
```

### Development Overlay

```yaml
# deployments/kubernetes/overlays/development/kustomization.yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

namespace: ecommerce-dev

resources:
  - ../../base

namePrefix: dev-

patches:
  - patch: |-
      - op: replace
        path: /spec/replicas
        value: 1
    target:
      kind: Deployment
      name: api

configMapGenerator:
  - name: app-config
    behavior: merge
    literals:
      - APP_ENV=development
      - LOG_LEVEL=debug

images:
  - name: go-ecommerce-api
    newTag: dev
```

### Production Overlay

```yaml
# deployments/kubernetes/overlays/production/kustomization.yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

namespace: ecommerce

resources:
  - ../../base

patches:
  - patch: |-
      - op: replace
        path: /spec/template/spec/containers/0/resources
        value:
          requests:
            cpu: "250m"
            memory: "256Mi"
          limits:
            cpu: "1000m"
            memory: "1Gi"
    target:
      kind: Deployment
      name: api

replicas:
  - name: api
    count: 3

images:
  - name: go-ecommerce-api
    newTag: v1.0.0
```

## 27.10 Deployment Commands

### Deploy to Development

```bash
# Preview changes
make k8s-dry-run-dev

# Apply to cluster
make k8s-apply-dev

# Check status
make k8s-status-dev
```

### Deploy to Production

```bash
# Preview changes
make k8s-diff-prod

# Apply with confirmation
make k8s-apply-prod

# Monitor rollout
kubectl rollout status -n ecommerce deployment/api
```

### Useful Commands

```bash
# Port forward for local testing
make k8s-port-forward

# View logs
make k8s-logs-api

# Rollback if issues
make k8s-rollback-api

# Scale manually
make k8s-scale deployment=api replicas=5

# Check HPA status
make k8s-hpa
```

## 27.11 Best Practices

### 1. Resource Management
- Always set resource requests and limits
- Use resource quotas per namespace
- Monitor actual usage and adjust

### 2. Security
- Run as non-root user
- Use read-only root filesystem
- Drop all capabilities
- Use network policies
- Rotate secrets regularly

### 3. Reliability
- Use pod disruption budgets
- Configure proper health checks
- Implement graceful shutdown
- Use pod anti-affinity for HA

### 4. Observability
- Enable Prometheus scraping
- Use structured logging
- Implement distributed tracing
- Set up alerting rules

## 27.12 Troubleshooting

### Common Issues

```bash
# Pod not starting
kubectl describe pod -n ecommerce <pod-name>
kubectl logs -n ecommerce <pod-name> --previous

# Service not accessible
kubectl get endpoints -n ecommerce api-service

# PVC not bound
kubectl get pvc -n ecommerce
kubectl describe pvc -n ecommerce <pvc-name>

# HPA not scaling
kubectl describe hpa -n ecommerce api-hpa
```

## Summary

In this chapter, we:
1. Created a complete Kubernetes deployment structure
2. Configured ConfigMaps and Secrets for configuration management
3. Deployed microservices with proper resource limits and health checks
4. Set up StatefulSets for PostgreSQL and Redis
5. Implemented Horizontal Pod Autoscaling
6. Configured Ingress for external access
7. Used Kustomize for environment-specific configurations
8. Added comprehensive Makefile commands for deployment

## Exercises

1. Set up a local Kubernetes cluster with minikube
2. Deploy the application to your local cluster
3. Test HPA by generating load
4. Implement pod disruption budgets
5. Add network policies for security

## Next Chapter Preview

In Chapter 28, we'll implement CI/CD pipelines with GitHub Actions, automating the build, test, and deployment process for our Kubernetes infrastructure.

