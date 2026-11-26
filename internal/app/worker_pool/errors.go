package workerpool

import "errors"

var (
	ErrQueueIsLocked   = errors.New("application has stopped, queue is locked")
	ErrQueueIsOwerflow = errors.New("task queue is owerflow")
)
