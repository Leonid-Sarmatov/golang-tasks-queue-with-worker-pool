package handlers

import (
	"fmt"
	"io"
	"net/http"

	"worker_pool/internal/app/appmetrics"
)

func MakeHandler_PrometheusMetrics(
	registry *appmetrics.MetricRegistry,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(
				w,
				"method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		body := registry.Render()

		w.Header().Set(
			"Content-Type",
			"text/plain; version=0.0.4; charset=utf-8",
		)

		if _, err := io.WriteString(w, body); err != nil {
			fmt.Printf("failed to write Prometheus metrics: %v", err)
		}
	}
}
