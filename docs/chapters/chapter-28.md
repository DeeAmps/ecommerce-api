# Chapter 28: CI/CD with GitHub Actions

## Learning Objectives

By the end of this chapter, you will:
- Set up comprehensive CI/CD pipelines with GitHub Actions
- Implement automated testing, linting, and building
- Configure continuous deployment to Kubernetes
- Create release automation with semantic versioning
- Implement security scanning and vulnerability detection
- Use reusable workflows for DRY pipeline code
- Configure Dependabot for automated dependency updates

## Prerequisites

- Chapter 27 completed (Kubernetes deployment)
- GitHub repository set up
- Kubernetes cluster access configured
- Understanding of YAML and CI/CD concepts

## 28.1 CI/CD Pipeline Overview

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        GitHub Actions Pipeline                           │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  ┌─────────┐   ┌─────────┐   ┌─────────┐   ┌─────────┐   ┌─────────┐  │
│  │  Push   │──▶│  Lint   │──▶│  Test   │──▶│  Build  │──▶│ Docker  │  │
│  │         │   │         │   │         │   │         │   │  Push   │  │
│  └─────────┘   └─────────┘   └─────────┘   └─────────┘   └─────────┘  │
│                                                               │         │
│                                                               ▼         │
│  ┌─────────┐   ┌─────────┐   ┌─────────┐   ┌─────────┐   ┌─────────┐  │
│  │ Release │◀──│  Prod   │◀──│  E2E    │◀──│ Staging │◀──│  Auto   │  │
│  │         │   │ Deploy  │   │  Tests  │   │ Deploy  │   │ Deploy  │  │
│  └─────────┘   └─────────┘   └─────────┘   └─────────┘   └─────────┘  │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

## 28.2 Workflow File Structure

```
.github/
├── workflows/
│   ├── ci.yml                    # Continuous Integration
│   ├── cd.yml                    # Continuous Deployment
│   ├── release.yml               # Release automation
│   ├── pr.yml                    # Pull request checks
│   ├── security.yml              # Security scanning
│   ├── reusable-docker-build.yml # Reusable Docker workflow
│   └── reusable-go-test.yml      # Reusable test workflow
├── dependabot.yml                # Automated dependency updates
└── CODEOWNERS                    # Code ownership definitions
```

## 28.3 Continuous Integration (CI)

### Main CI Workflow

```yaml
# .github/workflows/ci.yml
name: CI

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main, develop]

env:
  GO_VERSION: '1.21'

concurrency:
  group: ${{ github.workflow }}-${{ github.ref }}
  cancel-in-progress: true

jobs:
  lint:
    name: Lint
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: ${{ env.GO_VERSION }}
          cache: true
      - uses: golangci/golangci-lint-action@v3
        with:
          version: v1.55.2

  test:
    name: Test
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:15-alpine
        env:
          POSTGRES_USER: postgres
          POSTGRES_PASSWORD: postgres
          POSTGRES_DB: ecommerce_test
        ports:
          - 5432:5432
        options: --health-cmd pg_isready
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: ${{ env.GO_VERSION }}
      - run: go test -race -coverprofile=coverage.out ./...
      - uses: codecov/codecov-action@v3
        with:
          files: ./coverage.out

  build:
    name: Build
    runs-on: ubuntu-latest
    needs: [lint, test]
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
      - run: CGO_ENABLED=0 go build -o bin/api ./cmd/api
      - uses: actions/upload-artifact@v4
        with:
          name: binaries
          path: bin/
```

### Key CI Features

1. **Concurrency Control**: Cancels redundant runs on the same branch
2. **Service Containers**: PostgreSQL and Redis for integration tests
3. **Caching**: Go module caching for faster builds
4. **Coverage Reporting**: Automatic upload to Codecov
5. **Artifact Storage**: Binary artifacts for downstream jobs

## 28.4 Continuous Deployment (CD)

### Deployment Workflow

```yaml
# .github/workflows/cd.yml
name: CD

on:
  workflow_run:
    workflows: ["CI"]
    branches: [main]
    types: [completed]

jobs:
  deploy-staging:
    name: Deploy to Staging
    runs-on: ubuntu-latest
    if: github.event.workflow_run.conclusion == 'success'
    environment:
      name: staging
      url: https://staging-api.example.com
    steps:
      - uses: actions/checkout@v4
      - uses: azure/setup-kubectl@v3
      
      - name: Configure kubectl
        run: |
          echo "${{ secrets.KUBE_CONFIG_STAGING }}" | base64 -d > ~/.kube/config
      
      - name: Deploy
        run: |
          kubectl apply -k deployments/kubernetes/overlays/development
          kubectl rollout status deployment/api -n ecommerce-dev

  deploy-production:
    name: Deploy to Production
    needs: [deploy-staging]
    runs-on: ubuntu-latest
    environment:
      name: production
      url: https://api.example.com
    steps:
      # Similar to staging with production config
```

