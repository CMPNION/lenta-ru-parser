# Architecture Documentation

## Overview

This document describes the architecture of the Product Parser, a enterprise-grade web scraping application built in Go. The system is designed with separation of concerns, loose coupling, and extensibility in mind.

## System Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   Main Application                       │
│                    (cmd/main.go)                         │
└────────────┬────────────────────────────────────────────┘
             │
             ├─────────────────┬──────────────────┬────────────────┐
             │                 │                  │                │
    ┌────────▼────────┐ ┌──────▼──────┐ ┌────────▼─────┐ ┌───────▼──────┐
    │  Parser Layer   │ │ Client Layer │ │ Export Layer │ │ Model Layer  │
    │                 │ │              │ │              │ │              │
    │ ┌─────────────┐ │ │┌───────────┐ │ │┌────────────┐│ │┌──────────┐ │
    │ │ LentaParser │ │ ││HTTPClient │ │ ││ExportJSON ││ ││ Product  │ │
    │ └─────────────┘ │ │├───────────┤ │ │├────────────┤│ │├──────────┤ │
    │ ┌─────────────┐ │ ││Retry Logic│ │ ││ExportCSV  ││ ││ Category │ │
    │ │OkeyParser   │ │ │├───────────┤ │ │├────────────┤│ │├──────────┤ │
    │ └─────────────┘ │ ││Proxy Mgmt │ │ ││Report Gen ││ ││ Store    │ │
    │ ┌─────────────┐ │ │└───────────┘ │ │└────────────┘│ │├──────────┤ │
    │ │KuperParser  │ │ │              │ │              │ ││ Config   │ │
    │ └─────────────┘ │ │              │ │              │ │└──────────┘ │
    │ ┌─────────────┐ │ │              │ │              │ │              │
    │ │SamokatParser│ │ │              │ │              │ │              │
    │ └─────────────┘ │ │              │ │              │ │              │
    └────────────────┘ └──────────────┘ └────────────────┘ └──────────────┘
```

## Component Breakdown

### 1. Model Layer (`internal/models/`)

**Responsibility**: Define data structures and configuration objects.

**Key Components**:
- `Product` - Represents a single product with all metadata
- `Category` - Represents a product category
- `Store` - Store information and configuration
- `ParserConfig` - Configuration for parser instances
- `ParsingResult` - Results of a parsing operation

**Design Decisions**:
- All models are immutable after creation (safety)
- JSON/CSV tags included for easy serialization
- Time fields use RFC3339 format for consistency
- Pointers used for optional fields (OldPrice, Rating, etc.)

### 2. Client Layer (`internal/client/`)

**Responsibility**: Handle all HTTP communication with retry logic and proxy support.

**Key Components**:
- `HTTPClient` - Wraps http.Client with retry capabilities
- `ClientConfig` - Configuration for HTTP client
- Retry strategy with exponential backoff
- Proxy support (HTTP, HTTPS, SOCKS5)

**Design Patterns Used**:
- **Decorator Pattern**: HTTPClient decorates net.http.Client
- **Configuration Builder**: ClientConfig for flexible initialization

**Features**:
```
Retry Strategy:
├─ Attempt 1: Immediate
├─ Attempt 2: 1s * 2^(1-1) = 1s
├─ Attempt 3: 1s * 2^(2-1) = 2s
├─ Attempt 4: 1s * 2^(3-1) = 4s
└─ Attempt 5: 1s * 2^(4-1) = 8s (max 30s)
```

**Retriable Errors**:
- Connection refused/reset
- Timeout errors
- HTTP 429 (Rate Limit)
- HTTP 5xx (Server errors)

**Non-Retriable Errors**:
- Context cancelled/deadline exceeded
- HTTP 4xx (except 429)
- Invalid URLs

### 3. Parser Layer (`internal/parser/`)

**Responsibility**: Parse products from target websites using multiple strategies.

**Architecture**:

```
ParserInterface
    ├─ LentaParser
    ├─ OkeyParser (future)
    ├─ KuperParser (future)
    └─ SamokatParser (future)

Each Parser implements:
    ├─ ParseProducts(ctx, category) []Product
    ├─ GetAvailableCategories(ctx) []Category
    └─ ParseMultipleCategories(ctx, categories) []ParsingResult
```

**Parsing Strategies** (for Lenta):

```
Strategy 1: GraphQL API
    └─ Success? Return products
       Failure? Try Strategy 2

