# ☸️ Kubernetes — Container Orchestration

> **Difficulty:** Intermediate  
> **Last updated:** 2026-05-26

---

## 🔴 Problem it Solves

Docker runs ONE container on ONE machine. In production you need:
- Run 10 copies of your app across 5 servers
- Restart crashed containers automatically
- Roll out updates with zero downtime
- Route traffic, manage secrets, scale based on load

Kubernetes (K8s) is the operating system for your cluster.

---

## 📖 Architecture

```
┌────────────────────────────────────────────────────────┐
│                   K8s Cluster                          │
│                                                        │
│  Control Plane (master)              Worker Nodes      │
│  ┌──────────────────────┐            ┌──────────────┐  │
│  │ API Server           │ ←─────────→│ kubelet      │  │
│  │ etcd (state store)   │            │ kube-proxy   │  │
│  │ Scheduler            │            │ Container    │  │
│  │ Controller Manager   │            │ Runtime      │  │
│  └──────────────────────┘            └──────────────┘  │
│                                                        │
│  Your App:                                             │
│  Deployment → ReplicaSet → Pods (containers)          │
│  Service → routes traffic to Pods                     │
│  Ingress → routes external HTTP/HTTPS to Services     │
└────────────────────────────────────────────────────────┘
```

---

## 🔑 Core Objects

### Pod — the smallest unit
```yaml
apiVersion: v1
kind: Pod
metadata:
  name: myapp
  labels:
    app: myapp
spec:
  containers:
    - name: app
      image: myapp:1.0
      ports:
        - containerPort: 8000
      resources:
        requests:        # guaranteed minimum
          cpu: "100m"    # 100 millicores = 0.1 CPU
          memory: "128Mi"
        limits:          # hard cap (OOMKilled if exceeded)
          cpu: "500m"
          memory: "512Mi"
      env:
        - name: DB_HOST
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: host
      livenessProbe:
        httpGet:
          path: /health
          port: 8000
        initialDelaySeconds: 10
        periodSeconds: 15
      readinessProbe:
        httpGet:
          path: /ready
          port: 8000
        initialDelaySeconds: 5
        periodSeconds: 5
```

### Deployment — manages ReplicaSets
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: myapp
  namespace: production
spec:
  replicas: 3
  selector:
    matchLabels:
      app: myapp
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1    # at most 1 pod unavailable during update
      maxSurge: 1          # at most 1 extra pod during update
  template:
    metadata:
      labels:
        app: myapp
    spec:
      containers:
        - name: app
          image: myapp:1.0
          # (same as pod spec above)
```

### Service — stable network endpoint
```yaml
# ClusterIP: internal only (default)
apiVersion: v1
kind: Service
metadata:
  name: myapp
spec:
  selector:
    app: myapp       # routes to pods with this label
  ports:
    - port: 80        # Service port
      targetPort: 8000 # Pod port
  type: ClusterIP    # options: ClusterIP | NodePort | LoadBalancer
```

### Ingress — external HTTP routing
```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: myapp-ingress
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
    cert-manager.io/cluster-issuer: letsencrypt-prod
spec:
  ingressClassName: nginx
  tls:
    - hosts: [api.myapp.com]
      secretName: myapp-tls
  rules:
    - host: api.myapp.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: myapp
                port:
                  number: 80
```

### ConfigMap & Secret
```yaml
# ConfigMap: non-sensitive config
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
data:
  LOG_LEVEL: "info"
  MAX_CONNECTIONS: "100"

---
# Secret: sensitive data (base64 encoded — NOT encrypted by default!)
apiVersion: v1
kind: Secret
metadata:
  name: db-secret
type: Opaque
data:
  host: cG9zdGdyZXM=        # base64("postgres")
  password: c2VjcmV0MTIz    # base64("secret123")
```

---

## ⚡ Essential kubectl Commands

```bash
# Context / namespace
kubectl config get-contexts
kubectl config use-context my-cluster
kubectl config set-context --current --namespace=production

# CRUD
kubectl apply -f deployment.yaml      # create or update
kubectl delete -f deployment.yaml
kubectl get pods -n production
kubectl get pods -w                   # watch (live updates)
kubectl describe pod myapp-xxx        # full details + events
kubectl get events --sort-by=.lastTimestamp

# Debugging
kubectl logs myapp-xxx -f             # follow logs
kubectl logs myapp-xxx -c sidecar     # specific container
kubectl exec -it myapp-xxx -- bash    # shell into pod
kubectl port-forward pod/myapp-xxx 8080:8000  # local access

# Deployments
kubectl rollout status deployment/myapp
kubectl rollout history deployment/myapp
kubectl rollout undo deployment/myapp         # roll back
kubectl set image deployment/myapp app=myapp:1.1  # update image

# Scaling
kubectl scale deployment/myapp --replicas=5
kubectl autoscale deployment/myapp --min=2 --max=10 --cpu-percent=70

# Resource usage
kubectl top nodes
kubectl top pods -n production
```

---

## 🎛️ HPA — Horizontal Pod Autoscaler

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: myapp-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: myapp
  minReplicas: 2
  maxReplicas: 20
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70    # scale up when CPU > 70%
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80
```

---

## 🔑 Interview Questions

1. What is the difference between a Pod, ReplicaSet, and Deployment?
2. What happens when a pod crashes in K8s?
3. What is the difference between liveness and readiness probes?
4. How does rolling update work? How do you roll back?
5. What is the difference between ClusterIP, NodePort, and LoadBalancer?
6. How do you store secrets securely in Kubernetes? (hint: etcd encryption, external secrets)
7. What is a namespace and why use multiple namespaces?
8. What is a DaemonSet? When would you use one?
9. How does the Kubernetes scheduler decide which node to place a pod on?
10. What is the difference between `requests` and `limits` for resources?
