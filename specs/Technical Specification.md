# 📘 Technical Specification

**Project:** A2A + MCP MVP Prototype

## 1️⃣ Objective

Build a minimal but extensible prototype that demonstrates:

- Agent-to-Agent (A2A) communication
- MCP-based tool discovery and invocation
- Context exchange between agents
- Multi-agent orchestration
- Structured streaming responses
- Tool fallback & delegation

**The goal is not UI polish — it's architectural clarity.**

## 2️⃣ Conceptual Overview

### What This MVP Will Demonstrate

| Layer | Responsibility |
|-------|----------------|
| LLM | Reasoning + tool decision |
| Agent | Planning + orchestration |
| MCP | Tool discovery + invocation |
| A2A | Delegation between agents |
| Vector DB | Context storage |
| Registry | Agent and tool metadata |
## 3️⃣ Architecture Overview

```
User
  ↓
Primary Agent (Orchestrator)
  ↓
 ┌───────────────┬────────────────┐
 │               │                │
Research Agent   Data Agent      Utility Agent
 │               │                │
 MCP Registry    MCP Registry     MCP Registry
 │               │                │
Tools            Tools            Tools
```

## 4️⃣ System Components

### 4.1 Orchestrator Agent

**Role:** Primary user-facing agent.

**Responsibilities:**

- Accept user query
- Decide whether:
  - Solve directly
  - Call MCP tool
  - Delegate to another agent
- Maintain conversation state

### 4.2 Specialized Agents

#### 1️⃣ Research Agent

- Performs web/tool search
- Retrieves vector context
- Summarizes findings

#### 2️⃣ Data Agent

- Performs structured data lookups
- Database queries
- Local computation

#### 3️⃣ Utility Agent

- Calendar
- File processing
- Formatting
- Transformations

## 5️⃣ Agent-to-Agent (A2A) Protocol Design

### Communication Format (JSON-based)

```json
{
  "type": "agent_request",
  "from": "orchestrator",
  "to": "research_agent",
  "task_id": "uuid",
  "intent": "web_research",
  "context": {
    "query": "Find top AI search engines",
    "constraints": {}
  }
}
```

### Response Format

```json
{
  "type": "agent_response",
  "task_id": "uuid",
  "status": "completed",
  "result": {
    "summary": "...",
    "sources": []
  }
}
```

## 6️⃣ Model Context Protocol (MCP) Integration

Each agent exposes tools via MCP.

### 6.1 MCP Server Structure (Go)

You're already using mark3labs/mcp-go, so MVP will include:

**Endpoints:**
- `POST /mcp/init`
- `POST /mcp/tools`
- `POST /mcp/invoke`

### 6.2 Tool Discovery Flow

**Agent sends:**

```json
{
  "method": "tools/list"
}
```

**MCP returns:**

```json
{
  "tools": [
    {
      "name": "web_search",
      "description": "Search internet",
      "input_schema": {}
    }
  ]
}
```

### 6.3 Tool Invocation

```json
{
  "method": "tools/call",
  "params": {
    "name": "web_search",
    "arguments": {
      "query": "AI search engines"
    }
  }
}
```

## 7️⃣ Hybrid A2A + MCP Flow

Here's the important part.

**Example Query:** "Compare top AI search engines and summarize key differences."

**Execution:**

1. Orchestrator receives query
2. Determines:
   - Needs research
   - Sends A2A request to Research Agent
3. Research Agent:
   - Discovers tools via MCP
   - Calls web_search
   - Calls vector_context_lookup
   - Returns summarized response
4. Orchestrator composes final answer

## 8️⃣ Streaming Protocol (SSE-Based)

You already use SSE — extend it like this:

### Event Types

| Type | Purpose |
|------|---------|
| reasoning | Agent thought |
| agent_call | A2A invocation |
| tool_call | MCP invocation |
| tool_result | Tool output |
| final | Final answer |
| control:end | Completion |
## 9️⃣ State Management

Each agent maintains:

```typescript
AgentState {
  memory: short_term
  vector_context
  tool_cache
  active_tasks
}
```

## 🔟 Vector Database Integration

**Purpose:**
- Context enrichment
- Long-term memory
- Tool result caching

**Flow:**
1. Agent receives task
2. Embeds query
3. Retrieves relevant chunks
4. Adds to model context

