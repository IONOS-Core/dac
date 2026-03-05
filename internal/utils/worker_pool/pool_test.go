package worker_pool

import (
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWorkerPool(t *testing.T) {
	t.Run("with custom worker func", func(t *testing.T) {
		var called atomic.Bool
		wp := NewWorkerPool(1, 1, func() {
			called.Store(true)
		})

		<-wp.Wait()
		assert.True(t, called.Load())
	})

	t.Run("with use default worker", func(t *testing.T) {
		var result atomic.Int64
		wp := NewWorkerPool(1, 1, nil)

		wp.Submit(func() {
			result.Add(42)
		})

		wp.StopAndWait()
		assert.Equal(t, int64(42), result.Load())
	})

	t.Run("multiple workers", func(t *testing.T) {
		var counter atomic.Int64
		wp := NewWorkerPool(4, 10, nil)

		for range 10 {
			wp.Submit(func() {
				counter.Add(1)
			})
		}

		wp.StopAndWait()
		assert.Equal(t, int64(10), counter.Load())
	})
}

func TestWorkerPool_Wait(t *testing.T) {
	t.Run("returns closed channel after completion", func(t *testing.T) {
		wp := NewWorkerPool(1, 1, func() {})

		ch := wp.Wait()

		_, ok := <-ch
		assert.False(t, ok)
	})
}

func TestWorkerPool_Submit(t *testing.T) {
	t.Run("executes submitted task", func(t *testing.T) {
		var result atomic.Int64
		wp := NewWorkerPool(1, 1, nil)

		wp.Submit(func() {
			result.Store(99)
		})

		wp.StopAndWait()
		assert.Equal(t, int64(99), result.Load())
	})

	t.Run("executes multiple tasks in order", func(t *testing.T) {
		results := make(chan int, 3)
		wp := NewWorkerPool(1, 3, nil)

		wp.Submit(func() { results <- 1 })
		wp.Submit(func() { results <- 2 })
		wp.Submit(func() { results <- 3 })

		wp.StopAndWait()
		close(results)

		require.Len(t, results, 3)
		i := 0
		for v := range results {
			assert.Equal(t, i+1, v)
			i++
		}
	})
}

func TestWorkerPool_StopAndWait(t *testing.T) {
	t.Run("stops workers and waits for completion", func(t *testing.T) {
		var counter atomic.Int64
		wp := NewWorkerPool(2, 5, nil)

		for range 5 {
			wp.Submit(func() {
				counter.Add(1)
			})
		}

		wp.StopAndWait()
		assert.Equal(t, int64(5), counter.Load())
	})
}
