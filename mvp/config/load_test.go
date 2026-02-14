package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_fromFile(t *testing.T) {
	// Load from repo's config.yaml (relative to test run from mvp/)
	configPath := filepath.Join("..", "config.yaml")
	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load from file: %v", err)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("expected server.port 8080, got %d", cfg.Server.Port)
	}
	if cfg.Server.Host != "localhost" {
		t.Errorf("expected server.host localhost, got %s", cfg.Server.Host)
	}
	if cfg.Agents.Orchestrator.Endpoint == "" {
		t.Error("orchestrator endpoint should be set")
	}
	if !cfg.MCP.EnableSSE {
		t.Error("expected mcp.enable_sse true from config.yaml")
	}
}

func TestLoad_envOverride(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("HOST", "0.0.0.0")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("HOST")
	}()

	configPath := filepath.Join("..", "config.yaml")
	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load with env override: %v", err)
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("expected port 9090 from env, got %d", cfg.Server.Port)
	}
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("expected host 0.0.0.0 from env, got %s", cfg.Server.Host)
	}
}

func TestLoad_sseEnvOverride(t *testing.T) {
	os.Setenv("MCP_SSE_ENABLED", "false")
	defer os.Unsetenv("MCP_SSE_ENABLED")

	configPath := filepath.Join("..", "config.yaml")
	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.MCP.EnableSSE {
		t.Error("expected enable_sse false from MCP_SSE_ENABLED=false")
	}
}

func TestLoadEnv_noFile(t *testing.T) {
	err := LoadEnv(".env.missing")
	if err != nil {
		t.Errorf("LoadEnv with missing file should not error: %v", err)
	}
}

func TestValidateRequiredEnv(t *testing.T) {
	os.Setenv("TEST_VAR_ONE", "x")
	defer os.Unsetenv("TEST_VAR_ONE")

	missing := ValidateRequiredEnv([]string{"TEST_VAR_ONE", "TEST_VAR_MISSING"})
	if len(missing) != 1 || missing[0] != "TEST_VAR_MISSING" {
		t.Errorf("expected [TEST_VAR_MISSING], got %v", missing)
	}
}