## 1️⃣1️⃣ Registry Design

### Agent Registry

```json
{
  "research_agent": {
    "capabilities": ["web_search", "summarization"],
    "endpoint": "http://localhost:9001"
  }
}
```

### MCP Tool Registry

- `/mcp/tools`

## 1️⃣2️⃣ MVP Scope (Strict)

### Must Include:
- 1 Orchestrator
- 2 Specialized agents
- 1 MCP server
- 3 tools
- A2A JSON communication
- SSE streaming
- Simple vector store (even in-memory)

### Must NOT Include:
- UI complexity
- Authentication
- Distributed scaling
- Kubernetes

## 1️⃣3️⃣ Folder Structure

```
/mvp
  /agents
    orchestrator.go
    research_agent.go
    data_agent.go
  /mcp
    server.go
    tools/
      web_search.go
      vector_lookup.go
      summarize.go
  /registry
    agent_registry.go
  /vector
    in_memory_store.go
  /transport
    a2a_protocol.go
    sse.go
```

## 1️⃣4️⃣ Evaluation Criteria

You will know MVP is successful if:

- Agent can delegate to another agent
- Agent can dynamically discover tools
- Agent can invoke tools via MCP
- Context flows correctly
- Streaming works
- Logs clearly show reasoning chain

## 1️⃣5️⃣ Advanced Capabilities to Explore

After MVP works:

- Tool fallback logic
- Agent capability negotiation
- Multi-hop delegation
- Failure handling
- Timeout + retries
- Agent self-description embedding
- Distributed agent registry
- Cost-aware routing

## 1️⃣6️⃣ Why This MVP Is Powerful

This demonstrates:

- Modular cognition
- Protocol-based AI infrastructure
- Decoupled reasoning from tools
- Extensible agent ecosystem
- Future-ready architecture

## 1️⃣7️⃣ Suggested Development Phases

### Phase 1
- Basic A2A messaging (no MCP)

### Phase 2
- Add MCP tool discovery

### Phase 3
- Add streaming

### Phase 4
- Add vector memory

### Phase 5
- Add failure handling

## 1️⃣9️⃣ API Documentation

### Complete Request/Response Schemas

#### A2A Protocol Schemas

**Agent Request:**
```json
{
  "type": "agent_request",
  "from": "string",
  "to": "string",
  "task_id": "uuid",
  "intent": "string",
  "priority": "low|medium|high",
  "context": {
    "query": "string",
    "constraints": {
      "timeout_ms": "number",
      "max_results": "number"
    },
    "metadata": "object"
  },
  "timestamp": "ISO8601"
}
```

**Agent Response:**
```json
{
  "type": "agent_response",
  "task_id": "uuid",
  "status": "completed|failed|in_progress",
  "result": {
    "data": "object",
    "summary": "string",
    "sources": "array",
    "confidence": "number"
  },
  "error": {
    "code": "string",
    "message": "string",
    "details": "object"
  },
  "execution_time_ms": "number",
  "timestamp": "ISO8601"
}
```

#### MCP API Schemas

**Initialize MCP Connection:**
```json
{
  "method": "initialize",
  "params": {
    "protocolVersion": "2024-11-05",
    "capabilities": {
      "tools": {}
    },
    "clientInfo": {
      "name": "string",
      "version": "string"
    }
  }
}
```

**Tool List Response:**
```json
{
  "tools": [
    {
      "name": "string",
      "description": "string",
      "inputSchema": {
        "type": "object",
        "properties": "object",
        "required": "array"
      }
    }
  ]
}
```

**Tool Call Request:**
```json
{
  "method": "tools/call",
  "params": {
    "name": "string",
    "arguments": "object"
  }
}
```

**Tool Call Response:**
```json
{
  "content": [
    {
      "type": "text|image|resource",
      "text": "string",
      "data": "string",
      "mimeType": "string"
    }
  ],
  "isError": "boolean"
}
```

#### SSE Event Schemas

**Reasoning Event:**
```json
{
  "type": "reasoning",
  "data": {
    "agent": "string",
    "thought": "string",
    "confidence": "number"
  }
}
```

**Agent Call Event:**
```json
{
  "type": "agent_call",
  "data": {
    "from": "string",
    "to": "string",
    "task_id": "uuid",
    "intent": "string"
  }
}
```