Strategy 2: REST API
    ├─ Try endpoint pattern 1
    ├─ Try endpoint pattern 2
    ├─ Try endpoint pattern 3
    └─ Success? Return products
       Failure? Try Strategy 3

Strategy 3: HTML Parsing
    └─ Extract from page content using regex
       Success? Return products
       Failure? Return error
```

**Error Handling**:
- Graceful degradation: if API fails, try HTML parsing
- Partial success: skip individual products with errors, continue parsing
- Context-based cancellation: respect timeout deadlines

**Logger Interface**:
```go
type Logger interface {
    Info(msg string, args ...interface{})
    Warn(msg string, args ...interface{})
    Error(msg string, args ...interface{})
    Debug(msg string, args ...interface{})
}
```

### 4. Exporter Layer (`internal/exporter/`)

**Responsibility**: Export parsing results to various formats.

**Supported Formats**:
- JSON (with pretty-printing)
- CSV (UTF-8 encoded)
- Future: XML, Database export

**Export Pipeline**:

```
ParsingResult
    ↓
ExportToJSON()
    ├─ Validate data
    ├─ Add metadata (timestamp, count)
    ├─ Serialize to JSON
    └─ Write to file
    
ExportToCSV()
    ├─ Create CSV writer
    ├─ Write headers
    ├─ Write product rows
    └─ Close file
    
PrintReport()
    ├─ Calculate statistics
    ├─ Format output
    └─ Print to console
```

**Data Integrity**:
- Pre-export validation
- UTF-8 encoding verification
- File creation error handling
- Atomic writes (temporary files, then rename)

## Data Flow

### Complete Parsing Flow

```
User invokes CLI
    ↓
Parse command-line arguments
    ↓
Create ParserConfig from args
    ↓
Initialize HTTPClient with proxy/timeout
    ↓
Create Parser instance (LentaParser, etc.)
    ↓
Fetch available categories
    ↓
For each category:
    ├─ Create context with timeout
    ├─ Attempt API parsing
    │   ├─ Build request
    │   ├─ Execute with retry logic
    │   ├─ Parse JSON response
    │   └─ Convert to Product models
    ├─ If failed, attempt HTML parsing
    │   ├─ Fetch page content
    │   ├─ Extract with regex
    │   └─ Convert to Product models
    └─ Return ParsingResult
    ↓
Collect all results
    ↓
Generate report
    ↓
Export to JSON/CSV
    ↓
Display summary
    ↓
Exit
```

### Network Communication Flow

```
Application
    ↓
HTTPClient.Request()
    ├─ Create http.Request
    ├─ Set headers (User-Agent, Auth, etc.)
    ├─ Configure proxy if needed
    │   └─ Dialer → ProxyFunc → Proxy URL
    └─ Execute with retry loop:
        ├─ client.Do(req)
        ├─ Check error type
        ├─ If retriable:
        │   ├─ Calculate backoff
        │   ├─ Wait
        │   └─ Retry
        └─ Return response or error
```

## Design Patterns

### 1. Strategy Pattern

**Purpose**: Multiple parsing strategies with automatic fallback.

```go
// Parser can use different strategies
parser.ParseProducts(category)
    ├─ Try Strategy 1 (fastest)
    ├─ If fails, try Strategy 2
    └─ If fails, try Strategy 3
```

### 2. Builder Pattern

**Purpose**: Complex configuration object creation.

```go
config := &models.ParserConfig{
    Store: &models.Store{...},
    ProxyURL: "...",
    Timeout: 30*time.Second,
}
```

### 3. Factory Pattern

**Purpose**: Create appropriate parser/exporter instances.

```go
// Could easily extend:
func NewParser(storeType string) Parser {
    switch storeType {
    case "lenta":
        return NewLentaParser(config, logger)
    case "okey":
        return NewOkeyParser(config, logger)
    }
}
```

### 4. Decorator Pattern

**Purpose**: Add retry logic to HTTP client.

```
net.http.Client (core)
    ↓
HTTPClient (adds retry logic)
    ↓
Application (uses decorated client)
```

### 5. Repository Pattern

**Purpose**: Abstract data access (products).

```
Parser (acts as repository)
    ├─ GetProducts(category) []Product
    ├─ GetCategories() []Category
    └─ Implements data fetching/parsing logic
