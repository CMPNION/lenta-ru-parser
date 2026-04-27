# Deployment Guide

## Table of Contents

1. [Local Development](#local-development)
2. [Docker Deployment](#docker-deployment)
3. [Production Deployment](#production-deployment)
4. [Kubernetes Deployment](#kubernetes-deployment)
5. [Monitoring & Logging](#monitoring--logging)
6. [Troubleshooting](#troubleshooting)

## Local Development

### Prerequisites

- Go 1.24 or higher
- Git
- Make (optional)
- Docker & Docker Compose (for containerized testing)

### Setup

```bash
# Clone repository
git clone <repository-url>
cd tt

# Install dependencies
go mod download
go mod tidy

# Build locally
go build -o parser ./cmd
```

### Run

```bash
# Basic run
./parser

# With verbose logging
./parser -verbose

# With custom output directory
./parser -output ./data

# With all options
./parser \
  -proxy http://proxy.example.com:8080 \
  -timeout 60s \
  -retries 5 \
  -output ./results \
  -verbose
```

### Development Tips

- Use `-verbose` flag to debug issues
- Check `./output/` directory for generated files
- Run `go fmt ./...` to format code
- Run `go vet ./...` to check for common errors
- Use `go test ./...` to run tests

## Docker Deployment

### Build Docker Image

```bash
# Build image
docker build -t product-parser:1.0 .

# Build with custom tag
docker build -t myregistry/product-parser:latest .
```

### Run with Docker

```bash
# Basic run
docker run -v $(pwd)/output:/app/output product-parser:1.0

# With proxy
docker run \
  -v $(pwd)/output:/app/output \
  product-parser:1.0 \
  -proxy http://proxy.example.com:8080

# Interactive mode
docker run -it \
  -v $(pwd)/output:/app/output \
  product-parser:1.0 \
  -verbose
```

### Docker Compose

```bash
# Start service
docker-compose up -d

# View logs
docker-compose logs -f parser

# Stop service
docker-compose down

# Rebuild and restart
docker-compose up -d --build
```

### Docker with Proxy Service

```bash
# Start with proxy service
docker-compose --profile with-proxy up -d

# Parser can access proxy at: http://proxy:8888
docker-compose exec parser ./parser -proxy http://proxy:8888 -verbose
```

## Production Deployment

### Using Systemd

#### Create systemd service file

```bash
sudo nano /etc/systemd/system/product-parser.service
```

```ini
[Unit]
Description=Product Parser Service
After=network.target

[Service]
Type=simple
User=parser
WorkingDirectory=/opt/parser
ExecStart=/opt/parser/parser -output /var/lib/parser/output -proxy $PROXY_URL
Restart=on-failure
RestartSec=10
StandardOutput=journal
StandardError=journal

# Environment variables
Environment="PROXY_URL=http://proxy.example.com:8080"
Environment="PARSER_TIMEOUT=30s"
Environment="PARSER_RETRIES=3"

# Security settings
PrivateTmp=yes
NoNewPrivileges=yes
ReadOnlyPaths=/
ReadWritePaths=/var/lib/parser/output

[Install]
WantedBy=multi-user.target
```

#### Enable and start service

```bash
sudo systemctl daemon-reload
sudo systemctl enable product-parser
sudo systemctl start product-parser
sudo systemctl status product-parser
```

#### Monitor service

```bash
# View logs
sudo journalctl -u product-parser -f

# View status
sudo systemctl status product-parser

# Restart service
sudo systemctl restart product-parser
```

### Using Supervisor

```bash
sudo nano /etc/supervisor/conf.d/product-parser.conf
```

```ini
[program:product-parser]
command=/opt/parser/parser -output /var/lib/parser/output
directory=/opt/parser
user=parser
autostart=true
autorestart=true
startsecs=10
stopasgroup=true
environment=
    PROXY_URL="http://proxy.example.com:8080",
    PARSER_TIMEOUT="30s",
    PARSER_RETRIES="3"
stdout_logfile=/var/log/parser/stdout.log
stderr_logfile=/var/log/parser/stderr.log
```

```bash
sudo supervisorctl reread
sudo supervisorctl update
sudo supervisorctl start product-parser
sudo supervisorctl status product-parser
```

### Manual Binary Deployment

```bash
# Create application directory
sudo mkdir -p /opt/parser
sudo mkdir -p /var/lib/parser/output
sudo mkdir -p /var/log/parser

# Copy binary
sudo cp parser /opt/parser/
sudo chmod +x /opt/parser/parser

# Set permissions
sudo chown -R parser:parser /opt/parser
sudo chown -R parser:parser /var/lib/parser
sudo chown -R parser:parser /var/log/parser

# Test run
sudo -u parser /opt/parser/parser -output /var/lib/parser/output -verbose
```

## Kubernetes Deployment

### Prerequisites

- Kubernetes 1.20+
- kubectl configured
- Docker image pushed to registry

### Create ConfigMap

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: parser-config
  namespace: default
data:
  parser.conf: |
    PARSER_TIMEOUT: 30s
    PARSER_RETRIES: 3
    PARSER_OUTPUT: /app/output
```

### Create Secret (for proxy credentials)

```bash
kubectl create secret generic parser-proxy \
  --from-literal=proxy-url='http://user:pass@proxy.example.com:8080' \
  -n default
```

Or using YAML:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: parser-proxy
  namespace: default
type: Opaque
stringData:
  proxy-url: http://user:pass@proxy.example.com:8080
```

### Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: product-parser
  namespace: default
  labels:
    app: product-parser
    version: v1
spec:
  replicas: 1
  selector:
    matchLabels:
      app: product-parser
  template:
    metadata:
      labels:
        app: product-parser
    spec:
      serviceAccountName: parser-sa
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000

      containers:
      - name: parser
        image: myregistry/product-parser:1.0
        imagePullPolicy: IfNotPresent

        command: ["./parser"]
        args:
        - "-output"
        - "/app/output"
        - "-verbose"
        - "-timeout"
        - "30s"
        - "-retries"
        - "3"

        env:
        - name: PARSER_PROXY
          valueFrom:
            secretKeyRef:
              name: parser-proxy
              key: proxy-url

        ports:
        - name: http
          containerPort: 8080
          protocol: TCP

        resources:
          requests:
            memory: "256Mi"
            cpu: "500m"
          limits:
            memory: "512Mi"
            cpu: "1000m"

        volumeMounts:
        - name: output
          mountPath: /app/output

        livenessProbe:
          exec:
            command:
            - test
            - -d
            - /app/output
          initialDelaySeconds: 10
          periodSeconds: 30
          timeoutSeconds: 5
          failureThreshold: 3

        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities:
            drop:
            - ALL

      volumes:
      - name: output
        persistentVolumeClaim:
          claimName: parser-output-pvc

      restartPolicy: Always
      imagePullSecrets:
      - name: registry-credentials
```

### PersistentVolumeClaim

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: parser-output-pvc
  namespace: default
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 10Gi
  storageClassName: standard
```

### Service

```yaml
apiVersion: v1
kind: Service
metadata:
  name: product-parser
  namespace: default
spec:
  selector:
    app: product-parser
  ports:
  - name: http
    port: 8080
    targetPort: 8080
    protocol: TCP
  type: ClusterIP
```

### Deploy to Kubernetes

```bash
# Apply configurations
kubectl apply -f configmap.yaml
kubectl apply -f secret.yaml
kubectl apply -f pvc.yaml
kubectl apply -f deployment.yaml
kubectl apply -f service.yaml

# Verify deployment
kubectl get deployment product-parser
kubectl get pods -l app=product-parser
kubectl logs -f deployment/product-parser

# Access service (port-forward)
kubectl port-forward svc/product-parser 8080:8080

# Check service endpoints
kubectl get endpoints product-parser
```

## Monitoring & Logging

### Log Management

#### Using journalctl (systemd)

```bash
# View logs
sudo journalctl -u product-parser -f

# View last 100 lines
sudo journalctl -u product-parser -n 100

# View logs from specific time
sudo journalctl -u product-parser --since "2 hours ago"
```

#### Using Docker logs

```bash
# View logs
docker logs -f product-parser

# View last 100 lines
docker logs --tail 100 product-parser
```

#### Using kubectl logs (Kubernetes)

```bash
# View logs
kubectl logs -f deployment/product-parser

# View previous logs
kubectl logs -p deployment/product-parser

# View logs from specific pod
kubectl logs <pod-name>
```

### Log Aggregation

#### With ELK Stack

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: filebeat-config
data:
  filebeat.yml: |
    filebeat.inputs:
    - type: log
      enabled: true
      paths:
        - /var/log/parser/*.log
    output.elasticsearch:
      hosts: ["elasticsearch:9200"]
```

### Monitoring Metrics

Create a custom metrics endpoint:

```bash
# Add monitoring to parser (future enhancement)
# Metrics like:
# - parser_products_collected
# - parser_categories_processed
# - parser_errors_total
# - parser_duration_seconds
```

## Troubleshooting

### Common Issues

#### Issue: Connection timeout

```bash
# Check network connectivity
curl https://lenta.com

# Increase timeout
./parser -timeout 60s

# Check proxy connectivity (if using)
curl -x http://proxy:8080 https://lenta.com
```

#### Issue: Proxy connection refused

```bash
# Verify proxy URL format
# Correct: http://proxy.com:8080
# Correct: http://user:pass@proxy.com:8080
# Incorrect: proxy.com:8080 (missing protocol)

# Test proxy
curl -v -x http://proxy.com:8080 https://lenta.com

# Check proxy credentials
./parser -proxy http://user:pass@proxy.com:8080 -verbose
```

#### Issue: No products collected

```bash
# Enable verbose logging
./parser -verbose

# Check output directory
ls -la ./output/
cat ./output/products_*.json | jq '.' | head

# Check for errors
./parser -verbose 2>&1 | grep -i error
```

#### Issue: Disk space

```bash
# Check disk usage
df -h
du -sh ./output

# Clean old files
find ./output -name "products_*.json" -mtime +7 -delete
```

#### Issue: High memory usage

```bash
# Monitor memory
top -p $(pgrep -f "parser")

# Limit memory (Docker)
docker run -m 512m product-parser:1.0

# Limit memory (Kubernetes)
# Set in resources.limits.memory in deployment.yaml
```

### Debug Mode

Enable verbose output with timestamps:

```bash
# With timestamp and full details
./parser -verbose 2>&1 | tee ./parser_$(date +%Y%m%d_%H%M%S).log

# Filter errors
./parser -verbose 2>&1 | grep -i "error\|fail"

# Monitor in real-time
./parser -verbose &
PARSER_PID=$!
while kill -0 $PARSER_PID 2>/dev/null; do
  sleep 1
  du -sh ./output
done
```

### Performance Tuning

```bash
# Increase timeout for slow networks
./parser -timeout 120s

# Increase retries for unstable connections
./parser -retries 5

# Use proxy caching (if available)
./parser -proxy http://cache-proxy:8080

# Monitor resource usage
time ./parser
```

## Backup & Recovery

### Backup Strategy

```bash
# Backup results daily
0 2 * * * tar -czf /backups/parser-$(date +\%Y\%m\%d).tar.gz /var/lib/parser/output

# Keep last 30 days
find /backups -name "parser-*.tar.gz" -mtime +30 -delete
```

### Recovery

```bash
# Restore from backup
tar -xzf /backups/parser-YYYYMMDD.tar.gz -C /var/lib/parser/

# Verify recovery
ls -la /var/lib/parser/output
```

## Security Considerations

### Production Checklist

- [ ] Use HTTPS for all communications
- [ ] Implement proper proxy authentication
- [ ] Run parser with minimal privileges (non-root user)
- [ ] Use filesystem selinux/apparmor restrictions
- [ ] Rotate logs regularly
- [ ] Monitor access logs
- [ ] Keep Go dependencies updated
- [ ] Use private Docker registry
- [ ] Implement network policies (Kubernetes)
- [ ] Enable audit logging
- [ ] Regular security updates
- [ ] Implement rate limiting

### Environment Variables

```bash
# For production, use .env files (never commit)
export PROXY_URL="http://proxy.example.com:8080"
export PARSER_TIMEOUT="30s"
export PARSER_RETRIES="3"
export OUTPUT_DIR="/var/lib/parser/output"

./parser -proxy "$PROXY_URL" -output "$OUTPUT_DIR" -timeout "$PARSER_TIMEOUT" -retries "$PARSER_RETRIES"
```

## Scaling

### Horizontal Scaling

For multiple categories/stores, run multiple parser instances:

```bash
# Instance 1: Moscow
./parser -store 0001000000 -output ./output/moscow &

# Instance 2: Saint Petersburg  
./parser -store 2004000000 -output ./output/spb &

# Instance 3: Yekaterinburg
./parser -store 3014000000 -output ./output/ekb &
```

### Kubernetes Scaling

```bash
# Scale replicas
kubectl scale deployment product-parser --replicas=3

# Auto-scaling
kubectl autoscale deployment product-parser --min=1 --max=5 --cpu-percent=80
```

## Maintenance

### Regular Tasks

```bash
# Weekly: Clean old results
find ./output -name "products_*.json" -mtime +7 -delete

# Monthly: Update dependencies
go get -u ./...
go mod tidy

# Monthly: Review logs for errors
grep "error\|fail" /var/log/parser/*.log | sort | uniq -c

# Quarterly: Update parser binary
go build -o parser ./cmd
```

---

Last Updated: 2024-01-15
Deployment Guide v1.0