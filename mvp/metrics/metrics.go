// Package metrics provides Prometheus metrics for the MVP: HTTP, MCP tools, and agent performance.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTP request total by method, path, status
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "mvp_http_requests_total",
			Help: "Total number of HTTP requests by method, path, and status code",
		},
		[]string{"method", "path", "status"},
	)

	// HTTP request duration in seconds
	HTTPRequestDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "mvp_http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// MCP tool invocations total by tool name and status (ok, error)
	ToolInvocationsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "mvp_tool_invocations_total",
			Help: "Total number of MCP tool invocations by tool name and status",
		},
		[]string{"tool", "status"},
	)

	// MCP tool invocation duration in seconds
	ToolInvocationDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "mvp_tool_invocation_duration_seconds",
			Help:    "MCP tool invocation duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"tool"},
	)

	// Agent operations total by agent name and status (ok, error)
	AgentRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "mvp_agent_requests_total",
			Help: "Total number of agent delegation requests by agent and status",
		},
		[]string{"agent", "status"},
	)

	// Agent request duration in seconds (query processing per delegation)
	AgentRequestDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "mvp_agent_request_duration_seconds",
			Help:    "Agent delegation / query processing duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"agent"},
	)

	// Query processing total and duration (orchestrator-level)
	QueryTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "mvp_query_total",
			Help: "Total number of /query requests by status",
		},
		[]string{"status"},
	)
	QueryDurationSeconds = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "mvp_query_duration_seconds",
			Help:    "Query processing duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
	)
)