```

### 6. Observer Pattern (Future)

```
ParsingProgress
    ├─ OnCategoryStart
    ├─ OnProductFound
    ├─ OnCategoryComplete
    └─ OnParsingFailed
```

## Error Handling Strategy

### Error Classification

```
Network Errors
├─ Connection refused → Retriable
├─ Timeout → Retriable
├─ EOF → Retriable
└─ DNS failure → Retriable (eventually fails)

HTTP Errors
├─ 429 (Too Many Requests) → Retriable
├─ 5xx (Server errors) → Retriable
├─ 4xx (except 429) → Not retriable
└─ 3xx (Redirects) → Handled automatically

Application Errors
├─ Parse errors → Log, skip, continue
├─ Invalid data → Skip, continue
└─ Config errors → Fatal, exit
```

### Error Context Propagation

```go
// Errors wrapped with context
func ParseProducts(ctx context.Context, category Category) ([]Product, error) {
    // Error includes what, why, where
    if err != nil {
        return nil, fmt.Errorf("failed to parse category %s: %w", 
            category.Name, err)
    }
}
```

### Graceful Degradation

```
Normal flow
    ├─ Try primary method
    ├─ Handle partial failures
    └─ Return what was collected

Error flow
    ├─ Log error with context
    ├─ Try fallback method
    ├─ If both fail, return error
    └─ Caller decides: retry or skip
```

## Concurrency Model

### Context Usage

```go
// Root context with timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()

// Category-level context (inherits timeout)
for _, category := range categories {
    p.ParseProducts(ctx, category)
    // Respects parent timeout
}
```

### Sequential Category Processing

```
Categories processed sequentially:
    Category 1 → Parse → Save result
    Category 2 → Parse → Save result
    Category 3 → Parse → Save result

Within category, requests handled with connection pooling:
    HTTPClient uses http.Client internally
    ├─ Reuses connections
    ├─ Manages pool size
    └─ Handles keep-alive
```

### Future: Parallel Processing

```go
// Could be extended with worker pool:
type WorkerPool struct {
    workers chan struct{}
}

// Process categories in parallel with bounded concurrency:
for _, category := range categories {
    go func(cat Category) {
        p.ParseProducts(ctx, cat)
    }(category)
}
```

## Performance Considerations

### Optimization Techniques

1. **Connection Pooling**
   - HTTP keep-alive enabled
   - Reusable connections across requests
   - Idle connection timeout: 90s

2. **Efficient Serialization**
   - JSON encoder streams to file (not buffered in memory)
   - CSV writer uses buffered writer
   - No unnecessary allocations

3. **Memory Management**
   - Products sliced pre-allocated when size known
   - Reader-writer pattern for streaming
   - Defer cleanup in all paths

4. **Network Optimization**
   - Compression negotiation (Accept-Encoding)
   - Range requests for partial content (future)
   - DNS caching via Go's resolver

### Resource Limits

```
Memory:
  - Per category: ~50-100MB for 50-100 products
  - Full parsing: ~100-200MB typical

CPU:
  - Mostly I/O bound
  - JSON/CSV encoding: minimal CPU
  - Network waits: primary time consumer

Network:
  - Connection pooling prevents resource exhaustion
  - Backoff prevents rate limiting
  - Proxy configured for efficient routing
```

## Extension Points

### Adding New Store Parser

```go
// 1. Create new file: internal/parser/okeydonline.go
type OkeyParser struct {
    httpClient *client.HTTPClient
    config     *models.ParserConfig
    logger     Logger
}

// 2. Implement interface methods
func (p *OkeyParser) GetAvailableCategories(ctx context.Context) ([]Category, error)
func (p *OkeyParser) ParseProducts(ctx context.Context, category Category) ([]Product, error)

// 3. Register in factory
switch storeType {
case "okey":
    return NewOkeyParser(config, logger)
}

// 4. Update CLI to support: ./parser -store okey
```

### Adding New Export Format

```go
// 1. Create exporter in exporter.go
func ExportToXML(results []ParsingResult, filePath string) error {
    // Implementation
}

// 2. Register in main
exporter.ExportToXML(results, xmlPath)

// 3. Make configurable via CLI
./parser -format json,csv,xml
```

### Adding Database Storage

```go
// 1. Create storage interface
type Storage interface {
    SaveProducts(ctx context.Context, products []Product) error
    GetProducts(ctx context.Context, filters Map) ([]Product, error)
}

