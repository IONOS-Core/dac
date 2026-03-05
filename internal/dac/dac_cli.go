package dac

import (
	"flag"
)

var (
	workerQueueLength int
	selectedInput     string
	selectedOutput    string
	metricsFilePath   string
)

func registerConfigFlags() {
	flag.IntVar(&workerQueueLength, "worker-queue-length", 10000, "Count of in-memory worker queue for processed DNS packets")
	flag.StringVar(&selectedInput, "input", "pcap", "Input module to use")
	flag.StringVar(&selectedOutput, "output", "clickhouse", "Output module to use")
	flag.StringVar(&metricsFilePath, "metrics-file", "", "Path to metrics JSON file for persistence. Disabled if empty.")
}
