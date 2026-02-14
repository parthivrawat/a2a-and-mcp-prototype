package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"

	"mvp/resilience"
)

// Load reads configuration from the given YAML file path and applies
// environment variable overrides. If configPath is empty, only env is used.
// Call LoadEnv() before Load() to load .env file (e.g. in main).
func Load(configPath string) (*Config, error) {
	cfg := &Config{}
	if configPath != "" {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("read config file: %w", err)
		}
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parse config yaml: %w", err)
		}
	}
	applyEnvOverrides(cfg)
	if err := validate(cfg); err != nil {
		return nil, fmt.Errorf("config validation: %w", err)
	}
	return cfg, nil
}

// LoadEnv loads variables from .env file. Safe to call if .env is missing.
// Typically called at startup before Load().
func LoadEnv(paths ...string) error {
	if len(paths) == 0 {
		paths = []string{".env"}
	}
	for _, p := range paths {
		_ = godotenv.Load(p)
	}
	return nil
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.Server.Port = p
		}
	}
	if v := os.Getenv("HOST"); v != "" {
		cfg.Server.Host = v
	}
	if v := os.Getenv("ORCHESTRATOR_ENDPOINT"); v != "" {
		cfg.Agents.Orchestrator.Endpoint = v
	}
	if v := os.Getenv("RESEARCH_AGENT_ENDPOINT"); v != "" {
		cfg.Agents.Research.Endpoint = v
	}
	if v := os.Getenv("DATA_AGENT_ENDPOINT"); v != "" {
		cfg.Agents.Data.Endpoint = v
	}
	if v := os.Getenv("MCP_TIMEOUT_MS"); v != "" {
		if ms, err := strconv.Atoi(v); err == nil {
			cfg.MCP.TimeoutMs = ms
		}
	}
	if v := os.Getenv("MCP_SSE_ENABLED"); v != "" {
		cfg.MCP.EnableSSE = strings.EqualFold(v, "true") || v == "1"
	}
	if v := os.Getenv("VECTOR_DB_TYPE"); v != "" {
		cfg.VectorDB.Type = v
	}
	if v := os.Getenv("VECTOR_DB_ENDPOINT"); v != "" {
		cfg.VectorDB.Endpoint = v
	}
	if v := os.Getenv("VECTOR_DB_API_KEY"); v != "" {
		cfg.VectorDB.APIKey = v
	}
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		cfg.Logging.Level = v
	}
	if v := os.Getenv("LOG_FORMAT"); v != "" {
		cfg.Logging.Format = v
	}
	// Security
	if v := os.Getenv("SECURITY_MAX_BODY_BYTES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Security.MaxBodyBytes = n
		}
	}
	if v := os.Getenv("SECURITY_REQUIRE_JSON_POST"); v != "" {
		cfg.Security.RequireJSONPost = strings.EqualFold(v, "true") || v == "1"
	}
	if v := os.Getenv("CORS_ORIGINS"); v != "" {
		cfg.Security.CORSOrigins = strings.Split(v, ",")
		for i := range cfg.Security.CORSOrigins {
			cfg.Security.CORSOrigins[i] = strings.TrimSpace(cfg.Security.CORSOrigins[i])
		}
	}
	if v := os.Getenv("RATE_LIMIT_ENABLED"); v != "" {
		cfg.Security.RateLimitEnabled = strings.EqualFold(v, "true") || v == "1"
	}
	if v := os.Getenv("RATE_LIMIT_RPS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Security.RateLimitRPS = n
		}
	}
	if v := os.Getenv("RATE_LIMIT_BURST"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Security.RateLimitBurst = n
		}
	}
}

