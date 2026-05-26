# ☁️ Cloud Platforms — AWS & GCP Essentials

> **Difficulty:** Intermediate  
> **Last updated:** 2026-05-26

---

## 🔴 Problem it Solves

Managing your own servers is expensive and slow. Cloud gives you:
- Servers on-demand in seconds
- Managed databases with automatic backups
- Global CDN, DNS, load balancers
- Pay only for what you use

---

## 🗺️ Service Mapping (AWS ↔ GCP ↔ Azure)

| Category | AWS | GCP | Azure |
|----------|-----|-----|-------|
| Compute | EC2 | Compute Engine | VMs |
| Containers | ECS / EKS | GKE | AKS |
| Serverless | Lambda | Cloud Functions | Azure Functions |
| Object Storage | S3 | Cloud Storage | Blob Storage |
| Managed DB (Postgres) | RDS | Cloud SQL | Azure Database |
| NoSQL | DynamoDB | Firestore | Cosmos DB |
| Cache | ElastiCache | Memorystore | Azure Cache |
| Queue | SQS | Pub/Sub | Service Bus |
| CDN | CloudFront | Cloud CDN | Azure CDN |
| DNS | Route 53 | Cloud DNS | Azure DNS |
| Load Balancer | ALB/NLB | Cloud Load Balancing | Azure LB |
| Secrets | Secrets Manager | Secret Manager | Key Vault |
| Container Registry | ECR | Artifact Registry | ACR |
| Monitoring | CloudWatch | Cloud Monitoring | Azure Monitor |

---

## ⚡ AWS Key Services Deep Dive

### EC2 — Virtual Machines
```bash
# Launch instance via CLI
aws ec2 run-instances \
  --image-id ami-0c02fb55956c7d316 \
  --instance-type t3.micro \
  --key-name my-key \
  --security-group-ids sg-xxx \
  --subnet-id subnet-xxx \
  --tag-specifications 'ResourceType=instance,Tags=[{Key=Name,Value=myapp}]'

# Connect
ssh -i my-key.pem ec2-user@<public-ip>

# Right-size: use t3.micro for dev, t3.medium for prod APIs
# Spot instances: 70-90% cheaper for non-critical workloads
```

### S3 — Object Storage
```bash
# Create bucket
aws s3 mb s3://my-bucket-name --region ap-southeast-1

# Upload / sync
aws s3 cp file.txt s3://my-bucket/
aws s3 sync ./dist s3://my-website/  # deploy static site

# Presigned URL (temporary access)
aws s3 presign s3://my-bucket/file.txt --expires-in 3600

# Python
import boto3
s3 = boto3.client("s3")
s3.upload_file("local.txt", "my-bucket", "remote.txt")
url = s3.generate_presigned_url("get_object",
    Params={"Bucket": "my-bucket", "Key": "remote.txt"},
    ExpiresIn=3600)
```

### Lambda — Serverless Functions
```python
# handler.py — run code without managing servers
import json

def handler(event, context):
    """
    Triggered by: API Gateway, S3 events, SQS, EventBridge, etc.
    Billing: per 100ms of execution + number of invocations
    Cold start: ~100ms for Python, ~1s for Java
    Max timeout: 15 minutes
    """
    body = json.loads(event.get("body", "{}"))
    return {
        "statusCode": 200,
        "headers": {"Content-Type": "application/json"},
        "body": json.dumps({"message": f"Hello {body.get('name', 'World')}"}),
    }
```

```yaml
# serverless.yml (Serverless Framework)
service: myapp
provider:
  name: aws
  runtime: python3.12
  region: ap-southeast-1

functions:
  api:
    handler: handler.handler
    events:
      - httpApi:
          path: /hello
          method: POST
    environment:
      TABLE_NAME: !Ref UsersTable

resources:
  Resources:
    UsersTable:
      Type: AWS::DynamoDB::Table
      Properties:
        TableName: users
        BillingMode: PAY_PER_REQUEST
        AttributeDefinitions:
          - AttributeName: id
            AttributeType: S
        KeySchema:
          - AttributeName: id
            KeyType: HASH
```

### RDS — Managed Databases
```bash
# Create PostgreSQL RDS instance
aws rds create-db-instance \
  --db-instance-identifier myapp-db \
  --db-instance-class db.t3.micro \
  --engine postgres \
  --engine-version 16 \
  --master-username postgres \
  --master-user-password "$(aws secretsmanager get-secret-value --secret-id db-password --query SecretString --output text)" \
  --allocated-storage 20 \
  --backup-retention-period 7 \
  --multi-az \              # high availability
  --storage-encrypted       # always encrypt
```

---

## 💰 Cost Optimization

```bash
# Identify expensive resources
aws cost-explorer get-cost-and-usage \
  --time-period Start=2026-04-01,End=2026-05-01 \
  --granularity MONTHLY \
  --metrics BlendedCost \
  --group-by Type=DIMENSION,Key=SERVICE

# Top cost-saving tactics:
# 1. Right-size EC2 instances (use Compute Optimizer)
# 2. Use Spot instances for batch/dev workloads (70-90% cheaper)
# 3. Use Reserved Instances for stable workloads (up to 72% cheaper)
# 4. Enable S3 Intelligent-Tiering for infrequently accessed data
# 5. Use Lambda for low-traffic APIs (under ~1M req/month is free tier)
# 6. Set CloudWatch billing alarms
# 7. Schedule EC2 dev instances to stop at night
```

---

## 🔑 Interview Questions

1. What is the difference between EC2, ECS, and Lambda?
2. What is a VPC and why do you need private subnets?
3. How does S3 achieve 11 nines of durability?
4. What is the difference between SQS and SNS?
5. How do you handle secrets in a Lambda function?
6. What is a NAT Gateway and when do you need one?
7. How does Auto Scaling work in AWS?
8. What is IAM? Explain the principle of least privilege.
9. How does CloudFront (CDN) speed up your application?
10. What are the main differences between RDS and DynamoDB?
