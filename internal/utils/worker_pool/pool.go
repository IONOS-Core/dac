package worker_pool

import (
	"sync"
)

type WorkerPool struct {
	taskQueue  chan func()
	workerFunc func()
	waitGroup  sync.WaitGroup
}

func NewWorkerPool(count, taskQueueSize int, workerFunc func()) *WorkerPool {
	wp := &WorkerPool{
		taskQueue:  make(chan func(), taskQueueSize),
		workerFunc: workerFunc,
	}

	if workerFunc == nil {
		wp.workerFunc = func() {
			for task := range wp.taskQueue {
				task()
			}
		}
	}

	for range count {
		wp.waitGroup.Go(func() {
			wp.workerFunc()
		})
	}

	return wp
}

// Wait returns a channel that is closed when all workers have finished processing tasks.
func (w *WorkerPool) Wait() chan struct{} {
	closeChan := make(chan struct{}, 1)
	w.waitGroup.Wait()

	close(closeChan)

	return closeChan
}

func (w *WorkerPool) Submit(task func()) {
	w.taskQueue <- task
}

func (w *WorkerPool) StopAndWait() {
	close(w.taskQueue)
	w.waitGroup.Wait()
}
