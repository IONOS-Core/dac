package clickhouse

import (
	"sync"

	"github.com/IONOS-Core/dac/internal/output/clickhouse/columns"
)

var columnsPool = sync.Pool{
	New: func() any {
		return columns.NewClickHouseColumns()
	},
}
