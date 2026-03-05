package clickhouse

import (
	"log/slog"

	"github.com/IONOS-Core/dac/internal/output/clickhouse/records"
	"github.com/IONOS-Core/dac/internal/types"
)

func (c *Output) worker(in <-chan types.DNSPacket) {
	batch := make([]records.Record, 0, batchSize)

	for {
		select {
		case <-c.ctx.Done():
			slog.Info("ClickHouse output received shutdown signal, flushing remaining records", slog.Int("worker-id", 1))

			_ = c.flushBatch(batch)
			slog.Info("ClickHouse output shutdown complete", slog.Uint64("batches_sent", c.batches_sent))

			return

		case packet, ok := <-in:
			if !ok {
				slog.Debug("input channel closed, flushing remaining records to ClickHouse")

				if err := c.flushBatch(batch); err != nil {
					slog.Error("error flushing final batch to ClickHouse during shutdown", "error", err)
				}

				return
			}

			batch = records.Append(batch, packet, originServer)

			if len(batch) >= batchSize {
				if err := c.insertBatchWithRetry(batch, maxRetryCount); err != nil {
					slog.Error("failed to insert batch into ClickHouse", "error", err)
					c.metrics.IncrementPacketsSentErrors()
				}

				batch = batch[:0]
			}
		}
	}
}
