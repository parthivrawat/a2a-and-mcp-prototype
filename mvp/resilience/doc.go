// Package resilience implements fault tolerance patterns for distributed systems,
// providing retry logic, circuit breakers, and timeout management.
//
// # Overview
//
// This package provides three complementary resilience patterns that work together
// to build robust, fault-tolerant distributed systems:
//   - Retry: Automatic retry with exponential backoff for transient failures
//   - Circuit Breaker: Prevents cascade failures by failing fast when services are down
//   - Timeout: Bounds operation duration to prevent resource exhaustion
//
// # Core Components
//
// RetryConfig: Configurable retry behavior
//   - MaxAttempts: Total retry attempts (default 3)
//   - InitialDelay: First retry delay (default 100ms)
//   - MaxDelay: Maximum delay cap (default 30s)
//   - BackoffMultiplier: Exponential growth factor (default 2)
//   - RetryIf: Custom retry condition (default: retryable errors)
//
// CircuitBreaker: Fail-fast pattern for unstable services
//   - States: Closed (normal), Open (failing), Half-Open (testing)
//   - FailureThreshold: Failures before opening (default 5)
//   - SuccessThreshold: Successes to close from half-open (default 1)
//   - OpenTimeout: Duration before testing recovery (default 30s)
//   - HalfOpenMaxCalls: Concurrent calls in half-open (default 1)
//
// TimeoutConfig: Operation timeout management
//   - Request: Overall request timeout (default 30s)
//   - MCP: MCP tool invocation timeout (default 15s)
//   - Agent: Agent-to-agent call timeout (default 15s)
//   - Enrich: Context enrichment timeout (default 5s)
//
// # Design Decisions
//
// 1. Exponential Backoff: Retry delays grow exponentially to:
//   - Reduce load on failing services
//   - Allow time for recovery
//   - Prevent thundering herd problem
//   - Balance responsiveness and stability
//
// 2. Circuit Breaker States: Three-state model provides:
//   - Closed: Normal operation, tracks failures
//   - Open: Fails immediately, prevents cascade
//   - Half-Open: Tests recovery with limited traffic
//   - Clear state transitions and behavior
//
// 3. Separate Timeout Types: Different operations have different characteristics:
//   - User requests: Longer timeout (30s) for complex operations
//   - Tool calls: Medium timeout (15s) for external services
//   - Context enrichment: Short timeout (5s) for optional enhancement
//
// 4. Context-Based Cancellation: Uses Go contexts for:
//   - Propagating cancellation through call stack
//   - Respecting parent timeouts
//   - Clean resource cleanup
//   - Standard Go idiom
//
// 5. Integration with Error Classification: Works with errhandling package:
//   - Retry only retryable errors (timeout, unavailable, rate limit)
//   - Skip retry for permanent failures (validation, not found)
//   - Proper error propagation
//
// 6. Non-Blocking Circuit Breaker: Uses atomic operations for:
//   - Lock-free state checks in hot path
//   - Minimal performance overhead
//   - High concurrency support
//
// # Retry Pattern
//
// Exponential backoff formula:
//
//	delay = InitialDelay * (BackoffMultiplier ^ attempt)
//	capped at MaxDelay
//
// Example progression (100ms initial, 2x multiplier, 30s max):
//
//	Attempt 1: 100ms
//	Attempt 2: 200ms
//	Attempt 3: 400ms
//	Attempt 4: 800ms
//	Attempt 5: 1.6s
//	...
//	Attempt 15: 30s (capped)
//
// # Circuit Breaker State Machine
//
//	Closed --[failure_threshold]--> Open
//	Open --[open_timeout]--> Half-Open
//	Half-Open --[success_threshold]--> Closed
//	Half-Open --[any failure]--> Open
//
// State behaviors:
//   - Closed: All requests pass through, failures counted
//   - Open: All requests fail immediately with ErrCircuitOpen
//   - Half-Open: Limited requests pass through for testing
//
// # Usage Examples
//
// Retry with exponential backoff:
//
//	retry := resilience.DefaultRetryConfig()
//	err := retry.Do(ctx, func() error {
//	    return callExternalService()
//	})
//
// Circuit breaker:
//
//	cb := resilience.NewCircuitBreaker(resilience.DefaultCircuitBreakerConfig())
//	err := cb.Do(ctx, func() error {
//	    return callUnstableService()
//	})
//
// Timeout management:
//
//	timeouts := resilience.DefaultTimeoutConfig()
//	ctx, cancel := timeouts.WithMCPTimeout(ctx)
//	defer cancel()
//	result, err := invokeTool(ctx, toolName, args)
//
// Combined patterns:
//
//	// Wrap tool invocation with retry + circuit breaker + timeout
//	func invokeToolWithResilience(ctx context.Context, tool Tool, args map[string]any) error {
//	    timeouts := resilience.DefaultTimeoutConfig()
//	    ctx, cancel := timeouts.WithMCPTimeout(ctx)
//	    defer cancel()
//
//	    retry := resilience.DefaultRetryConfig()
//	    return retry.Do(ctx, func() error {
//	        return circuitBreaker.Do(ctx, func() error {
//	            _, _, err := tool.Invoke(ctx, args)
//	            return err
//	        })
//	    })
//	}
//
// # Integration with MCP Server
//
// The MCP server uses resilience patterns:
//
//	server := mcp.NewServer(registry)
//	server.InvokeTimeout = 15 * time.Second
//	server.InvokeRunner = func(ctx context.Context, tool Tool, args map[string]any) ([]ContentItem, bool, error) {
//	    retry := resilience.DefaultRetryConfig()
//	    var content []ContentItem
//	    var isErr bool
//	    err := retry.Do(ctx, func() error {
//	        var e error
//	        content, isErr, e = tool.Invoke(ctx, args)
//	        return e
//	    })
//	    return content, isErr, err
//	}
//
// # Thread Safety
//
// All components are thread-safe:
//   - RetryConfig: Stateless, safe for concurrent use
//   - CircuitBreaker: Uses atomic operations and mutex
//   - TimeoutConfig: Stateless, safe for concurrent use
//   - Multiple goroutines can use same instances
//
// # Performance Considerations
//
// - Retry adds latency (sum of delays + operation time)
// - Circuit breaker has minimal overhead (~nanoseconds)
// - Timeouts use Go's context mechanism (efficient)
// - Consider retry budget to limit total retry time
// - Monitor circuit breaker state transitions
//
// # Testing
//
// Comprehensive test coverage:
//   - retry_test.go: Retry logic and backoff
//   - circuitbreaker_test.go: State transitions and concurrency
//   - timeout_test.go: Timeout behavior and validation
//   - Tests use time mocking for deterministic behavior
//
// # Observability
//
// Key metrics to monitor:
//   - Retry attempts per operation
//   - Circuit breaker state (closed/open/half-open)
//   - Timeout frequency by operation type
//   - Success rate after retries
//   - Circuit breaker trip frequency
//
// # Best Practices
//
// 1. Set appropriate timeouts: Balance responsiveness and success rate
// 2. Configure retry limits: Prevent infinite retry loops
// 3. Use circuit breakers for external services: Protect from cascade failures
// 4. Monitor and alert: Track resilience pattern effectiveness
// 5. Test failure scenarios: Verify resilience under load
// 6. Combine patterns judiciously: Retry + circuit breaker + timeout
//
// # Future Enhancements
//
// - Adaptive retry delays based on service health
// - Bulkhead pattern for resource isolation
// - Rate limiting integration
// - Metrics and tracing integration
// - Retry budget enforcement
// - Circuit breaker per-endpoint configuration
// - Fallback strategies
// - Chaos engineering support
package resilience
