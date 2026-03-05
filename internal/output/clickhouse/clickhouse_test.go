package clickhouse

import (
	"context"
	"testing"
	"time"

	"github.com/ClickHouse/ch-go"
	"github.com/ClickHouse/ch-go/chpool"
	"github.com/ClickHouse/ch-go/cht"
	"github.com/IONOS-Core/dac/internal/types"
	"github.com/IONOS-Core/dac/internal/utils/worker_pool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClickHouseOutput_Configure(t *testing.T) {
	t.Run("connection error", func(t *testing.T) {
		oldAddress := address
		address = "invalid:9999"
		defer func() { address = oldAddress }()

		c := &Output{}

		assert.Error(t, c.Configure(context.Background(), nil))
	})

	t.Run("tls enabled", func(t *testing.T) {
		oldUseTLS := useTLS
		oldAddress := address
		useTLS = true
		address = "invalid:9999"
		defer func() {
			useTLS = oldUseTLS
			address = oldAddress
		}()

		c := &Output{}

		assert.Error(t, c.Configure(context.Background(), nil))
	})
}

func TestClickHouseOutput_Process(t *testing.T) {
	t.Run("channel closed", func(t *testing.T) {
		ctx, stop := context.WithCancel(context.Background())

		s := cht.New(t)

		pool, err := chpool.Dial(ctx, chpool.Options{
			ClientOptions: ch.Options{
				Address: s.TCP,
			},
		})
		require.NoError(t, err)

		c := &Output{
			ctx:        ctx,
			pool:       pool,
			workerPool: worker_pool.NewWorkerPool(1, 1, nil),
		}

		in := make(chan types.DNSPacket, 1)
		close(in)

		assert.NoError(t, c.Process(in))

		_, err = pool.Acquire(ctx)
		assert.Error(t, err)
		stop()
	})

	t.Run("context cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())

		s := cht.New(t)

		pool, err := chpool.Dial(ctx, chpool.Options{
			ClientOptions: ch.Options{
				Address: s.TCP,
			},
		})
		require.NoError(t, err)

		c := &Output{
			ctx:        ctx,
			pool:       pool,
			workerPool: worker_pool.NewWorkerPool(1, 1, nil),
		}

		in := make(chan types.DNSPacket)

		go func() {
			time.Sleep(10 * time.Millisecond)
			cancel()
			time.Sleep(10 * time.Millisecond)
			close(in)
		}()

		assert.NoError(t, c.Process(in))
	})
}