### Deployment Environments

GitHub Environments provide:
- **Protection rules**: Required reviewers, wait timers
- **Secrets scoping**: Environment-specific secrets
- **Deployment history**: Track what's deployed where
- **Environment URLs**: Direct links to deployed services

## 28.5 Release Automation

### Semantic Versioning Release

```yaml
# .github/workflows/release.yml
name: Release

on:
  push:
    tags:
      - 'v*.*.*'

jobs:
  validate:
    name: Validate Version
    outputs:
      version: ${{ steps.version.outputs.version }}
    steps:
      - name: Extract version
        id: version
        run: |
          VERSION="${GITHUB_REF#refs/tags/}"
          echo "version=${VERSION}" >> $GITHUB_OUTPUT

  build:
    name: Build Releases
    needs: [validate]
    strategy:
      matrix:
        include:
          - os: linux
            arch: amd64
          - os: darwin
            arch: arm64
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
      - run: |
          GOOS=${{ matrix.os }} GOARCH=${{ matrix.arch }} \
          go build -o dist/api-${{ matrix.os }}-${{ matrix.arch }} ./cmd/api

  release:
    name: Create Release
    needs: [build]
    steps:
      - uses: softprops/action-gh-release@v1
        with:
          files: dist/*
          generate_release_notes: true
```

### Release Process

1. Create a tag: `git tag v1.2.3`
2. Push the tag: `git push origin v1.2.3`
3. Workflow automatically:
   - Validates version format
   - Builds multi-platform binaries
   - Creates GitHub Release
   - Pushes Docker images with version tags

## 28.6 Pull Request Workflow

```yaml
# .github/workflows/pr.yml
name: PR Checks

on:
  pull_request:
    types: [opened, synchronize, ready_for_review]

jobs:
  quality:
    name: Code Quality
    steps:
      - name: Check formatting
        run: test -z "$(gofmt -l .)"
      
      - name: Run staticcheck
        uses: dominikh/staticcheck-action@v1

  coverage:
    name: Coverage Check
    steps:
      - run: go test -coverprofile=coverage.out ./...
      - name: Comment coverage
        uses: actions/github-script@v7
        with:
          script: |
            // Post coverage report as PR comment

  commit-lint:
    name: Commit Lint
    steps:
      - name: Check conventional commits
        run: |
          # Validate commit message format
          if [[ ! "$COMMIT" =~ ^(feat|fix|docs|refactor): ]]; then
            exit 1
          fi

  size-check:
    name: PR Size
    steps:
      - name: Label PR size
        # Adds size/S, size/M, size/L labels
```

## 28.7 Security Scanning

### Comprehensive Security Workflow

```yaml
# .github/workflows/security.yml
name: Security

on:
  push:
    branches: [main]
  schedule:
    - cron: '0 0 * * 0'  # Weekly

jobs:
  govulncheck:
    name: Go Vulnerabilities
    steps:
      - run: go install golang.org/x/vuln/cmd/govulncheck@latest
      - run: govulncheck ./...

  secret-scan:
    name: Secret Scanning
    steps:
      - uses: gitleaks/gitleaks-action@v2
      - uses: trufflesecurity/trufflehog@main

  sast:
    name: Static Analysis
    steps:
      - uses: securego/gosec@master
        with:
          args: '-fmt sarif -out gosec.sarif ./...'
      - uses: github/codeql-action/upload-sarif@v2
        with:
          sarif_file: gosec.sarif

  container-scan:
    name: Container Scan
    steps:
      - uses: aquasecurity/trivy-action@master
        with:
          image-ref: 'ecommerce-api:latest'
          severity: 'CRITICAL,HIGH'

  iac-scan:
    name: IaC Scan
    steps:
      - uses: bridgecrewio/checkov-action@master
        with:
          directory: deployments/kubernetes/
```

### Security Tools Used

| Tool | Purpose |
|------|---------|
| govulncheck | Go-specific vulnerability scanning |
| Gitleaks | Secret detection in commits |
| TruffleHog | Verified secret scanning |
| Gosec | Go security static analysis |
| CodeQL | Semantic code analysis |
| Trivy | Container vulnerability scanning |
| Checkov | Infrastructure as Code scanning |

