# 🔄 CI/CD — Continuous Integration & Deployment

> **Difficulty:** Intermediate  
> **Last updated:** 2026-05-26

---

## 🔴 Problem it Solves

Manual deployments are slow, error-prone, and scary. CI/CD automates:
- **CI:** Run tests on every commit. Break early.
- **CD:** Auto-deploy to staging/production after tests pass.

---

## 📖 The Pipeline Model

```
Developer pushes code
         │
    [CI Pipeline]
    ├── 1. Lint & format check
    ├── 2. Unit tests
    ├── 3. Integration tests
    ├── 4. Build Docker image
    ├── 5. Security scan (Trivy, Snyk)
    └── 6. Push image to registry
         │
    [CD Pipeline]
    ├── 7. Deploy to staging
    ├── 8. Run smoke tests
    ├── 9. Approve (manual gate or auto)
    └── 10. Deploy to production (rolling update)
```

---

## ⚙️ GitHub Actions

### Complete Python CI Workflow
```yaml
# .github/workflows/ci.yml
name: CI

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main]

env:
  REGISTRY: ghcr.io
  IMAGE_NAME: ${{ github.repository }}

jobs:
  test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16
        env:
          POSTGRES_PASSWORD: secret
          POSTGRES_DB: testdb
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
        ports: ["5432:5432"]

    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-python@v5
        with:
          python-version: "3.12"
          cache: "pip"

      - name: Install dependencies
        run: pip install -r requirements.txt -r requirements-dev.txt

      - name: Lint (ruff)
        run: ruff check .

      - name: Type check (mypy)
        run: mypy app/

      - name: Tests
        env:
          DATABASE_URL: postgresql://postgres:secret@localhost:5432/testdb
        run: pytest --cov=app --cov-report=xml -v

      - name: Upload coverage
        uses: codecov/codecov-action@v4
        with:
          files: coverage.xml

  build:
    needs: test
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write

    steps:
      - uses: actions/checkout@v4

      - name: Log in to registry
        uses: docker/login-action@v3
        with:
          registry: ${{ env.REGISTRY }}
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Extract metadata
        id: meta
        uses: docker/metadata-action@v5
        with:
          images: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}
          tags: |
            type=sha,prefix=git-
            type=ref,event=branch
            type=semver,pattern={{version}}

      - name: Build and push
        uses: docker/build-push-action@v5
        with:
          context: .
          push: ${{ github.ref == 'refs/heads/main' }}
          tags: ${{ steps.meta.outputs.tags }}
          labels: ${{ steps.meta.outputs.labels }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

  deploy-staging:
    needs: build
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/main'
    environment: staging

    steps:
      - uses: actions/checkout@v4

      - name: Deploy to staging
        env:
          KUBECONFIG_DATA: ${{ secrets.KUBECONFIG_STAGING }}
        run: |
          echo "$KUBECONFIG_DATA" | base64 -d > /tmp/kubeconfig
          export KUBECONFIG=/tmp/kubeconfig
          kubectl set image deployment/myapp \
            app=${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}:git-${{ github.sha }} \
            -n staging
          kubectl rollout status deployment/myapp -n staging --timeout=300s

  deploy-production:
    needs: deploy-staging
    runs-on: ubuntu-latest
    environment: production   # requires manual approval in GitHub UI

    steps:
      - name: Deploy to production
        env:
          KUBECONFIG_DATA: ${{ secrets.KUBECONFIG_PROD }}
        run: |
          echo "$KUBECONFIG_DATA" | base64 -d > /tmp/kubeconfig
          export KUBECONFIG=/tmp/kubeconfig
          kubectl set image deployment/myapp \
            app=${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}:git-${{ github.sha }} \
            -n production
          kubectl rollout status deployment/myapp -n production --timeout=300s
```

### Reusable Workflow (DRY)
```yaml
# .github/workflows/deploy.yml  ← reusable
on:
  workflow_call:
    inputs:
      environment:
        required: true
        type: string
      image_tag:
        required: true
        type: string
    secrets:
      kubeconfig:
        required: true

jobs:
  deploy:
    runs-on: ubuntu-latest
    environment: ${{ inputs.environment }}
    steps:
      - name: Deploy
        run: |
          echo "${{ secrets.kubeconfig }}" | base64 -d > /tmp/kube
          kubectl set image deployment/myapp app=${{ inputs.image_tag }} \
            --kubeconfig /tmp/kube
```

---

## 🔀 Deployment Strategies

| Strategy | Zero Downtime | Rollback | Use When |
|----------|--------------|---------|---------|
| **Rolling Update** | ✅ Yes | Slow | Default choice |
| **Blue/Green** | ✅ Yes | Instant | High-risk changes |
| **Canary** | ✅ Yes | Easy | Gradual rollout |
| **Recreate** | ❌ No | Fast | Dev/staging only |

### Blue/Green in Kubernetes
```bash
# Two deployments: blue (current) and green (new)
kubectl apply -f deployment-green.yaml   # deploy new version
kubectl rollout status deployment/myapp-green
# Run smoke tests on green...
# If OK, switch Service selector:
kubectl patch service myapp -p '{"spec":{"selector":{"version":"green"}}}'
# Old "blue" stays as instant rollback:
# kubectl patch service myapp -p '{"spec":{"selector":{"version":"blue"}}}'
```

### Canary with nginx Ingress
```yaml
# 10% traffic to canary
annotations:
  nginx.ingress.kubernetes.io/canary: "true"
  nginx.ingress.kubernetes.io/canary-weight: "10"
```

---

## 🔑 Interview Questions

1. What is the difference between CI and CD?
2. What is a deployment strategy? Compare rolling update vs blue/green.
3. How do you store secrets in GitHub Actions?
4. What is a canary deployment and when would you use it?
5. How do you handle database migrations in a CI/CD pipeline?
6. What is GitOps? How does ArgoCD work?
7. How do you prevent a broken build from reaching production?
8. What is a "shift left" philosophy in CI/CD?
9. How do you test a Docker build in CI without pushing to production?
10. What is a GitHub Actions matrix strategy?
