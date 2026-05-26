# 🔒 Security & Hardening

> **Difficulty:** Intermediate  
> **Last updated:** 2026-05-26

---

## 🔴 Problem it Solves

Security is not a feature you add last. A single misconfiguration can expose your entire infrastructure. This track covers the practical security measures every DevOps engineer must know.

---

## 🔑 Secrets Management

### Never do this:
```bash
# ❌ Hardcoded in code
DB_PASSWORD = "secret123"

# ❌ In .env committed to git
echo "API_KEY=abc123" >> .env
git add .env  # ← catastrophic

# ❌ In Docker image
COPY .env .

# ❌ In Kubernetes as plain ConfigMap
# (base64 is NOT encryption!)
```

### Do this instead:

**AWS Secrets Manager**
```python
import boto3, json

def get_secret(secret_name: str, region: str = "ap-southeast-1") -> dict:
    client = boto3.client("secretsmanager", region_name=region)
    response = client.get_secret_value(SecretId=secret_name)
    return json.loads(response["SecretString"])

# Usage
secrets = get_secret("prod/myapp/database")
DB_URL = f"postgresql://{secrets['username']}:{secrets['password']}@{secrets['host']}/mydb"
```

**HashiCorp Vault (self-hosted)**
```bash
# Store secret
vault kv put secret/myapp/database username=postgres password=secret123

# Read secret in CI/CD
export VAULT_TOKEN=$(vault write -field=token auth/approle/login \
  role_id=$VAULT_ROLE_ID secret_id=$VAULT_SECRET_ID)
export DB_PASSWORD=$(vault kv get -field=password secret/myapp/database)
```

**Kubernetes External Secrets Operator**
```yaml
# Sync secrets from AWS Secrets Manager → K8s Secret
apiVersion: external-secrets.io/v1beta1
kind: ExternalSecret
metadata:
  name: db-credentials
spec:
  refreshInterval: 1h
  secretStoreRef:
    name: aws-secrets-manager
    kind: ClusterSecretStore
  target:
    name: db-credentials     # Kubernetes Secret name
  data:
    - secretKey: password
      remoteRef:
        key: prod/myapp/database
        property: password
```

---

## 🔍 Container Security

```bash
# Scan images for CVEs (Critical vulnerabilities)
trivy image myapp:1.0                    # scan before pushing
trivy image --severity CRITICAL,HIGH myapp:1.0

# Scan IaC files
trivy config ./terraform/
trivy config ./k8s-manifests/

# GitHub Actions security scan
- name: Trivy vulnerability scan
  uses: aquasecurity/trivy-action@master
  with:
    image-ref: myapp:${{ github.sha }}
    format: sarif
    output: trivy-results.sarif
    severity: CRITICAL,HIGH
    exit-code: "1"   # fail CI if critical vulns found
```

### Kubernetes Security Context
```yaml
spec:
  securityContext:
    runAsNonRoot: true
    runAsUser: 1001
    fsGroup: 1001
    seccompProfile:
      type: RuntimeDefault

  containers:
    - name: app
      securityContext:
        allowPrivilegeEscalation: false
        readOnlyRootFilesystem: true    # prevent writing to container FS
        capabilities:
          drop: ["ALL"]                 # drop all Linux capabilities
          add: ["NET_BIND_SERVICE"]     # only add what's needed
      volumeMounts:
        - name: tmp
          mountPath: /tmp               # writable tmp if needed

  volumes:
    - name: tmp
      emptyDir: {}
```

---

## 🌐 Network Security

```yaml
# Kubernetes NetworkPolicy — deny all except what's allowed
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: myapp-network-policy
spec:
  podSelector:
    matchLabels:
      app: myapp
  policyTypes: [Ingress, Egress]
  ingress:
    - from:
        - podSelector:
            matchLabels:
              app: nginx-ingress
      ports:
        - port: 8000
  egress:
    - to:
        - podSelector:
            matchLabels:
              app: postgres
      ports:
        - port: 5432
    - to:      # allow DNS
        - namespaceSelector: {}
      ports:
        - port: 53
          protocol: UDP
```

---

## 🛡️ SAST / DAST

```bash
# SAST (Static Analysis — find vulnerabilities in your code)
bandit -r app/ -l -ii           # Python: find security issues
semgrep --config=p/security     # multi-language SAST
gitleaks detect --source .      # find secrets in git history

# Dependency scanning
safety check -r requirements.txt  # Python CVEs
npm audit                          # Node.js CVEs
govulncheck ./...                  # Go CVEs

# DAST (Dynamic Analysis — attack running app)
owasp-zap-full-scan.sh -t https://staging.myapp.com
```

---

## ✅ Security Checklist

```
Infrastructure:
  [ ] No public S3 buckets with sensitive data
  [ ] Security groups: principle of least access
  [ ] All data encrypted at rest and in transit
  [ ] MFA enabled for all AWS/GCP console users
  [ ] CloudTrail / audit logging enabled
  [ ] Secrets in Secrets Manager, not env files

Application:
  [ ] Dependencies scanned for CVEs (automated in CI)
  [ ] Containers run as non-root
  [ ] HTTPS everywhere (TLS 1.2+ minimum)
  [ ] Input validation on all API endpoints
  [ ] Rate limiting on public endpoints
  [ ] CORS configured correctly

Code:
  [ ] No secrets in git history (gitleaks scan)
  [ ] SAST runs on every PR
  [ ] Dependencies updated regularly (Dependabot)
```

---

## 🔑 Interview Questions

1. What is the principle of least privilege?
2. How do you store secrets in a CI/CD pipeline?
3. What is the difference between SAST and DAST?
4. What is a CVE and how do you track them?
5. How do you prevent secrets from being committed to git?
6. What is a Kubernetes NetworkPolicy?
7. What does "shift left" mean in security?
8. What is OWASP Top 10? Name 3 vulnerabilities.
9. How do you handle a discovered secret that was committed to a public repo?
10. What is mTLS and when would you use it?
