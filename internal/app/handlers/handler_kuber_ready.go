package handlers

import (
	"fmt"
	"net/http"

	"worker_pool/internal/app/appmetrics"
)

func MakeHandler_KuberReady(ka *appmetrics.KubernetesMetrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[KuberReady]\n")

		if ka.IsApplicationReady() {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("ready"))
		} else {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte("shutting_down"))
		}
	}
}