**Tool Call Event:**
```json
{
  "type": "tool_call",
  "data": {
    "agent": "string",
    "tool": "string",
    "parameters": "object"
  }
}
```

## 2️⃣0️⃣ Configuration Management

### Environment Setup

#### Required Environment Variables

```bash
# Server Configuration
PORT=8080
HOST=localhost
ENVIRONMENT=development

# Agent Configuration
ORCHESTRATOR_ENDPOINT=http://localhost:8080
RESEARCH_AGENT_ENDPOINT=http://localhost:9001
DATA_AGENT_ENDPOINT=http://localhost:9002
UTILITY_AGENT_ENDPOINT=http://localhost:9003

# MCP Configuration
MCP_REGISTRY_ENDPOINT=http://localhost:9000
MCP_TIMEOUT_MS=30000

# Vector Database
VECTOR_DB_TYPE=in_memory|chroma|pinecone
VECTOR_DB_ENDPOINT=http://localhost:8000
VECTOR_DB_API_KEY=your_api_key

# LLM Configuration
LLM_PROVIDER=openai|anthropic|local
LLM_API_KEY=your_api_key
LLM_MODEL=gpt-4|claude-3-sonnet
LLM_MAX_TOKENS=4000
LLM_TEMPERATURE=0.7

# Logging
LOG_LEVEL=debug|info|warn|error
LOG_FORMAT=json|text

# Security
API_KEY_REQUIRED=false
CORS_ORIGINS=http://localhost:3000
RATE_LIMIT_REQUESTS_PER_MINUTE=60
```

#### Configuration File Structure

**config.yaml:**
```yaml
server:
  port: 8080
  host: "localhost"
  read_timeout_ms: 30000
  write_timeout_ms: 30000

agents:
  orchestrator:
    endpoint: "http://localhost:8080"
    max_concurrent_tasks: 10
  research:
    endpoint: "http://localhost:9001"
    capabilities: ["web_search", "summarization"]
  data:
    endpoint: "http://localhost:9002"
    capabilities: ["database_query", "computation"]

mcp:
  timeout_ms: 30000
  retry_attempts: 3
  retry_delay_ms: 1000

vector_db:
  type: "in_memory"
  embedding_dimension: 1536
  max_context_length: 4000

logging:
  level: "info"
  format: "json"
  include_request_id: true
```

## 2️⃣1️⃣ Error Handling

### Failure Scenarios and Recovery

#### Error Classification

**System Errors (500):**
- Internal server errors
- Database connection failures
- LLM API outages

**Protocol Errors (400):**
- Invalid JSON format
- Missing required fields
- Invalid agent/tool names

**Business Logic Errors (422):**
- Tool execution failures
- Agent capability mismatches
- Timeout exceeded

#### Error Response Schema

```json
{
  "error": {
    "code": "string",
    "message": "string",
    "type": "system|protocol|business",
    "retryable": "boolean",
    "details": {
      "field": "string",
      "value": "any",
      "constraint": "string"
    },
    "stack_trace": "string",
    "request_id": "uuid"
  },
  "timestamp": "ISO8601"
}
```

#### Recovery Strategies

**Retry Logic:**
- Exponential backoff: 1s, 2s, 4s, 8s, 16s
- Max retry attempts: 3
- Retry only for retryable errors

**Circuit Breaker:**
- Failure threshold: 5 consecutive errors
- Recovery timeout: 30 seconds
- Half-open requests: 1 test request

**Fallback Mechanisms:**
- Tool fallback: Try alternative tool
- Agent fallback: Delegate to different agent
- Graceful degradation: Return partial results

#### Timeout Handling

```go
// Timeout configurations
const (
    DefaultTimeout         = 30 * time.Second
    LLMTimeout            = 60 * time.Second
    ToolTimeout           = 30 * time.Second
    AgentTimeout          = 45 * time.Second
    VectorDBTimeout       = 10 * time.Second
)
```

## 2️⃣2️⃣ Testing Strategy

### Unit and Integration Test Approaches

#### Unit Testing

**Test Structure:**
```go
// agent_test.go
func TestOrchestrator_DelegationDecision(t *testing.T) {
    tests := []struct {
        name     string
        query    string
        expected string
    }{
        {
            name:     "simple query handled directly",
            query:    "What is 2+2?",
            expected: "direct",
        },
        {
            name:     "research query delegated",
            query:    "Find latest AI trends",
            expected: "research_agent",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            agent := NewOrchestrator(mockConfig)
            result := agent.DecideDelegation(tt.query)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

**Mock Objects:**
```go
// Mock MCP Server
type MockMCPServer struct {
    tools []Tool
    calls []Call
}

