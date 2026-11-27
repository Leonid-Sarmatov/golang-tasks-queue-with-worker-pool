package appmetrics

import (
	"sync/atomic"

	"worker_pool/internal/core/domain"
	"worker_pool/internal/core/strs"
)

type TasksMetrics struct {
	acceptedTotal   int64
	queuedOrRunning int64

	acceptedTotalMetric   domain.Metric
	queuedOrRunningMetric domain.Metric
}

func NewTasksMetrics() (*TasksMetrics, error) {
	tm := &TasksMetrics{}

	accepted_total_metric, err := domain.NewMetric(
		"worker_pool_tasks_accepted_total",
		"Total number of tasks accepted by this process.",
		domain.KindTypeCounter,
		func() float64 {
			return float64(atomic.LoadInt64(&tm.acceptedTotal))
		},
	)
	if err != nil {
		return nil, strs.Errf(err, ErrFailedToCreateMetric)
	}

	queued_or_running_metric, err := domain.NewMetric(
		"worker_pool_tasks_queued_or_running",
		"Number of tasks currently queued or running.",
		domain.KindTypeGauge,
		func() float64 {
			return float64(atomic.LoadInt64(&tm.queuedOrRunning))
		},
	)
	if err != nil {
		return nil, strs.Errf(err, ErrFailedToCreateMetric)
	}

	tm.acceptedTotalMetric = accepted_total_metric
	tm.queuedOrRunningMetric = queued_or_running_metric

	return tm, nil
}

func (tm *TasksMetrics) IncrementAcceptedTotal() {
	atomic.AddInt64(&tm.acceptedTotal, 1)
}

func (tm *TasksMetrics) IncrementQueuedOrRunning() {
	atomic.AddInt64(&tm.queuedOrRunning, 1)
}

func (tm *TasksMetrics) DecrementQueuedOrRunning() {
	atomic.AddInt64(&tm.queuedOrRunning, -1)
}

func (tm *TasksMetrics) GetAcceptedTotalMetric() domain.Metric {
	return tm.acceptedTotalMetric
}

func (tm *TasksMetrics) GetQueuedOrRunningMetric() domain.Metric {
	return tm.queuedOrRunningMetric
}
