package clickhouse

import (
	"context"
	"crypto/tls"
	"log/slog"

	"github.com/ClickHouse/ch-go"
	"github.com/ClickHouse/ch-go/chpool"
	"github.com/IONOS-Core/dac/internal/output/clickhouse/migrate"
	"github.com/IONOS-Core/dac/internal/types"
	"github.com/IONOS-Core/dac/internal/utils/worker_pool"
)

const maxRetryCount = 3

var _ types.DNSOutput = (*Output)(nil)

type Output struct {
	ctx          context.Context
	metrics      types.MetricCollector
	pool         *chpool.Pool
	workerPool   *worker_pool.WorkerPool
	batches_sent uint64
}

func (c *Output) Configure(ctx context.Context, metrics types.MetricCollector) error {
	var err error
	var tlsConfig *tls.Config

	c.ctx = ctx
	c.metrics = metrics

	if useTLS {
		tlsConfig = &tls.Config{
			InsecureSkipVerify: false,
			MinVersion:         tls.VersionTLS13,
		}
	}

	compression, err := ch.CompressionString(compressionType)
	if err != nil {
		slog.Error("invalid compression type", "compression", compressionType, "error", err)

		return err
	}

	var safeConnPoolSize int32
	if connPoolSize >= 0 && connPoolSize < 2^32 {
		safeConnPoolSize = int32(connPoolSize)
	}

	if c.pool, err = chpool.Dial(ctx, chpool.Options{
		ClientOptions: ch.Options{
			Address:     address,
			Database:    database,
			User:        username,
			Password:    password,
			Compression: compression,
			TLS:         tlsConfig,
		},
		MaxConns: safeConnPoolSize,
	}); err != nil {
		slog.Error("failed to connect to ClickHouse", "error", err)

		return err
	}

	if err = c.pool.Ping(c.ctx); err != nil {
		slog.Error("failed to ping ClickHouse", "error", err)

		return err
	}

	if migrateSchema {
		if err = migrate.Schema(c.ctx, tableName, c.pool); err != nil {
			slog.Error("failed to migrate ClickHouse schema", "error", err)

			return err
		}
	}

	return nil
}

func (c *Output) Process(in <-chan types.DNSPacket) error {
	slog.Debug("start clickhouse processing")

	c.workerPool = worker_pool.NewWorkerPool(outputWorkerCount, 1, func() { c.worker(in) })

	select {
	case <-c.ctx.Done():
		slog.Info("ClickHouse output received shutdown signal, waiting for workers to finish")

		c.workerPool.StopAndWait()
		slog.Info("ClickHouse output shutdown complete", slog.Uint64("batches_sent", c.batches_sent))

	case <-c.workerPool.Wait():
		slog.Info("all ClickHouse output workers completed")
	}

	slog.Info("ClickHouse output shutdown complete", slog.Uint64("batches_sent", c.batches_sent))

	c.pool.Close()

	return nil
}