func (m *MockMCPServer) ListTools() ([]Tool, error) {
    return m.tools, nil
}

func (m *MockMCPServer) CallTool(name string, args map[string]interface{}) (ToolResult, error) {
    m.calls = append(m.calls, Call{name, args})
    return ToolResult{Content: "mock result"}, nil
}
```

#### Integration Testing

**Test Scenarios:**
1. **End-to-End Agent Communication:**
   - User query → Orchestrator → Research Agent → Tool → Response
   - Verify A2A protocol messages
   - Check streaming events

2. **MCP Tool Discovery:**
   - Agent connects to MCP server
   - Discovers available tools
   - Invokes tool with parameters

3. **Vector Database Integration:**
   - Store and retrieve context
   - Test embedding generation
   - Verify similarity search

**Test Environment Setup:**
```go
// test_setup.go
func SetupTestEnvironment(t *testing.T) (*TestEnvironment, func()) {
    // Start mock MCP server
    mcpServer := startMockMCPServer(t)
    
    // Start in-memory vector DB
    vectorDB := startInMemoryVectorDB(t)
    
    // Create test agents
    orchestrator := NewOrchestrator(testConfig)
    researchAgent := NewResearchAgent(testConfig)
    
    cleanup := func() {
        mcpServer.Close()
        vectorDB.Close()
    }
    
    return &TestEnvironment{
        Orchestrator:  orchestrator,
        ResearchAgent: researchAgent,
        MCPServer:    mcpServer,
        VectorDB:     vectorDB,
    }, cleanup
}
```

#### Performance Testing

**Benchmarks:**
```go
func BenchmarkAgentDelegation(b *testing.B) {
    agent := NewOrchestrator(benchmarkConfig)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        agent.ProcessQuery("Test query " + strconv.Itoa(i))
    }
}
```

**Load Testing Scenarios:**
- Concurrent agent requests: 10, 50, 100
- MCP tool invocation throughput
- Vector DB query performance
- Memory usage under load

## 2️⃣3️⃣ Deployment Guide

### Local Development Setup

#### Prerequisites

```bash
# Required software
Go 1.21+
Docker & Docker Compose
Git

# Optional for development
Make
Air (for hot reload)
```

#### Quick Start

**1. Clone Repository:**
```bash
git clone <repository-url>
cd a2a-mcp-prototype
```

**2. Environment Setup:**
```bash
cp .env.example .env
# Edit .env with your configuration
```

**3. Install Dependencies:**
```bash
go mod download
go mod verify
```

**4. Start Services:**
```bash
# Using Docker Compose (recommended)
docker-compose up -d

# Or manually
make start-services
```

**5. Verify Deployment:**
```bash
# Health check
curl http://localhost:8080/health

# Test agent communication
curl -X POST http://localhost:8080/query \
  -H "Content-Type: application/json" \
  -d '{"query": "What is AI?"}'
```

#### Docker Configuration

**Dockerfile:**
```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o orchestrator ./cmd/orchestrator

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/orchestrator .
COPY --from=builder /app/config.yaml .

EXPOSE 8080
CMD ["./orchestrator"]
```

**docker-compose.yml:**
```yaml
version: '3.8'

services:
  orchestrator:
    build: .
    ports:
      - "8080:8080"
    environment:
      - ENVIRONMENT=development
    depends_on:
      - mcp-registry
      - vector-db

  research-agent:
    build: .
    command: ["./research-agent"]
    ports:
      - "9001:9001"
    depends_on:
      - mcp-registry

  mcp-registry:
    image: mcp-registry:latest
    ports:
      - "9000:9000"

  vector-db:
    image: chromadb/chroma:latest
    ports:
      - "8000:8000"
    volumes:
      - chroma_data:/chroma/chroma

volumes:
  chroma_data:
```

#### Development Tools

**Makefile:**
```makefile
.PHONY: build test run clean

build:
	go build -o bin/orchestrator ./cmd/orchestrator
	go build -o bin/research-agent ./cmd/research-agent
	go build -o bin/data-agent ./cmd/data-agent

