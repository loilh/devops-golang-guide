# 📊 Monitoring, Observability & Alerting

> **Difficulty:** Intermediate  
> **Last updated:** 2026-05-26

---

## 🔴 Problem it Solves

You can't fix what you can't see. Monitoring tells you **what is happening**. Observability tells you **why**.

The three pillars:
```
Metrics  → numbers over time (CPU 80%, req/s: 500, p99: 230ms)
Logs     → events with context (ERROR: DB connection refused at 14:32:01)
Traces   → request path through microservices (which service is slow?)
```

---

## 🔧 Prometheus + Grafana Stack

```
[Your App] ──→ /metrics endpoint
                      │
             [Prometheus] ← scrapes every 15s
                      │
              stores in TSDB
                      │
             [Grafana]  ← queries + visualises
                      │
           [Alertmanager] → Slack / PagerDuty / Email
```

### Prometheus Config
```yaml
# prometheus.yml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

rule_files:
  - "alerts.yml"

alerting:
  alertmanagers:
    - static_configs:
        - targets: ["alertmanager:9093"]

scrape_configs:
  - job_name: "myapp"
    static_configs:
      - targets: ["myapp:8000"]
    metrics_path: /metrics

  - job_name: "node-exporter"
    static_configs:
      - targets: ["node-exporter:9100"]

  - job_name: "kubernetes-pods"
    kubernetes_sd_configs:
      - role: pod
    relabel_configs:
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_scrape]
        action: keep
        regex: "true"
```

### Alerting Rules
```yaml
# alerts.yml
groups:
  - name: app_alerts
    rules:
      - alert: HighErrorRate
        expr: |
          sum(rate(http_requests_total{status=~"5.."}[5m]))
          / sum(rate(http_requests_total[5m])) > 0.05
        for: 2m
        labels:
          severity: critical
        annotations:
          summary: "Error rate > 5% for 2 minutes"
          description: "{{ $value | humanizePercentage }} of requests are failing"

      - alert: HighLatency
        expr: |
          histogram_quantile(0.99,
            sum(rate(http_request_duration_seconds_bucket[5m])) by (le)
          ) > 2
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "P99 latency > 2 seconds"

      - alert: PodCrashLooping
        expr: |
          rate(kube_pod_container_status_restarts_total[15m]) * 60 * 15 > 0
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "Pod {{ $labels.pod }} is crash looping"

      - alert: DiskSpaceRunningOut
        expr: |
          (node_filesystem_avail_bytes / node_filesystem_size_bytes) * 100 < 15
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Disk < 15% free on {{ $labels.instance }}"
```

### Exposing Metrics in Python
```python
from prometheus_client import Counter, Histogram, Gauge, start_http_server
import time

# Counters: only go up (requests, errors)
requests_total = Counter("http_requests_total", "Total requests",
                         ["method", "endpoint", "status"])

# Histograms: distributions (latency)
request_duration = Histogram("http_request_duration_seconds",
                             "Request duration",
                             ["endpoint"],
                             buckets=[.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5])

# Gauges: can go up/down (active connections, queue depth)
active_connections = Gauge("active_connections", "Current active connections")
queue_depth = Gauge("queue_depth", "Number of items in queue")

# Usage in FastAPI:
@app.middleware("http")
async def metrics_middleware(request, call_next):
    start = time.time()
    response = await call_next(request)
    duration = time.time() - start
    
    requests_total.labels(
        method=request.method,
        endpoint=request.url.path,
        status=response.status_code,
    ).inc()
    
    request_duration.labels(endpoint=request.url.path).observe(duration)
    return response

start_http_server(9090)  # expose /metrics on port 9090
```

---

## 📈 Key Metrics to Track (The Four Golden Signals)

| Signal | What | Prometheus Query |
|--------|------|-----------------|
| **Latency** | How long requests take | `histogram_quantile(0.99, rate(...))` |
| **Traffic** | Request rate | `rate(http_requests_total[5m])` |
| **Errors** | Error rate | `rate(http_requests_total{status=~"5.."}[5m])` |
| **Saturation** | How "full" is the system | `process_resident_memory_bytes` |

---

## 📋 Grafana Dashboard Essentials

Essential panels for every service:
1. **Request rate** (req/s) — area chart
2. **Error rate** (%) — stat panel, red if > 1%
3. **P50/P95/P99 latency** — line chart
4. **CPU/Memory usage** — gauge
5. **Pod replica count** — stat panel
6. **Active DB connections** — line chart

---

## 🔑 Interview Questions

1. What are the three pillars of observability?
2. What is the difference between a Counter, Gauge, and Histogram in Prometheus?
3. How does Prometheus scraping work?
4. What are the four golden signals?
5. What is P99 latency and why does it matter more than average?
6. How do you trace a slow request across microservices?
7. What is the difference between alerting on symptoms vs causes?
8. How do you set up on-call rotation and reduce alert fatigue?
