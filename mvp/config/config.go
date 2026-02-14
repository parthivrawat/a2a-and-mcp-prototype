// Package config provides configuration loading and validation for the MVP.
package config

// Config holds the full application configuration.
// It can be loaded from config.yaml and overridden by environment variables.
type Config struct {
	Server     ServerConfig      `yaml:"server"`
	Agents     AgentsConfig      `yaml:"agents"`
	MCP        MCPConfig         `yaml:"mcp"`
	VectorDB   VectorDBConfig    `yaml:"vector_db"`
	Logging    LoggingConfig     `yaml:"logging"`
	Resilience ResilienceConfig `yaml:"resilience"`
	Security   SecurityConfig    `yaml:"security"`
}

// SecurityConfig holds validation, headers, and rate limit settings.
type SecurityConfig struct {
	// Request validation
	MaxBodyBytes     int  `yaml:"max_body_bytes"`     // max request body size (default 1MB)
	RequireJSONPost  bool `yaml:"require_json_post"`  // require Content-Type application/json for POST with body (default true)
	// Security headers and CORS
	CORSOrigins      []string `yaml:"cors_origins"`       // allowed origins; empty = no CORS
	CORSAllowMethods []string `yaml:"cors_allow_methods"` // default: GET, POST, OPTIONS
	CORSAllowHeaders []string `yaml:"cors_allow_headers"`  // default: Content-Type, X-Request-ID
	CSP              string   `yaml:"csp"`                // Content-Security-Policy; empty = default restrictive
	// Rate limiting
	RateLimitEnabled bool `yaml:"rate_limit_enabled"` // enable rate limiting (default false)
	RateLimitRPS     int  `yaml:"rate_limit_rps"`     // requests per second per client (default 100)
	RateLimitBurst   int  `yaml:"rate_limit_burst"`   // burst size (default 150)
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Port           int    `yaml:"port"`
	Host           string `yaml:"host"`
	ReadTimeoutMs  int    `yaml:"read_timeout_ms"`
	WriteTimeoutMs int    `yaml:"write_timeout_ms"`
}

// AgentsConfig holds agent endpoint and capability settings.
type AgentsConfig struct {
	Orchestrator AgentEntry `yaml:"orchestrator"`
	Research     AgentEntry `yaml:"research"`
	Data         AgentEntry `yaml:"data"`
}

// AgentEntry describes a single agent's config.
type AgentEntry struct {
	Endpoint            string   `yaml:"endpoint"`
	MaxConcurrentTasks  int      `yaml:"max_concurrent_tasks,omitempty"`
	Capabilities        []string `yaml:"capabilities,omitempty"`
}

// MCPConfig holds MCP client/server settings.
type MCPConfig struct {
	TimeoutMs      int  `yaml:"timeout_ms"`
	RetryAttempts  int  `yaml:"retry_attempts"`
	RetryDelayMs   int  `yaml:"retry_delay_ms"`
	MaxRetryDelayMs int `yaml:"max_retry_delay_ms"`
	// EnableSSE enables Server-Sent Events at GET /mcp/events when true (default true).
	EnableSSE bool `yaml:"enable_sse"`
}

// ResilienceConfig holds circuit breaker and timeout validation (optional).
type ResilienceConfig struct {
	CircuitBreaker CircuitBreakerConfig `yaml:"circuit_breaker"`
}

// CircuitBreakerConfig holds circuit breaker thresholds (used for MCP/external calls).
type CircuitBreakerConfig struct {
	FailureThreshold  uint `yaml:"failure_threshold"`  // failures before open (default 5)
	SuccessThreshold  uint `yaml:"success_threshold"` // successes in half-open to close (default 1)
	OpenTimeoutSec    int  `yaml:"open_timeout_sec"`  // seconds before trying half-open (default 30)
	HalfOpenMaxCalls  uint `yaml:"half_open_max_calls"` // max concurrent in half-open (default 1)
}

// VectorDBConfig holds vector store settings.
type VectorDBConfig struct {
	Type               string `yaml:"type"`
	EmbeddingDimension int    `yaml:"embedding_dimension"`
	MaxContextLength   int    `yaml:"max_context_length"`
	Endpoint           string `yaml:"-"` // from env
	APIKey             string `yaml:"-"` // from env
}

// LoggingConfig holds logging settings.
type LoggingConfig struct {
	Level             string `yaml:"level"`
	Format            string `yaml:"format"`
	IncludeRequestID  bool   `yaml:"include_request_id"`
}
