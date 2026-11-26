package appmetrics

import "sync/atomic"

type KubernetesMetrics struct {
	ReadyState int32
}

func NewKubernetesMetrics() *KubernetesMetrics {
	var ka KubernetesMetrics
	ka.SetStateNotReady()
	return &ka
}

func (km *KubernetesMetrics) SetStateReadyOK() {
	atomic.SwapInt32(&km.ReadyState, 1)
}

func (km *KubernetesMetrics) SetStateNotReady() {
	atomic.SwapInt32(&km.ReadyState, 0)
}

func (km *KubernetesMetrics) IsApplicationReady() bool {
	return atomic.LoadInt32(&km.ReadyState) == 1
}