// validate checks required fields and value constraints.
func validate(cfg *Config) error {
	if cfg.Server.Port <= 0 || cfg.Server.Port > 65535 {
		return fmt.Errorf("server.port must be 1-65535, got %d", cfg.Server.Port)
	}
	if cfg.Server.Host == "" {
		return fmt.Errorf("server.host is required")
	}
	if cfg.Agents.Orchestrator.Endpoint == "" {
		return fmt.Errorf("agents.orchestrator.endpoint is required")
	}
	allowedLogLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !allowedLogLevels[cfg.Logging.Level] {
		return fmt.Errorf("logging.level must be one of debug|info|warn|error, got %q", cfg.Logging.Level)
	}
	allowedLogFormats := map[string]bool{"json": true, "text": true}
	if !allowedLogFormats[cfg.Logging.Format] {
		return fmt.Errorf("logging.format must be json or text, got %q", cfg.Logging.Format)
	}
	// Timeout configuration validation (100ms to 5min)
	if cfg.Server.ReadTimeoutMs != 0 && (cfg.Server.ReadTimeoutMs < 100 || cfg.Server.ReadTimeoutMs > 300000) {
		return fmt.Errorf("server.read_timeout_ms must be 100-300000, got %d", cfg.Server.ReadTimeoutMs)
	}
	if cfg.Server.WriteTimeoutMs != 0 && (cfg.Server.WriteTimeoutMs < 100 || cfg.Server.WriteTimeoutMs > 300000) {
		return fmt.Errorf("server.write_timeout_ms must be 100-300000, got %d", cfg.Server.WriteTimeoutMs)
	}
	if cfg.MCP.TimeoutMs != 0 && (cfg.MCP.TimeoutMs < 100 || cfg.MCP.TimeoutMs > 300000) {
		return fmt.Errorf("mcp.timeout_ms must be 100-300000, got %d", cfg.MCP.TimeoutMs)
	}
	tc := resilience.TimeoutConfigFromMillis(
		cfg.Server.ReadTimeoutMs,
		cfg.MCP.TimeoutMs,
		0,
		0,
	)
	if err := resilience.ValidateTimeoutConfig(tc); err != nil {
		return err
	}
	// Default resilience circuit breaker if not set
	if cfg.Resilience.CircuitBreaker.FailureThreshold == 0 {
		cfg.Resilience.CircuitBreaker.FailureThreshold = 5
	}
	if cfg.Resilience.CircuitBreaker.SuccessThreshold == 0 {
		cfg.Resilience.CircuitBreaker.SuccessThreshold = 1
	}
	if cfg.Resilience.CircuitBreaker.OpenTimeoutSec <= 0 {
		cfg.Resilience.CircuitBreaker.OpenTimeoutSec = 30
	}
	if cfg.Resilience.CircuitBreaker.HalfOpenMaxCalls == 0 {
		cfg.Resilience.CircuitBreaker.HalfOpenMaxCalls = 1
	}
	// Security defaults
	if cfg.Security.MaxBodyBytes <= 0 {
		cfg.Security.MaxBodyBytes = 1 << 20 // 1MB
	}
	if cfg.Security.RateLimitRPS <= 0 {
		cfg.Security.RateLimitRPS = 100
	}
	if cfg.Security.RateLimitBurst <= 0 {
		cfg.Security.RateLimitBurst = 150
	}
	return nil
}

// ValidateRequiredEnv checks that all required environment variable names
// are set and non-empty. Returns a list of missing variable names.
func ValidateRequiredEnv(required []string) []string {
	var missing []string
	for _, name := range required {
		if os.Getenv(name) == "" {
			missing = append(missing, name)
		}
	}
	return missing
}

// DefaultRequiredEnv returns the list of environment variables that are
// typically required for production. Use with ValidateRequiredEnv.
func DefaultRequiredEnv() []string {
	return []string{
		"PORT",
		"HOST",
		"ORCHESTRATOR_ENDPOINT",
		"RESEARCH_AGENT_ENDPOINT",
		"DATA_AGENT_ENDPOINT",
		"LOG_LEVEL",
		"LOG_FORMAT",
	}
}
