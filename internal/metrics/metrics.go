package metrics

import (
	"log/slog"
	"os"
	"sync/atomic"

	"github.com/IONOS-Core/dac/internal/types"
	"github.com/goccy/go-json"
)

var _ types.MetricCollector = (*Metrics)(nil)

type Metrics struct {
	PacketsRead             atomic.Uint64
	PacketsProcessed        atomic.Uint64
	PacketsSent             atomic.Uint64
	PacketsProcessingErrors atomic.Uint64
	PacketsSentErrors       atomic.Uint64
}

type MetricsSnapshot struct {
	PacketsRead             uint64 `json:"packets_read"`
	PacketsProcessed        uint64 `json:"packets_processed"`
	PacketsSent             uint64 `json:"packets_sent"`
	PacketsProcessingErrors uint64 `json:"packets_processing_errors"`
	PacketsSentErrors       uint64 `json:"packets_sent_errors"`
}

func New() *Metrics {
	return &Metrics{}
}

func (m *Metrics) IncrementPacketsRead() {
	m.PacketsRead.Add(1)
}

func (m *Metrics) IncrementPacketsProcessed() {
	m.PacketsProcessed.Add(1)
}

func (m *Metrics) IncrementPacketsSent(add uint64) {
	m.PacketsSent.Add(add)
}

func (m *Metrics) IncrementPacketsProcessingErrors() {
	m.PacketsProcessingErrors.Add(1)
}
func (m *Metrics) IncrementPacketsSentErrors() {
	m.PacketsSentErrors.Add(1)
}

func (m *Metrics) Snapshot() MetricsSnapshot {
	return MetricsSnapshot{
		PacketsRead:             m.PacketsRead.Load(),
		PacketsProcessed:        m.PacketsProcessed.Load(),
		PacketsSent:             m.PacketsSent.Load(),
		PacketsProcessingErrors: m.PacketsProcessingErrors.Load(),
		PacketsSentErrors:       m.PacketsSentErrors.Load(),
	}
}

func (m *Metrics) LoadFromFile(filePath string) error {
	data, err := os.ReadFile(filePath) // nolint: gosec
	if err != nil {
		if os.IsNotExist(err) {
			slog.Debug("file does not exist", "path", filePath)

			return nil
		}

		slog.Error("failed to load metrics", slog.Any("error", err))

		return ErrFailedToLoadMetrics
	}

	var snapshot MetricsSnapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		slog.Error("failed to unmarshal metrics", slog.Any("error", err))

		return ErrFailedToUnmarshalMetrics
	}

	m.PacketsRead.Store(snapshot.PacketsRead)
	m.PacketsProcessed.Store(snapshot.PacketsProcessed)
	m.PacketsSent.Store(snapshot.PacketsSent)
	m.PacketsProcessingErrors.Store(snapshot.PacketsProcessingErrors)
	m.PacketsSentErrors.Store(snapshot.PacketsSentErrors)

	slog.Info("loaded metrics from file", "path", filePath, "metrics", snapshot)

	return nil
}

func (m *Metrics) SaveToFile(filePath string) error {
	snapshot := m.Snapshot()
	data, err := json.Marshal(snapshot)
	if err != nil {
		slog.Error("failed to marshal metrics", slog.Any("error", err))

		return ErrFailedToMarshalMetrics
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil { // nolint: gosec
		slog.Error("failed to write metrics to file", slog.Any("error", err))

		return ErrFailedToWriteMetrics
	}

	slog.Debug("saved metrics to file", "path", filePath, "metrics", snapshot)

	return nil
}