test:
	go test ./...
	go test -bench=. ./...

run: build
	./bin/orchestrator

dev:
	air -c .air.toml

clean:
	rm -rf bin/

docker-build:
	docker build -t a2a-mcp-prototype .

docker-run:
	docker-compose up -d

docker-stop:
	docker-compose down
```

## 2️⃣4️⃣ Monitoring

### Logging and Observability

#### Logging Strategy

**Log Levels:**
- **DEBUG:** Detailed debugging information
- **INFO:** General operational information
- **WARN:** Warning conditions that don't prevent operation
- **ERROR:** Error conditions that may affect operation

**Structured Logging Format:**
```json
{
  "timestamp": "2024-01-01T12:00:00Z",
  "level": "info",
  "service": "orchestrator",
  "request_id": "uuid",
  "agent": "research_agent",
  "action": "delegation",
  "duration_ms": 150,
  "metadata": {
    "query": "Find AI trends",
    "target_agent": "research_agent"
  }
}
```

**Key Log Events:**
```go
// Agent lifecycle
logger.Info("agent_started", "agent", "orchestrator", "endpoint", cfg.Endpoint)
logger.Info("agent_stopped", "agent", "orchestrator", "uptime_ms", duration)

// A2A communication
logger.Info("agent_request_sent", 
    "from", "orchestrator", 
    "to", "research_agent",
    "task_id", taskID,
    "intent", "web_research")

logger.Info("agent_response_received",
    "task_id", taskID,
    "status", "completed",
    "duration_ms", duration)

// MCP operations
logger.Info("tool_discovered", "agent", "research_agent", "tool", "web_search")
logger.Info("tool_called", "agent", "research_agent", "tool", "web_search", "duration_ms", 1200)

// Errors
logger.Error("agent_request_failed",
    "task_id", taskID,
    "error", err,
    "retry_count", 2)
```

#### Metrics Collection

**Key Metrics:**
```go
// Request metrics
requests_total = prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "a2a_requests_total",
        Help: "Total number of A2A requests",
    },
    []string{"agent", "method", "status"},
)

request_duration = prometheus.NewHistogramVec(
    prometheus.HistogramOpts{
        Name: "a2a_request_duration_seconds",
        Help: "A2A request duration in seconds",
        Buckets: prometheus.DefBuckets,
    },
    []string{"agent", "method"},
)

// Tool metrics
tool_calls_total = prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "mcp_tool_calls_total",
        Help: "Total number of MCP tool calls",
    },
    []string{"agent", "tool", "status"},
)

// Agent metrics
active_tasks = prometheus.NewGaugeVec(
    prometheus.GaugeOpts{
        Name: "agent_active_tasks",
        Help: "Number of active tasks per agent",
    },
    []string{"agent"},
)
```

#### Health Checks

**Health Endpoints:**
```go
// /health
func HealthHandler(w http.ResponseWriter, r *http.Request) {
    status := HealthStatus{
        Status:    "healthy",
        Timestamp: time.Now(),
        Services: map[string]ServiceHealth{
            "mcp_registry": {Status: "healthy", ResponseTime: 50},
            "vector_db":    {Status: "healthy", ResponseTime: 20},
            "llm":          {Status: "healthy", ResponseTime: 200},
        },
    }
    json.NewEncoder(w).Encode(status)
}

// /ready
func ReadinessHandler(w http.ResponseWriter, r *http.Request) {
    if !isReady() {
        http.Error(w, "Service not ready", http.StatusServiceUnavailable)
        return
    }
    w.WriteHeader(http.StatusOK)
}
```

#### Distributed Tracing

**OpenTelemetry Integration:**
```go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/trace"
)

func (a *Agent) ProcessRequest(ctx context.Context, req Request) (Response, error) {
    ctx, span := otel.Tracer("agent").Start(ctx, "process_request")
    defer span.End()
    
    span.SetAttributes(
        attribute.String("agent.type", a.Type),
        attribute.String("request.id", req.ID),
        attribute.String("request.intent", req.Intent),
    )
    
    // Process request...
    
    return response, nil
}
```

## 2️⃣5️⃣ Security Basics

### Input Validation and Data Handling

#### Input Validation

**Request Validation:**
```go
type RequestValidator struct {
    maxQueryLength    int
    allowedIntents    []string
    maxPayloadSize    int64
}