## 28.8 Reusable Workflows

### Docker Build Reusable Workflow

```yaml
# .github/workflows/reusable-docker-build.yml
name: Reusable Docker Build

on:
  workflow_call:
    inputs:
      image_name:
        required: true
        type: string
      dockerfile:
        type: string
        default: './Dockerfile'
    outputs:
      image_tag:
        value: ${{ jobs.build.outputs.image_tag }}

jobs:
  build:
    runs-on: ubuntu-latest
    outputs:
      image_tag: ${{ steps.meta.outputs.tags }}
    steps:
      - uses: docker/setup-buildx-action@v3
      - uses: docker/metadata-action@v5
        id: meta
      - uses: docker/build-push-action@v5
        with:
          push: true
          tags: ${{ steps.meta.outputs.tags }}
```

### Using Reusable Workflows

```yaml
# In another workflow
jobs:
  build-api:
    uses: ./.github/workflows/reusable-docker-build.yml
    with:
      image_name: ecommerce-api
      dockerfile: ./Dockerfile
```

## 28.9 Dependabot Configuration

```yaml
# .github/dependabot.yml
version: 2
updates:
  - package-ecosystem: "gomod"
    directory: "/"
    schedule:
      interval: "weekly"
    groups:
      go-dependencies:
        patterns: ["*"]

  - package-ecosystem: "github-actions"
    directory: "/"
    schedule:
      interval: "weekly"

  - package-ecosystem: "docker"
    directory: "/"
    schedule:
      interval: "weekly"
```

## 28.10 CODEOWNERS

```
# .github/CODEOWNERS

# Default owners
* @go-ecommerce/maintainers

# Infrastructure
/.github/ @go-ecommerce/devops
/deployments/ @go-ecommerce/devops

# Security-sensitive
/internal/security/ @go-ecommerce/security
/services/payment/ @go-ecommerce/payment-team @go-ecommerce/security
```

## 28.11 Required Secrets

Configure these secrets in your GitHub repository:

| Secret | Description |
|--------|-------------|
| `KUBE_CONFIG_STAGING` | Base64-encoded kubeconfig for staging |
| `KUBE_CONFIG_PRODUCTION` | Base64-encoded kubeconfig for production |
| `SLACK_WEBHOOK_URL` | Slack notification webhook |
| `CODECOV_TOKEN` | Codecov upload token |

### Setting Up Secrets

```bash
# Encode kubeconfig
cat ~/.kube/config | base64 -w 0

# Add to GitHub
gh secret set KUBE_CONFIG_STAGING < staging-kubeconfig.b64
```

## 28.12 Best Practices

### 1. Pipeline Performance
- Use caching for dependencies
- Parallelize independent jobs
- Use `concurrency` to cancel redundant runs
- Minimize Docker layer rebuilds

### 2. Security
- Never log secrets
- Use environment protection rules
- Scan dependencies and containers
- Rotate secrets regularly

### 3. Reliability
- Use pinned action versions
- Implement rollback mechanisms
- Add health checks after deploy
- Monitor pipeline metrics

### 4. Maintainability
- Use reusable workflows
- Document workflow purpose
- Keep workflows focused
- Review workflow changes carefully

## 28.13 Makefile Integration

```makefile
# CI/CD related commands
ci-test:
	go test -race -coverprofile=coverage.out ./...

ci-build:
	make docker-build
	make build-services

ci-lint:
	golangci-lint run ./...

ci-security:
	govulncheck ./...
	gosec ./...
```

## Summary

In this chapter, we implemented:
1. Comprehensive CI pipeline with lint, test, and build stages
2. Continuous deployment to Kubernetes with environment protection
3. Release automation with multi-platform builds
4. Pull request quality checks and coverage reporting
5. Security scanning (SAST, secrets, containers, IaC)
6. Reusable workflows for DRY pipeline code
7. Dependabot for automated dependency updates
8. CODEOWNERS for automatic review assignment

## Exercises

1. Add a workflow that runs performance tests
2. Implement blue-green deployment strategy
3. Add Slack notifications for all pipeline events
4. Create a workflow for database migration rollbacks
5. Implement canary deployments with automatic rollback

## Next Chapter Preview

In Chapter 29, we'll implement comprehensive monitoring and alerting with Prometheus, Grafana, and PagerDuty integration to ensure production reliability.

