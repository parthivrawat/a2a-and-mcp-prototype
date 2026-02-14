// Package config implements configuration management for the A2A + MCP system,
// supporting YAML files, environment variables, validation, and defaults.
//
// # Overview
//
// This package provides a flexible configuration system that:
//   - Loads configuration from YAML files
//   - Overrides with environment variables
//   - Validates configuration values
//   - Provides sensible defaults
//   - Supports multiple environments (dev, staging, prod)
//
// # Configuration Sources
//
// Configuration is loaded in priority order (highest to lowest):
//  1. Environment variables (highest priority)
//  2. config.yaml file
//  3. Default values (lowest priority)
//
// This allows:
//   - Development: Use config.yaml with local settings
//   - Production: Override with environment variables
//   - Testing: Use defaults or custom config files
//
// # Core Components
//
// Config: Main configuration structure
//   - Server: HTTP server settings (port, host, timeouts)
//   - Agents: Agent endpoints and capabilities
//   - MCP: MCP protocol settings (timeout, retry, SSE)
//   - Resilience: Circuit breaker and retry configuration
//   - VectorDB: Vector store settings (type, dimension, context length)
//   - Logging: Log level, format, request ID tracking
//
// LoadEnv(): Loads .env file into environment
//   - Reads .env file from current directory
//   - Sets environment variables
//   - Idempotent (safe to call multiple times)
//   - Returns error if .env file doesn't exist (non-fatal)
//
// Load(path): Loads and validates configuration
//   - Reads YAML file from specified path
//   - Applies environment variable overrides
//   - Validates all settings
//   - Returns fully populated Config struct
//
// # Design Decisions
//
// 1. YAML for Structure: YAML chosen for configuration files because:
//   - Human-readable and editable
//   - Supports nested structures
//   - Comments for documentation
//   - Standard in Go ecosystem
//   - Better than JSON for configuration
//
// 2. Environment Variable Override: Allows environment-based configuration for:
//   - 12-factor app compliance
//   - Container/cloud deployment
//   - Secret management (API keys, passwords)
//   - Environment-specific settings
//
// 3. Validation at Load Time: Fail-fast approach:
//   - Catches configuration errors early
//   - Prevents runtime failures
//   - Clear error messages
//   - Ensures valid state
//
// 4. Sensible Defaults: Reduces configuration burden:
//   - Works out-of-box for development
//   - Explicit overrides only when needed
//   - Documented in code
//   - Consistent behavior
//
// 5. Separate .env File: Keeps secrets out of version control:
//   - .env in .gitignore
//   - .env.example as template
//   - Local development convenience
//   - Production uses real environment variables
//
// # Configuration Structure
//
// config.yaml example:
//
//	server:
//	  port: 8080
//	  host: "localhost"
//	  read_timeout_ms: 30000
//	  write_timeout_ms: 30000
//
//	agents:
//	  orchestrator:
//	    endpoint: "http://localhost:8080"
//	    max_concurrent_tasks: 10
//	  research:
//	    endpoint: "http://localhost:9001"
//	    capabilities: ["web_search", "summarization"]
//
//	mcp:
//	  timeout_ms: 30000
//	  retry_attempts: 3
//	  retry_delay_ms: 1000
//	  max_retry_delay_ms: 30000
//	  enable_sse: true
//
//	resilience:
//	  circuit_breaker:
//	    failure_threshold: 5
//	    success_threshold: 1
//	    open_timeout_sec: 30
//
//	vector_db:
//	  type: "in_memory"
//	  embedding_dimension: 1536
//	  max_context_length: 4000
//
//	logging:
//	  level: "info"
//	  format: "json"
//	  include_request_id: true
//
// # Environment Variables
//
// Environment variables override YAML settings:
//
//	# Server
//	PORT=8080
//	HOST=localhost
//
//	# Agents
//	ORCHESTRATOR_ENDPOINT=http://localhost:8080
//	RESEARCH_AGENT_ENDPOINT=http://localhost:9001
//	DATA_AGENT_ENDPOINT=http://localhost:9002
//
//	# MCP
//	MCP_TIMEOUT_MS=30000
//	MCP_REGISTRY_ENDPOINT=http://localhost:9000
//
//	# Vector DB
//	VECTOR_DB_TYPE=in_memory
//	VECTOR_DB_ENDPOINT=http://localhost:8000
//	VECTOR_DB_API_KEY=your_api_key
//
//	# LLM (future)
//	LLM_PROVIDER=openai
//	LLM_API_KEY=your_api_key
//	LLM_MODEL=gpt-4
//
//	# Logging
//	LOG_LEVEL=info
//	LOG_FORMAT=json
//
// # Usage Example
//
//	// Load configuration
//	if err := config.LoadEnv(); err != nil {
//	    log.Printf("No .env file: %v", err)
//	}
//
//	cfg, err := config.Load("config.yaml")
//	if err != nil {
//	    log.Fatalf("Failed to load config: %v", err)
//	}
//
//	// Use configuration
//	server := &http.Server{
//	    Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
//	    ReadTimeout:  time.Duration(cfg.Server.ReadTimeoutMs) * time.Millisecond,
//	    WriteTimeout: time.Duration(cfg.Server.WriteTimeoutMs) * time.Millisecond,
//	}
//
// # Validation Rules
//
// Configuration validation ensures:
//   - Port numbers are valid (1-65535)
//   - Timeouts are reasonable (100ms - 5min)
//   - Required fields are present
//   - Enum values are valid
//   - Numeric values are in acceptable ranges
//
// Validation errors are descriptive:
//   - "server.port must be between 1 and 65535"
//   - "mcp.timeout_ms must be at least 100"
//   - "logging.level must be one of: debug, info, warn, error"
//
// # Default Values
//
// Default configuration when not specified:
//   - Server port: 8080
//   - Server host: localhost
//   - Timeouts: 30 seconds
//   - MCP retry attempts: 3
//   - Circuit breaker threshold: 5 failures
//   - Vector dimension: 1536
//   - Log level: info
//   - Log format: json
//
// # Multiple Environments
//
// Support different environments:
//
//	# Development
//	config.Load("config.yaml")
//
//	# Staging
//	config.Load("config.staging.yaml")
//
//	# Production
//	config.Load("config.prod.yaml")
//
//	# Or use ENVIRONMENT variable
//	env := os.Getenv("ENVIRONMENT")
//	config.Load(fmt.Sprintf("config.%s.yaml", env))
//
// # Secret Management
//
// Best practices for secrets:
//   - Never commit secrets to version control
//   - Use .env for local development
//   - Use environment variables in production
//   - Consider secret management tools (Vault, AWS Secrets Manager)
//   - Rotate secrets regularly
//
// Example .env (never commit):
//
//	LLM_API_KEY=sk-proj-abc123...
//	VECTOR_DB_API_KEY=vdb-xyz789...
//	DATABASE_PASSWORD=secure-password
//
// # Thread Safety
//
// Config struct is immutable after loading:
//   - Safe to read from multiple goroutines
//   - No synchronization needed
//   - Create once at startup
//   - Pass by value or pointer
//
// # Testing
//
// Comprehensive test coverage:
//   - load_test.go: Configuration loading and validation
//   - Tests YAML parsing
//   - Tests environment variable override
//   - Tests validation rules
//   - Tests default values
//
// # Integration Points
//
// Config integrates with:
//   - Server: HTTP server settings
//   - Agents: Endpoint configuration
//   - MCP: Protocol settings
//   - Resilience: Timeout and retry configuration
//   - Vector: Store configuration
//
// # Best Practices
//
// 1. Use .env.example: Provide template for required variables
// 2. Validate early: Load config at startup, fail fast
// 3. Document settings: Add comments in config.yaml
// 4. Use defaults: Minimize required configuration
// 5. Separate secrets: Keep sensitive data in environment
// 6. Version config files: Track configuration changes
//
// # Future Enhancements
//
// - Dynamic configuration reload
// - Configuration versioning
// - Schema validation with JSON Schema
// - Configuration encryption
// - Remote configuration (etcd, Consul)
// - Configuration profiles
// - Feature flags integration
// - Configuration audit logging
package config
