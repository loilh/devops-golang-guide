# 🐳 Docker — Containers from Zero

> **Difficulty:** Beginner → Intermediate  
> **Last updated:** 2026-05-26

---

## 🔴 Problem it Solves

"It works on my machine" — Docker packages your app + its dependencies + OS libraries into a portable **container image** that runs identically everywhere.

---

## 📖 Core Concepts

```
┌──────────────────────────────────────────────────────┐
│                   Docker Architecture                 │
│                                                       │
│  Dockerfile → docker build → Image                   │
│                                    │                  │
│                              docker run               │
│                                    │                  │
│                               Container               │
│                     (isolated process + filesystem)   │
│                                                       │
│  docker-compose.yml → docker compose up               │
│  (multi-container apps with networking)               │
└──────────────────────────────────────────────────────┘
```

### Key Terms

| Term | What it is |
|------|-----------|
| **Image** | Read-only template (like a class) |
| **Container** | Running instance of an image (like an object) |
| **Layer** | Each Dockerfile instruction adds a cached layer |
| **Registry** | Image storage: Docker Hub, ECR, GCR, GHCR |
| **Volume** | Persistent storage outside the container |
| **Network** | Virtual network between containers |

---

## 🔑 Dockerfile Best Practices

```dockerfile
# ── GOOD Dockerfile ──────────────────────────────────
# 1. Use specific version tags (never :latest in production)
FROM python:3.12-slim

# 2. Set working directory
WORKDIR /app

# 3. Copy dependency files FIRST (cache optimization!)
#    If requirements.txt doesn't change, pip install is cached
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# 4. Then copy application code
COPY . .

# 5. Don't run as root
RUN adduser --disabled-password --no-create-home appuser
USER appuser

# 6. Document what port the app uses
EXPOSE 8000

# 7. Use ENTRYPOINT for the command, CMD for default args
ENTRYPOINT ["python", "-m", "uvicorn"]
CMD ["main:app", "--host", "0.0.0.0", "--port", "8000"]
```

### Multi-Stage Build (smaller images)
```dockerfile
# Stage 1: Build
FROM golang:1.22 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

# Stage 2: Production (tiny image, no Go toolchain)
FROM scratch
COPY --from=builder /app/server /server
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
EXPOSE 8080
ENTRYPOINT ["/server"]
# Result: ~5MB image instead of ~1GB
```

### Layer Caching Rules
```
Rule: Put things that change LEAST at the top.
      Put things that change MOST at the bottom.

WRONG order (breaks cache on every code change):
  COPY . .                     ← changes every commit
  RUN pip install -r req.txt   ← re-runs every commit!

CORRECT order:
  COPY requirements.txt .      ← rarely changes
  RUN pip install -r req.txt   ← cached ✅
  COPY . .                     ← changes often, but only affects layers below
```

---

## 🔧 Essential Commands

```bash
# Build & run
docker build -t myapp:1.0 .
docker build -t myapp:1.0 --build-arg ENV=prod .
docker run -p 8000:8000 myapp:1.0
docker run -d -p 8000:8000 --name myapp myapp:1.0   # detached
docker run -it ubuntu:22.04 bash                      # interactive

# Inspect
docker ps                          # running containers
docker ps -a                       # all containers
docker logs myapp -f               # follow logs
docker exec -it myapp bash         # shell into running container
docker inspect myapp               # full JSON metadata
docker stats                       # live CPU/mem stats

# Images
docker images
docker pull nginx:alpine
docker tag myapp:1.0 myregistry/myapp:1.0
docker push myregistry/myapp:1.0
docker image prune -f              # remove unused images

# Cleanup
docker rm $(docker ps -aq)         # remove all stopped containers
docker system prune -af            # nuclear option: remove everything unused
```

---

## 🐙 Docker Compose

```yaml
# docker-compose.yml — Full web stack example
version: "3.9"

services:
  app:
    build: .
    ports: ["8000:8000"]
    environment:
      DATABASE_URL: postgresql://postgres:secret@db:5432/mydb
      REDIS_URL: redis://cache:6379
    depends_on:
      db: { condition: service_healthy }
      cache: { condition: service_started }
    volumes:
      - ./uploads:/app/uploads      # persist uploads
    restart: unless-stopped
    networks: [backend]

  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: mydb
      POSTGRES_PASSWORD: secret
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 5s
      timeout: 5s
      retries: 5
    networks: [backend]

  cache:
    image: redis:7-alpine
    command: redis-server --maxmemory 256mb --maxmemory-policy allkeys-lru
    networks: [backend]

  nginx:
    image: nginx:alpine
    ports: ["80:80", "443:443"]
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf:ro
      - ./certs:/etc/nginx/certs:ro
    depends_on: [app]
    networks: [backend]

volumes:
  postgres_data:

networks:
  backend:
```

```bash
docker compose up -d          # start in background
docker compose logs -f app    # follow app logs
docker compose exec app bash  # shell into app
docker compose down           # stop and remove containers
docker compose down -v        # also remove volumes
docker compose pull           # pull latest images
```

---

## 🔒 Security Best Practices

```dockerfile
# 1. Never run as root
USER nobody

# 2. Use read-only filesystem where possible
# docker run --read-only myapp

# 3. Scan images for vulnerabilities
# docker scout cves myapp:1.0
# trivy image myapp:1.0

# 4. Don't copy secrets into images
# WRONG:
COPY .env .                    # ❌ secrets baked into image

# RIGHT:
# Use environment variables at runtime:
# docker run -e API_KEY=$API_KEY myapp

# 5. Use .dockerignore
# .dockerignore:
# .git/
# .env
# __pycache__/
# *.pyc
# node_modules/

# 6. Minimal base images
FROM python:3.12-slim          # not python:3.12
FROM nginx:alpine              # not nginx:latest
FROM scratch                   # for compiled Go/Rust (no OS at all)
```

---

## 🔑 Interview Questions

1. What is the difference between a Docker image and a container?
2. How does Docker layer caching work? How do you optimize it?
3. What is a multi-stage build and why use it?
4. How do containers differ from VMs?
5. What are Docker volumes and when should you use them?
6. What is `ENTRYPOINT` vs `CMD` in a Dockerfile?
7. How do you pass secrets to a Docker container in production?
8. What does `docker run --network=host` do and when is it useful?
9. How would you debug a container that exits immediately?
10. What is Docker's copy-on-write filesystem (overlay2)?
