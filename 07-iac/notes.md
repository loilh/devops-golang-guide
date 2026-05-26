# 🏗️ Infrastructure as Code — Terraform & Ansible

> **Difficulty:** Intermediate  
> **Last updated:** 2026-05-26

---

## 🔴 Problem it Solves

Clicking buttons in the AWS console is not reproducible, not version-controlled, and not scalable. IaC means your infrastructure is code — reviewed, tested, versioned, and automatically applied.

---

## 📖 Terraform — Declarative Infrastructure

```
You write:  "I want 3 EC2 instances in ap-southeast-1"
Terraform:  reads current state → calculates diff → creates/updates/destroys
```

### Core Workflow
```bash
terraform init      # download providers
terraform plan      # show what will change (always run before apply!)
terraform apply     # make the changes
terraform destroy   # tear everything down
terraform show      # show current state
terraform state list  # list tracked resources
```

### Real Example: VPC + EC2 + RDS
```hcl
# main.tf
terraform {
  required_version = ">= 1.7"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
  # Remote state (always use this in teams)
  backend "s3" {
    bucket         = "my-terraform-state"
    key            = "prod/terraform.tfstate"
    region         = "ap-southeast-1"
    encrypt        = true
    dynamodb_table = "terraform-state-lock"
  }
}

provider "aws" {
  region = var.region
}

# ── Variables ─────────────────────────────────────────
variable "region"      { default = "ap-southeast-1" }
variable "env"         { default = "prod" }
variable "app_name"    { default = "myapp" }

# ── VPC ───────────────────────────────────────────────
module "vpc" {
  source  = "terraform-aws-modules/vpc/aws"
  version = "~> 5.0"
  name    = "${var.app_name}-${var.env}"
  cidr    = "10.0.0.0/16"
  azs             = ["${var.region}a", "${var.region}b"]
  private_subnets = ["10.0.1.0/24", "10.0.2.0/24"]
  public_subnets  = ["10.0.101.0/24", "10.0.102.0/24"]
  enable_nat_gateway = true
  single_nat_gateway = var.env != "prod"   # save cost in non-prod
  tags = { Environment = var.env }
}

# ── Security Group ────────────────────────────────────
resource "aws_security_group" "app" {
  name   = "${var.app_name}-sg"
  vpc_id = module.vpc.vpc_id

  ingress {
    from_port   = 8000
    to_port     = 8000
    protocol    = "tcp"
    cidr_blocks = [module.vpc.vpc_cidr_block]
  }
  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

# ── RDS (PostgreSQL) ──────────────────────────────────
resource "aws_db_instance" "main" {
  identifier           = "${var.app_name}-db"
  engine               = "postgres"
  engine_version       = "16"
  instance_class       = "db.t3.micro"
  allocated_storage    = 20
  db_name              = "myapp"
  username             = "postgres"
  password             = aws_secretsmanager_secret_version.db_password.secret_string
  db_subnet_group_name = aws_db_subnet_group.main.name
  vpc_security_group_ids = [aws_security_group.db.id]
  backup_retention_period = 7
  storage_encrypted    = true
  skip_final_snapshot  = var.env != "prod"
  tags = { Name = "${var.app_name}-db" }
}

# ── Outputs ───────────────────────────────────────────
output "vpc_id"       { value = module.vpc.vpc_id }
output "db_endpoint"  { value = aws_db_instance.main.endpoint }
```

### Terraform Best Practices
```
1. Always use remote state (S3 + DynamoDB lock)
2. Use workspaces or separate dirs for dev/staging/prod
3. Never commit terraform.tfstate or .tfvars with secrets
4. Run `terraform plan` before every `apply` — review the diff
5. Use modules to avoid repeating infrastructure patterns
6. Tag every resource: Environment, Owner, Project, CostCenter
7. Use `terraform fmt` and `terraform validate` in CI
```

---

## 🤖 Ansible — Configuration Management

Terraform provisions infrastructure. Ansible configures it.

```yaml
# playbook.yml — configure newly created servers
---
- name: Configure web servers
  hosts: web
  become: yes    # sudo

  vars:
    app_user: appuser
    app_dir: /opt/myapp
    python_version: "3.12"

  tasks:
    - name: Update apt cache
      apt:
        update_cache: yes
        cache_valid_time: 3600

    - name: Install required packages
      apt:
        name:
          - python3.12
          - python3-pip
          - nginx
          - certbot
          - python3-certbot-nginx
        state: present

    - name: Create app user
      user:
        name: "{{ app_user }}"
        system: yes
        shell: /bin/false
        home: "{{ app_dir }}"

    - name: Copy app files
      copy:
        src: ./dist/
        dest: "{{ app_dir }}/"
        owner: "{{ app_user }}"
        mode: "0644"

    - name: Copy nginx config
      template:
        src: templates/nginx.conf.j2
        dest: /etc/nginx/sites-available/myapp
      notify: Reload nginx

    - name: Enable nginx site
      file:
        src: /etc/nginx/sites-available/myapp
        dest: /etc/nginx/sites-enabled/myapp
        state: link

    - name: Start and enable services
      systemd:
        name: "{{ item }}"
        state: started
        enabled: yes
      loop:
        - nginx
        - myapp

  handlers:
    - name: Reload nginx
      systemd:
        name: nginx
        state: reloaded
```

---

## 🔑 Interview Questions

1. What is the difference between Terraform and Ansible?
2. What is Terraform state and why is it important?
3. What happens if two people run `terraform apply` at the same time?
4. What is a Terraform module?
5. How do you handle secrets in Terraform?
6. What is idempotency? Why is it important for IaC?
7. What is the difference between `terraform plan` and `terraform apply`?
8. When would you use Ansible over Terraform?
9. What is GitOps? How does it differ from traditional CI/CD?
10. How do you migrate existing infrastructure into Terraform state?
