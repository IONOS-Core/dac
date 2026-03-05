package clickhouse

import (
	"log/slog"

	"github.com/ClickHouse/ch-go"
	"github.com/IONOS-Core/dac/internal/output/clickhouse/columns"
	"github.com/IONOS-Core/dac/internal/output/clickhouse/records"
)

func (c *Output) flushBatch(batch []records.Record) error {
	if len(batch) == 0 {
		return nil
	}

	if err := c.insertBatch(batch); err != nil {
		slog.Error("failed to insert final batch into ClickHouse", "error", err)
		c.metrics.IncrementPacketsSentErrors()

		return err
	}

	return nil
}

func (c *Output) insertBatchWithRetry(batch []records.Record, retries int) error {
	var err error

	for i := range retries {
		select {
		case <-c.ctx.Done():
			slog.Info("retry interrupted by shutdown signal", "attempt", i+1)

			return c.ctx.Err()
		default:
		}

		err = c.insertBatch(batch)
		if err == nil {
			return nil
		}

		slog.Warn("clickHouse operation failed, retrying...", "attempt", i+1, "error", err)
	}

	return err
}

func (c *Output) insertBatch(batch []records.Record) error {
	cols := columnsPool.Get().(*columns.Columns)
	cols.Reset()
	defer columnsPool.Put(cols)

	for record := range batch {
		cols.Append(&batch[record])
	}

	input := cols.Input()
	if err := c.pool.Do(c.ctx, ch.Query{
		Body:  input.Into(tableName),
		Input: input,
	}); err != nil {
		slog.Error("couldn't insert data", slog.Any("error", err))

		return err
	}

	c.metrics.IncrementPacketsSent(uint64(len(batch)))
	c.batches_sent++

	slog.Debug("inserted batch into ClickHouse", "records", len(batch))

	return nil
}
