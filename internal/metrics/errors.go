package metrics

import "errors"

var (
	ErrFailedToLoadMetrics      = errors.New("failed to load metrics from file")
	ErrFailedToSaveMetrics      = errors.New("failed to save metrics to file")
	ErrFailedToUnmarshalMetrics = errors.New("failed to unmarshal metrics from file")
	ErrFailedToMarshalMetrics   = errors.New("failed to marshal metrics to JSON")
	ErrFailedToWriteMetrics     = errors.New("failed to write metrics to file")
)