func (v *RequestValidator) ValidateRequest(req AgentRequest) error {
    // Query length validation
    if len(req.Context.Query) > v.maxQueryLength {
        return errors.New("query too long")
    }
    
    // Intent validation
    if !contains(v.allowedIntents, req.Intent) {
        return errors.New("invalid intent")
    }
    
    // Payload size validation
    if req.Size() > v.maxPayloadSize {
        return errors.New("payload too large")
    }
    
    // Sanitize query to prevent injection
    req.Context.Query = sanitizeQuery(req.Context.Query)
    
    return nil
}

func sanitizeQuery(query string) string {
    // Remove potentially dangerous characters
    dangerous := []string{"<script>", "javascript:", "data:"}
    sanitized := query
    for _, d := range dangerous {
        sanitized = strings.ReplaceAll(sanitized, d, "")
    }
    return sanitized
}
```

**Tool Parameter Validation:**
```go
type ToolValidator struct {
    schemas map[string]jsonschema.Schema
}

func (v *ToolValidator) ValidateToolCall(toolName string, params map[string]interface{}) error {
    schema, exists := v.schemas[toolName]
    if !exists {
        return errors.New("unknown tool")
    }
    
    return schema.Validate(params)
}
```

#### Data Handling Policies

**Data Classification:**
- **Public:** Safe to log and cache
- **Internal:** Can be logged but not cached
- **Sensitive:** Never log, minimal processing
- **Secret:** Never process, reject immediately

**PII Redaction:**
```go
func redactPII(data string) string {
    // Email patterns
    emailRegex := regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Z|a-z]{2,}\b`)
    data = emailRegex.ReplaceAllString(data, "[REDACTED_EMAIL]")
    
    // Phone patterns
    phoneRegex := regexp.MustCompile(`\b\d{3}-\d{3}-\d{4}\b`)
    data = phoneRegex.ReplaceAllString(data, "[REDACTED_PHONE]")
    
    // SSN patterns
    ssnRegex := regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`)
    data = ssnRegex.ReplaceAllString(data, "[REDACTED_SSN]")
    
    return data
}
```

#### Rate Limiting

**Token Bucket Implementation:**
```go
type RateLimiter struct {
    tokens    map[string]*tokenBucket
    mutex     sync.RWMutex
    rate      float64
    burstSize int
}

type tokenBucket struct {
    tokens   float64
    lastTime time.Time
}

func (rl *RateLimiter) Allow(clientID string) bool {
    rl.mutex.Lock()
    defer rl.mutex.Unlock()
    
    bucket, exists := rl.tokens[clientID]
    if !exists {
        bucket = &tokenBucket{
            tokens:   float64(rl.burstSize),
            lastTime: time.Now(),
        }
        rl.tokens[clientID] = bucket
    }
    
    // Add tokens based on time elapsed
    now := time.Now()
    elapsed := now.Sub(bucket.lastTime).Seconds()
    bucket.tokens += elapsed * rl.rate
    bucket.lastTime = now
    
    if bucket.tokens >= 1.0 {
        bucket.tokens -= 1.0
        return true
    }
    
    return false
}
```

#### CORS Configuration

```go
func SetupCORS() func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            allowedOrigins := []string{
                "http://localhost:3000",
                "http://localhost:8080",
            }
            
            origin := r.Header.Get("Origin")
            if contains(allowedOrigins, origin) {
                w.Header().Set("Access-Control-Allow-Origin", origin)
                w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
                w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
            }
            
            if r.Method == "OPTIONS" {
                w.WriteHeader(http.StatusOK)
                return
            }
            
            next.ServeHTTP(w, r)
        })
    }
}
```

#### Security Headers

```go
func SecurityHeadersMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("X-Content-Type-Options", "nosniff")
        w.Header().Set("X-Frame-Options", "DENY")
        w.Header().Set("X-XSS-Protection", "1; mode=block")
        w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        w.Header().Set("Content-Security-Policy", "default-src 'self'")
        
        next.ServeHTTP(w, r)
    })
}
```

## 1️⃣8️⃣ Optional Real-World Scenario

**Use case:** AI Research Assistant Platform

**Agents:**
- Research
- Code
- Market analysis
- Financial analysis

**Integration:**
- Each exposed via MCP
- Orchestrated via A2A