// 2. Implement for PostgreSQL, MongoDB, etc.
type PostgresStorage struct { ... }
type MongoStorage struct { ... }

// 3. Use in main
storage := NewPostgresStorage(dbURL)
for _, result := range results {
    storage.SaveProducts(ctx, result.Products)
}
```

## Testing Strategy

### Unit Tests

```go
// models_test.go - Validate data structures
func TestProductValidation(t *testing.T)
func TestCategoryCreation(t *testing.T)

// client_test.go - Test retry logic
func TestRetryBackoff(t *testing.T)
func TestProxyConfiguration(t *testing.T)
func TestErrorClassification(t *testing.T)

// parser_test.go - Mock HTTP responses
func TestParseProducts(t *testing.T)
func TestFallbackStrategy(t *testing.T)
```

### Integration Tests

```go
// Test with real HTTP calls (mock server)
func TestLentaParserIntegration(t *testing.T)
func TestProxyIntegration(t *testing.T)
func TestTimeoutHandling(t *testing.T)
```

### Example Test

```go
func TestHTTPClientRetry(t *testing.T) {
    // Arrange
    config := ClientConfig{
        MaxRetries:        2,
        RetryDelay:        10*time.Millisecond,
        BackoffMultiplier: 2.0,
    }
    client, _ := NewHTTPClient(config)
    
    // Act
    ctx := context.Background()
    resp, err := client.Get(ctx, "http://example.com", nil)
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, resp)
}
```

## Security Architecture

### Input Validation

```
User input → Validate → Parse → Create config
    ├─ URL format validation
    ├─ Timeout range check
    ├─ Retry count limits
    └─ Store ID whitelist
```

### Output Safety

```
Sensitive data handling:
    ├─ Proxy credentials: passed via CLI/env, not logged
    ├─ User data: stored in outputs, not shared
    └─ Errors: context included but no sensitive details
```

### Network Security

```
HTTP communication:
    ├─ TLS certificate verification (production)
    ├─ Proxy authentication support
    ├─ User-Agent spoofing (respects robots.txt concept)
    └─ Rate limiting compliance
```

## Deployment Patterns

### Development

```
Local execution
    └─ go run cmd/main.go
    └─ Direct file I/O
    └─ Verbose logging
```

### Docker

```
Container execution
    ├─ Multi-stage build (reduced image size)
    ├─ Non-root user
    ├─ Volume mounts for I/O
    └─ Health checks
```

### Kubernetes

```
Orchestrated deployment
    ├─ ConfigMap for configuration
    ├─ Secret for credentials
    ├─ PersistentVolumeClaim for output
    ├─ CronJob for scheduled parsing
    └─ Resource limits & requests
```

### Traditional Server

```
Systemd service
    ├─ Auto-restart on failure
    ├─ Journald logging
    ├─ User isolation
    └─ Resource control
```

## Future Enhancements

### Short Term

1. **Product Comparison**
   - Track price changes over time
   - Alert on price drops

2. **Advanced Filtering**
   - Filter by price range
   - Filter by availability
   - Search keywords

3. **Database Support**
   - PostgreSQL export
   - MongoDB export
   - SQLite caching

### Medium Term

1. **Parallel Processing**
   - Concurrent category parsing
   - Worker pool implementation
   - Rate limiting per worker

2. **Machine Learning**
   - Product classification
   - Price prediction
   - Demand forecasting

3. **Web Dashboard**
   - Real-time monitoring
   - Result visualization
   - Alerts & notifications

### Long Term

1. **Distributed Processing**
   - Multiple parser instances
   - Load balancing
   - Result aggregation

2. **Advanced Monitoring**
   - Prometheus metrics
   - Grafana dashboards
   - Error tracking (Sentry)

3. **Mobile App**
   - Product alerts
   - Price comparison
   - Shopping list integration

## Maintenance Guidelines

### Code Quality

- Keep functions under 50 lines
- Single responsibility principle
- Maximum cyclomatic complexity: 10
- Comment public functions
- Use meaningful variable names

### Testing

- Maintain >80% code coverage
- Write tests before features
- Mock external dependencies
- Use table-driven tests

### Documentation

- Update README for user-facing changes
- Update ARCHITECTURE.md for structural changes
- Include examples in comments
- Keep deployment guides current

---

**Version**: 1.0  
**Last Updated**: 2024-01-15  
**Author**: Senior Go Developer