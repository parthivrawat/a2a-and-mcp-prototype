// Server runs the MVP HTTP server: MCP endpoints, agent registry, and /query with SSE streaming.
// When config.mcp.enable_sse is true (default), GET /mcp/events streams agent and tool events;
// the same Hub is passed to the orchestrator so ProcessQuery emits reasoning, agent_call, and result events.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"strconv"
	"time"

	"mvp/agents"
	"mvp/cache"
	"mvp/config"
	"mvp/errhandling"
	"mvp/logging"
	"mvp/metrics"
	"mvp/mcp"
	"mvp/registry"
	"mvp/resilience"
	"mvp/security"
	"mvp/vector"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	configPath := flag.String("config", "config.yaml", "Path to config YAML (optional)")
	flag.Parse()

	if err := config.LoadEnv(); err != nil {
		log.Printf("LoadEnv: %v", err)
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Structured logging (level, format, request_id from config)
	appLogger := logging.New(logging.Config{
		Level:             cfg.Logging.Level,
		Format:            cfg.Logging.Format,
		IncludeRequestID:  cfg.Logging.IncludeRequestID,
	})
	appLogger.Info("server_starting", "config", *configPath)

	// Vector store and context manager for query enrichment and MCP vector_lookup
	dim := cfg.VectorDB.EmbeddingDimension
	if dim <= 0 {
		dim = 1536
	}
	store := vector.NewInMemoryStore(dim)
	embedder := vector.NewMockEmbedder(dim)
	contextCache := &cache.ContextCacheAdapter{Cache: cache.NewMemoryCache(500)}
	ctxMgr := vector.NewContextManager(vector.ContextManagerConfig{
		Store:            store,
		Embedder:         embedder,
		MaxContextLength: cfg.VectorDB.MaxContextLength,
		Cache:            contextCache,
		CacheTTLSeconds:  300,
	})

	// MCP tool server
	reg := mcp.NewRegistry()
	mcp.RegisterDefaultTools(reg)
	reg.Unregister("vector_lookup")
	reg.Register(mcp.VectorLookupTool{Store: store, Embedder: embedder})

	var hub *mcp.Hub
	if cfg.MCP.EnableSSE {
		hub = mcp.NewHub()
	}
	srv := mcp.NewServer(reg)
	srv.Hub = hub
	// Timeout and resilience for MCP tool invocations
	if cfg.MCP.TimeoutMs > 0 {
		srv.InvokeTimeout = time.Duration(cfg.MCP.TimeoutMs) * time.Millisecond
	}
	retryCfg := resilience.RetryConfigFromMillis(cfg.MCP.RetryAttempts, cfg.MCP.RetryDelayMs, cfg.MCP.MaxRetryDelayMs)
	if retryCfg.MaxAttempts > 1 {
		cbCfg := resilience.CircuitBreakerConfig{
			FailureThreshold:  cfg.Resilience.CircuitBreaker.FailureThreshold,
			SuccessThreshold:  cfg.Resilience.CircuitBreaker.SuccessThreshold,
			OpenTimeout:       time.Duration(cfg.Resilience.CircuitBreaker.OpenTimeoutSec) * time.Second,
			HalfOpenMaxCalls:  cfg.Resilience.CircuitBreaker.HalfOpenMaxCalls,
		}
		cb := resilience.NewCircuitBreaker(cbCfg)
		srv.InvokeRunner = makeInvokeRunner(retryCfg, cb)
	}

	// Agent registry (no health checker for this server)
	agentReg := registry.New(nil)

	// Orchestrator with same Hub so query processing emits SSE events
	logAdapter := &logging.Adapter{Logger: appLogger.With("component", "orchestrator"), Prefix: "[orchestrator] "}
	base := agents.NewBase(
		"orchestrator",
		cfg.Agents.Orchestrator.Endpoint,
		cfg.Agents.Orchestrator.Capabilities,
		logAdapter,
	)
	var eventEmitter mcp.EventEmitter
	if hub != nil {
		eventEmitter = hub
	}
	orch := agents.NewOrchestrator(
		base,
		cfg.Agents.Research.Endpoint,
		cfg.Agents.Data.Endpoint,
		eventEmitter,
		ctxMgr,
	)
	if err := orch.Start(); err != nil {
		log.Fatalf("orchestrator start: %v", err)
	}
	orch.SetMetricsRecorder(metrics.RecordAgentDelegation)

	// Tool invocation metrics (after each MCP /mcp/invoke)
	srv.InvokeObserver = metrics.RecordToolInvocation

	mux := http.NewServeMux()
	// Health check endpoints (for containers and load balancers)
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /ready", handleReady)
	mux.Handle("GET /metrics", promhttp.Handler())
	mux.Handle("/mcp/", srv.Handler())
	timeoutCfg := resilience.TimeoutConfigFromMillis(cfg.Server.ReadTimeoutMs, cfg.MCP.TimeoutMs, 0, 0)
	mux.HandleFunc("POST /query", handleQuery(orch, timeoutCfg, appLogger))
	mux.Handle("/", agentReg.Handler())

	// Middleware chain (outer first): logging (request_id + perf) -> metrics -> security -> app
	handler := http.Handler(mux)
	handler = logging.Middleware(appLogger)(handler)
	handler = metrics.Middleware(handler)
	handler = security.RequestValidation(security.ValidationConfig{
		MaxBodyBytes:    cfg.Security.MaxBodyBytes,
		RequireJSONPost: cfg.Security.RequireJSONPost,
	})(handler)
	if cfg.Security.RateLimitEnabled {
		handler = security.RateLimit(security.NewTokenBucket(cfg.Security.RateLimitRPS, cfg.Security.RateLimitBurst))(handler)
	}
	handler = security.SecurityHeaders(security.HeadersConfig{
		CORSOrigins:      cfg.Security.CORSOrigins,
		CORSAllowMethods: cfg.Security.CORSAllowMethods,
		CORSAllowHeaders: cfg.Security.CORSAllowHeaders,
		CSP:              cfg.Security.CSP,
	})(handler)

	addr := cfg.Server.Host + ":" + strconv.Itoa(cfg.Server.Port)
	httpSrv := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeoutMs) * time.Millisecond,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeoutMs) * time.Millisecond,
	}
	appLogger.Info("listening", "addr", addr, "mcp_sse", cfg.MCP.EnableSSE)
	if err := httpSrv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// makeInvokeRunner returns an MCP invoke runner that applies circuit breaker then retry with exponential backoff.
