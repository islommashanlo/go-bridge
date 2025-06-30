# Deployment Guide

## Overview

This guide covers different deployment options for go-bridge, from simple development to production-ready setups.

## 🚀 Quick Start (Development)

### Option 1: Podman Compose (Recommended)
```bash
# Start with Kafka and Zookeeper
make up

# Run tests
make podman-tests

# Stop services
make down
```

### Option 2: Direct Podman
```bash
# Build image
make podman

# Run with environment file
podman run -p 8080:8080 --env-file dev.env go-bridge:local
```

## 🏭 Production Deployments

### Option 1: Simple Podman (Single Instance)

#### 1. Build Production Image
```bash
make podman-prod
```

#### 2. Create Production Environment File
```bash
# Copy and edit production environment
cp prod.env.example prod.env

# Edit with your values
nano prod.env
```

#### 3. Deploy
```bash
# Run with production config
podman run -d \
  --name go-bridge-prod \
  -p 8080:8080 \
  --env-file prod.env \
  go-bridge:prod

# Check logs
podman logs -f go-bridge-prod

# Stop
podman stop go-bridge-prod
```

### Option 2: Systemd Service (Linux)

#### 1. Create Service File
```bash
sudo nano /etc/systemd/system/go-bridge.service
```

```ini
[Unit]
Description=Go Bridge WebSocket Service
After=network.target

[Service]
Type=simple
User=go-bridge
Group=go-bridge
WorkingDirectory=/opt/go-bridge
ExecStart=/opt/go-bridge/go-bridge
EnvironmentFile=/opt/go-bridge/prod.env
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

#### 2. Deploy
```bash
# Create user
sudo useradd -r -s /bin/false go-bridge

# Copy files
sudo mkdir -p /opt/go-bridge
sudo cp go-bridge /opt/go-bridge/
sudo cp prod.env /opt/go-bridge/
sudo chown -R go-bridge:go-bridge /opt/go-bridge

# Enable and start service
sudo systemctl daemon-reload
sudo systemctl enable go-bridge
sudo systemctl start go-bridge

# Check status
sudo systemctl status go-bridge
```

### Option 3: Docker Compose (Alternative)

#### 1. Create docker-compose.prod.yml
```yaml
version: "3.9"

services:
  go-bridge:
    image: go-bridge:prod
    ports:
      - "8080:8080"
    env_file:
      - prod.env
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/healthz"]
      interval: 30s
      timeout: 10s
      retries: 3
```

#### 2. Deploy
```bash
docker-compose -f docker-compose.prod.yml up -d
```

## 🌐 Reverse Proxy Setup

### Nginx Configuration

#### 1. Install Nginx
```bash
# Ubuntu/Debian
sudo apt update && sudo apt install nginx

# CentOS/RHEL
sudo yum install nginx
```

#### 2. Create Nginx Config
```bash
sudo nano /etc/nginx/sites-available/go-bridge
```

```nginx
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
    }
}
```

#### 3. Enable Site
```bash
sudo ln -s /etc/nginx/sites-available/go-bridge /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

### SSL with Let's Encrypt

#### 1. Install Certbot
```bash
sudo apt install certbot python3-certbot-nginx
```

#### 2. Get SSL Certificate
```bash
sudo certbot --nginx -d your-domain.com
```

## 🔧 Environment Configuration

### Development Environment (dev.env)
```env
KAFKA_BROKERS=kafka:9092
KAFKA_TOPIC=raw_topic
KAFKA_GROUP_ID=bridge-group
KAFKA_TOPIC_NAMESPACE=test
PORT=8080
JWT_SECRET=devsecret
```

### Production Environment (prod.env)
```env
KAFKA_BROKERS=kafka1:9092,kafka2:9092,kafka3:9092
KAFKA_TOPIC=production_topic
KAFKA_GROUP_ID=go-bridge-prod
PORT=8080
JWT_SECRET=your-super-secure-jwt-secret-here
```

## 📊 Monitoring & Logging

### Health Check
```bash
# Check if service is running
curl http://localhost:8080/healthz

# Expected response: "ok"
```

### Log Monitoring
```bash
# View logs
podman logs -f go-bridge-prod

# Or with systemd
sudo journalctl -u go-bridge -f
```

### Metrics (Optional)
```bash
# Install Prometheus Node Exporter
sudo apt install prometheus-node-exporter

# Or use built-in metrics endpoint (if implemented)
curl http://localhost:8080/metrics
```

## 🔒 Security Considerations

### 1. JWT Secret Management
```bash
# Generate secure secret
openssl rand -base64 32

# Store securely (not in version control)
export JWT_SECRET="your-generated-secret"
```

### 2. Network Security
```bash
# Firewall rules
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw allow 8080/tcp  # Only if needed
```

### 3. Container Security
```bash
# Run as non-root user
podman run --user 1000:1000 go-bridge:prod

# Read-only root filesystem
podman run --read-only go-bridge:prod
```

## 🚨 Troubleshooting

### Common Issues

#### 1. Connection Refused
```bash
# Check if service is running
podman ps
sudo systemctl status go-bridge

# Check port
netstat -tlnp | grep 8080
```

#### 2. Kafka Connection Issues
```bash
# Test Kafka connectivity
telnet kafka-broker 9092

# Check environment variables
podman exec go-bridge-prod env | grep KAFKA
```

#### 3. JWT Authentication Issues
```bash
# Verify JWT secret is set
echo $JWT_SECRET

# Test JWT token
jwt verify --secret your-secret your-token
```

## 📋 Deployment Checklist

### Pre-Deployment
- [ ] Environment variables configured
- [ ] JWT secret generated and secure
- [ ] Kafka cluster accessible
- [ ] Firewall rules configured
- [ ] SSL certificate obtained (production)

### Deployment
- [ ] Build production image
- [ ] Deploy to target environment
- [ ] Verify health check endpoint
- [ ] Test WebSocket connection
- [ ] Monitor logs for errors

### Post-Deployment
- [ ] Set up monitoring
- [ ] Configure backups
- [ ] Document deployment
- [ ] Plan rollback strategy

## 🎯 Recommended Approach

### For Development:
```bash
make up  # Uses podman-compose.yml
```

### For Simple Production:
```bash
make podman-prod
podman run -d -p 8080:8080 --env-file prod.env go-bridge:prod
```

### For Enterprise Production:
- Use your existing container orchestration platform
- Implement proper monitoring and alerting
- Set up automated deployments
- Configure proper logging and metrics 