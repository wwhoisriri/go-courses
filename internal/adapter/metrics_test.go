package adapter

import "github.com/prometheus/client_golang/prometheus"

func newTestDependencyMetrics() *DependencyMetrics {
	return NewDependencyMetrics(prometheus.NewRegistry())
}
