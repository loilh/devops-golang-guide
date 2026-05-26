# ⚙️ DevOps + Golang — Zero to Hero

> Everything from Linux fundamentals to production Kubernetes, plus building real DevOps tools in Go.

## Tracks

| # | Track | What you learn |
|---|-------|---------------|
| [01](./01-linux/README.md) | Linux Fundamentals | Filesystem, processes, networking, shell scripting |
| [02](./02-docker/README.md) | Docker | Images, containers, Compose, multi-stage builds |
| [03](./03-kubernetes/README.md) | Kubernetes | Pods, Deployments, Services, Ingress, Helm |
| [04](./04-cicd/README.md) | CI/CD | GitHub Actions, GitLab CI, pipeline patterns |
| [05](./05-monitoring/README.md) | Monitoring | Prometheus, Grafana, alerting, observability |
| [06](./06-cloud/README.md) | Cloud (AWS/GCP) | EC2/GCE, S3/GCS, RDS, serverless, networking |
| [07](./07-iac/README.md) | Infrastructure as Code | Terraform, Ansible, GitOps |
| [08](./08-security/README.md) | Security & Hardening | Secrets, SAST/DAST, container scanning, policies |
| [09](./09-golang-basics/README.md) | Go Fundamentals | Types, interfaces, goroutines, channels, testing |
| [10](./10-golang-tools/README.md) | Go for DevOps Tools | CLI tools, HTTP APIs, concurrency, real projects |

## Philosophy

> Learn by doing. Every topic has working code you can run today.

```
notes.md        ← theory, mental models, interview prep
examples/       ← runnable code / scripts / configs
workflows/      ← CI/CD YAML, Terraform HCL, K8s manifests
```

## Roadmap

```
Week 1-2: Linux + Docker (foundation)
Week 3-4: Kubernetes + CI/CD (deploy everything)
Week 5-6: Monitoring + Cloud + IaC (production-grade)
Week 7:   Security hardening
Week 8-10: Go fundamentals + build 3 real tools
```

## Quick Start

```bash
# Docker
docker run hello-world
docker compose up -d

# Kubernetes (local)
brew install minikube kubectl
minikube start
kubectl get pods -A

# Go
brew install go
go version
cd 10-golang-tools/examples && go run hello_devops.go

# Terraform
brew install terraform
cd 07-iac/examples/terraform && terraform init && terraform plan
```

## Key Numbers to Memorize

| Metric | Value |
|--------|-------|
| Docker layer cache granularity | Per instruction in Dockerfile |
| K8s default pod restart policy | Always |
| Prometheus scrape interval default | 15s |
| etcd quorum (3 nodes) | 2 nodes needed |
| Go goroutine stack size (initial) | 2–8 KB |
| Terraform state lock timeout | 10 min |
