package types

// The MetricCollector defines the interface for collecting metrics
type MetricCollector interface {
	IncrementPacketsRead()
	IncrementPacketsProcessed()
	IncrementPacketsSent(add uint64)
	IncrementPacketsProcessingErrors()
	IncrementPacketsSentErrors()
}
