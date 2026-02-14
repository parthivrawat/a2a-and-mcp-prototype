package metrics

import "time"

// RecordToolInvocation records one MCP tool invocation for Prometheus.
func RecordToolInvocation(toolName string, duration time.Duration, err error) {
	status := "ok"
	if err != nil {
		status = "error"
	}
	ToolInvocationsTotal.WithLabelValues(toolName, status).Inc()
	ToolInvocationDurationSeconds.WithLabelValues(toolName).Observe(duration.Seconds())
}

// RecordAgentDelegation records one agent delegation for Prometheus.
func RecordAgentDelegation(agent string, status string) {
	AgentRequestsTotal.WithLabelValues(agent, status).Inc()
}

// RecordAgentDuration records agent request duration (e.g. when real A2A call exists).
func RecordAgentDuration(agent string, duration time.Duration) {
	AgentRequestDurationSeconds.WithLabelValues(agent).Observe(duration.Seconds())
}

// RecordQuery records one /query request for Prometheus.
func RecordQuery(status string, duration time.Duration) {
	QueryTotal.WithLabelValues(status).Inc()
	QueryDurationSeconds.Observe(duration.Seconds())
}
