package clickhouse

import (
	"flag"
	"runtime"
)

var (
	address           string
	username          string
	password          string
	database          string
	tableName         string
	originServer      string
	batchSize         int
	outputWorkerCount int
	connPoolSize      int
	useTLS            bool
	migrateSchema     bool
	compressionType   string
)

func init() {
	flag.StringVar(&address, "ch-address", "localhost:9000", "ClickHouse Address to connect to")
	flag.StringVar(&username, "ch-username", "default", "ClickHouse username")
	flag.StringVar(&password, "ch-password", "", "ClickHouse password")
	flag.StringVar(&database, "ch-database", "default", "Name of the ClickHouse database to use")
	flag.StringVar(&tableName, "ch-table-name", "dns_packets", "Name of the ClickHouse table to insert DNS packets into")
	flag.StringVar(&originServer, "ch-origin-server", "", "Origin server of the DNS packets (if empty, hostname from address is used)")
	flag.IntVar(&batchSize, "ch-batch-size", 5000, "Number of records to batch before inserting into ClickHouse")
	flag.IntVar(&outputWorkerCount, "ch-output-workers", runtime.NumCPU(), "Number of workers to use for processing messages and send to ClickHouse")
	flag.IntVar(&connPoolSize, "ch-conn-pool-size", outputWorkerCount, "Number of ClickHouse connections in the pool")
	flag.BoolVar(&useTLS, "ch-use-tls", false, "Use TLS to connect to ClickHouse")
	flag.BoolVar(&migrateSchema, "ch-migrate-schema", true, "Automatically migrate ClickHouse schema on startup")
	flag.StringVar(&compressionType, "ch-compression", "disabled", "Compression algorithm for ClickHouse connection (disabled, lz4, zstd, none, lz4hc)")
}
