package adapter

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type DependencyMetrics struct {
	calls    *prometheus.CounterVec
	duration *prometheus.HistogramVec
}

func NewDependencyMetrics(registry *prometheus.Registry) *DependencyMetrics {
	metrics := &DependencyMetrics{
		calls: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "dependency_calls_total",
				Help: "Total number of dependency calls.",
			},
			[]string{"dependency", "operation", "outcome"},
		),
		duration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "dependency_call_duration_seconds",
				Help:    "Dependency call duration in seconds.",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"dependency", "operation"},
		),
	}

	registry.MustRegister(metrics.calls, metrics.duration)

	return metrics
}

func RegisterDependencyAvailability(registry *prometheus.Registry, dependency string, ping func(context.Context) error) {
	registry.MustRegister(prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{
			Name: "dependency_up",
			Help: "Whether the dependency is available.",
			ConstLabels: prometheus.Labels{
				"dependency": dependency,
			},
		},
		func() float64 {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()

			err := ping(ctx)
			if err != nil {
				return 0
			}

			return 1
		},
	))
}
