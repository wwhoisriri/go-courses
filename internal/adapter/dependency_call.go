package adapter

import (
	"context"
	"time"

	"github.com/wwhoisriri/go-courses/internal/logging"
)

func recordDependencyCall(ctx context.Context, metrics *DependencyMetrics, dependency string, operation string, startedAt time.Time, err error, attrs ...any) {
	duration := time.Since(startedAt)

	outcome := "success"
	if err != nil {
		outcome = "error"
	}

	metrics.calls.WithLabelValues(dependency, operation, outcome).Inc()
	metrics.duration.WithLabelValues(dependency, operation).Observe(duration.Seconds())

	logger := logging.RequestLogger(ctx).With(
		"dependency", dependency,
		"operation", operation,
		"duration_ms", duration.Milliseconds(),
	)
	if err != nil {
		logger.Error("dependency call failed", append(attrs, "outcome", outcome, "error", err)...)
		return
	}
	logger.Info("dependency call completed", append(attrs, "outcome", outcome)...)
}
