# Quick Start Guide

Get up and running with the Product Parser in 5 minutes!

## 🚀 Installation

### Option 1: Direct Compilation (Recommended)

```bash
cd tt
go mod download
go build -o parser ./cmd
```

### Option 2: Using Docker

```bash
cd tt
docker build -t parser:1.0 .
```

### Option 3: Run Without Building

```bash
cd tt
go run ./cmd/main.go
```

## 📖 Basic Usage

### 1. First Run (Default Settings)

```bash
# Compile first
go build -o parser ./cmd

# Run parser
./parser -verbose
```

**What happens:**
- Parses 2 default categories (milk products & bread)
- Results saved to `./output/` directory
- Generates both JSON and CSV files

### 2. View Results

```bash
# See what was generated
ls -lah ./output/

# View JSON results
cat ./output/products_*.json | jq '.'

# View CSV results
head -5 ./output/products_*.csv
```

## 💡 Common Examples

### Example 1: Custom Output Directory

```bash
./parser -output ./my_results -verbose
```

### Example 2: Increase Timeout (Slow Network)

```bash
./parser -timeout 60s -verbose
```

### Example 3: With HTTP Proxy

```bash
./parser -proxy http://proxy.example.com:8080 -verbose
```

### Example 4: More Retries (Unstable Connection)

```bash
./parser -retries 5 -verbose
```

### Example 5: Different Store Location

```bash
./parser -address "Санкт-Петербург" -store 2004000000 -verbose
```

### Example 6: All Options Combined

```bash
./parser \
  -proxy http://user:pass@proxy.example.com:8080 \
  -timeout 45s \
  -retries 5 \
  -output ./results \
  -verbose
```

## 🐳 Using Docker

### Quick Docker Run

```bash
docker run -v $(pwd)/output:/app/output parser:1.0
```

### Docker with Proxy

```bash
docker run \
  -v $(pwd)/output:/app/output \
  parser:1.0 \
  -proxy http://proxy.example.com:8080
```

### Docker Compose

```bash
# Start
docker-compose up -d

# View logs
docker-compose logs -f parser

# Stop
docker-compose down
```

## 📊 Understanding Output

### JSON Format

```json
{
  "exported_at": "2024-01-15T14:30:45Z",
  "total_products": 83,
  "categories_processed": 2,
  "results": [
    {
      "store": "Лента",
      "category": "Молочная продукция",
      "products": [
        {
          "id": "123456",
          "name": "Молоко 3.2% 1л",
          "price": 89.99,
          "currency": "RUB",
          "url": "https://...",
          "availability": true,
          "parsed_at": "2024-01-15T14:30:15Z"
        }
      ]
    }
  ]
}
```

### CSV Format

```
Store,Category,Product Name,Price (RUB),URL,Available,Image URL,Parsed At
Лента,Молочная продукция,Молоко 3.2% 1л,89.99,https://...,Yes,https://...,2024-01-15 14:30:15
```

## 🔧 Available Flags

```bash
./parser -help

Flags:
  -address string
    	Store address/city (default "Москва")
  -categories string
    	Categories to parse (default "")
  -output string
    	Output directory (default "./output")
  -proxy string
    	HTTP proxy URL (default "")
  -retries int
    	Max retries (default 3)
  -store string
    	Store ID (default "0001000000")
  -timeout duration
    	Request timeout (default 30s)
  -verbose
    	Verbose logging
```

## 🐛 Troubleshooting

### Problem: "Connection refused"

**Solution**: Check internet connection
```bash
ping lenta.com
curl https://lenta.com
```

### Problem: "Timeout"

**Solution**: Increase timeout
```bash
./parser -timeout 60s -verbose
```

### Problem: "Proxy connection failed"

**Solution**: Verify proxy URL and test it
```bash
curl -x http://proxy.example.com:8080 https://lenta.com
```

### Problem: No products collected

**Solution**: Check output directory and enable verbose mode
```bash
./parser -verbose
ls -la ./output/
cat ./output/products_*.json | jq '.results[0].products | length'
```

### Problem: "Out of memory"

**Solution**: Docker users can limit memory
```bash
docker run -m 512m parser:1.0
```

## 🎯 Next Steps

### 1. Explore Full Documentation

```bash
# User guide
cat README.md

# Deployment guide
cat DEPLOYMENT.md

# Architecture details
cat ARCHITECTURE.md
```

### 2. Advanced Configuration

- Set up proxy with authentication
- Configure for different stores/regions
- Schedule regular parsing with cron/K8s
- Export to database (future feature)

### 3. Production Deployment

```bash
# See DEPLOYMENT.md for:
# - Docker deployment
# - Kubernetes setup
# - Systemd service
# - Monitoring & logging
# - Scaling options
```

### 4. Contributing

- Add support for new stores
- Implement new export formats
- Improve parsing strategies
- Add unit tests

## 📱 Command Reference

| Task | Command |
|------|---------|
| Basic run | `./parser` |
| Verbose output | `./parser -verbose` |
| Custom output | `./parser -output ./data` |
| With proxy | `./parser -proxy http://proxy:8080` |
| Increase timeout | `./parser -timeout 60s` |
| More retries | `./parser -retries 5` |
| All options | `./parser -verbose -output ./results -timeout 45s` |
| Help | `./parser -help` |
| Docker run | `docker run -v $(pwd)/output:/app/output parser:1.0` |
| Docker compose | `docker-compose up -d` |
| Build binary | `go build -o parser ./cmd` |

## 💾 Environment Variables (Future)

```bash
export PARSER_PROXY=http://proxy.example.com:8080
export PARSER_TIMEOUT=30s
export PARSER_RETRIES=3
export PARSER_OUTPUT=./output

./parser
```

## ✅ Verification Checklist

After running the parser, verify:

- [ ] `./output/` directory created
- [ ] `products_*.json` file exists
- [ ] `products_*.csv` file exists
- [ ] JSON file contains products
- [ ] CSV file has data rows
- [ ] No error messages in output
- [ ] Categories parsed successfully

```bash
# Quick verification script
echo "Checking output..."
test -f ./output/products_*.json && echo "✓ JSON file exists" || echo "✗ JSON missing"
test -f ./output/products_*.csv && echo "✓ CSV file exists" || echo "✗ CSV missing"
cat ./output/products_*.json | jq '.total_products' 2>/dev/null && echo "✓ JSON valid" || echo "✗ JSON invalid"
head -1 ./output/products_*.csv | grep -q "Store" && echo "✓ CSV valid" || echo "✗ CSV invalid"
```

## 🆘 Getting Help

1. **Check documentation**: README.md, ARCHITECTURE.md, DEPLOYMENT.md
2. **Enable verbose mode**: `./parser -verbose`
3. **Review error messages**: Look for specific error details
4. **Check connectivity**: `ping lenta.com`, `curl https://lenta.com`
5. **Test proxy**: `curl -x your_proxy_url https://lenta.com`

## 🎓 Learning Path

1. **Start Here** ← You are here
2. **Run First Example**: `./parser -verbose`
3. **Read README.md**: Understand features
4. **Try Different Options**: Explore flags
5. **Study ARCHITECTURE.md**: Understand design
6. **Deploy with Docker**: Production-ready
7. **Deploy to Kubernetes**: Enterprise scale

---

**Total time to first result**: ~2-5 minutes  
**Total time to understand architecture**: ~30 minutes  
**Ready for production**: Check DEPLOYMENT.md

For questions or issues, refer to the full documentation:
- **README.md** - Features & API
- **DEPLOYMENT.md** - Deployment strategies
- **ARCHITECTURE.md** - Technical design