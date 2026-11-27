package appmetrics

import (
	"strconv"
	"strings"
	"sync"

	"worker_pool/internal/core/domain"
)

type MetricRegistry struct {
	mu      sync.RWMutex
	metrics []domain.Metric
}

func NewMetricRegistry() *MetricRegistry {
	return &MetricRegistry{
		mu: sync.RWMutex{},
	}
}

func (r *MetricRegistry) AttachMetric(metric ...domain.Metric) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.metrics = append(r.metrics, metric...)
}

func (r *MetricRegistry) Render() string {
	r.mu.RLock()
	metrics := append([]domain.Metric(nil), r.metrics...)
	r.mu.RUnlock()

	var result strings.Builder

	for _, metric := range metrics {
		value := metric.ReadFunc()

		result.WriteString("# HELP ")
		result.WriteString(metric.Name)
		result.WriteByte(' ')
		result.WriteString(metric.Help)
		result.WriteByte('\n')

		result.WriteString("# TYPE ")
		result.WriteString(metric.Name)
		result.WriteByte(' ')
		result.WriteString(string(metric.KindType))
		result.WriteByte('\n')

		result.WriteString(metric.Name)
		result.WriteByte(' ')
		result.WriteString(strconv.FormatFloat(value, 'g', -1, 64))
		result.WriteByte('\n')
	}

	return result.String()
}