func makeInvokeRunner(retry resilience.RetryConfig, cb *resilience.CircuitBreaker) mcp.InvokeRunnerFunc {
	return func(ctx context.Context, tool mcp.Tool, args map[string]any) ([]mcp.ContentItem, bool, error) {
		var content []mcp.ContentItem
		var isErr bool
		err := cb.Do(ctx, func() error {
			return retry.Do(ctx, func() error {
				var runErr error
				content, isErr, runErr = tool.Invoke(ctx, args)
				return runErr
			})
		})
		if err != nil {
			return nil, true, err
		}
		return content, isErr, nil
	}
}

// handleHealth returns 200 OK for liveness probes (e.g. Docker, Kubernetes).
func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

// handleReady returns 200 OK when the server is ready to accept traffic (readiness probe).
func handleReady(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ready"}`))
}

type queryRequest struct {
	Text      string `json:"text"`
	SessionID string `json:"session_id"`
}

type queryResponse struct {
	Text   string `json:"text"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

func handleQuery(orch *agents.Orchestrator, timeoutCfg resilience.TimeoutConfig, appLogger *logging.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = strconv.FormatInt(time.Now().UnixNano(), 36)
		}
		ctx := logging.WithRequestID(r.Context(), requestID)
		logger := appLogger.WithRequestID(ctx).With("component", "query")
		logAdapter := &logging.Adapter{Logger: logger, Prefix: "[query] "}

		var req queryRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			ce := errhandling.NewValidation("invalid JSON", err)
			errhandling.LogError(logAdapter, ce, "request_id", requestID)
			errhandling.WriteErrorResponse(w, ce, requestID)
			return
		}
		if req.Text == "" {
			ce := errhandling.NewValidation("text is required", nil)
			errhandling.WriteErrorResponse(w, ce, requestID)
			return
		}
		ctx, cancel := timeoutCfg.WithRequestTimeout(ctx)
		defer cancel()

		start := time.Now()
		resp, err := orch.ProcessQuery(ctx, &agents.Query{
			Text:      req.Text,
			SessionID: req.SessionID,
		})
		duration := time.Since(start)
		status := "failed"
		if resp != nil {
			status = resp.Status
		}
		logger.LogOperation(ctx, "query", duration, err, "session_id", req.SessionID, "status", status)
		metrics.RecordQuery(status, duration)

		if err != nil {
			ce := errhandling.Classify(err, errhandling.KindInternal, "query processing failed")
			if resilience.IsTimeoutError(err) {
				ce = errhandling.NewTimeout("request timed out", err)
			}
			errhandling.LogError(logAdapter, ce, "request_id", requestID)
			errhandling.WriteErrorResponse(w, ce, requestID)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(queryResponse{
			Text:   resp.Text,
			Status: resp.Status,
			Error:  resp.Error,
		})
	}
}

