// nolint: gosec
package metrics

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetricsIncrementCounters(t *testing.T) {
	m := New()

	snapshot := m.Snapshot()
	assert.Equal(t, uint64(0), snapshot.PacketsRead)
	assert.Equal(t, uint64(0), snapshot.PacketsProcessed)
	assert.Equal(t, uint64(0), snapshot.PacketsSent)
	assert.Equal(t, uint64(0), snapshot.PacketsProcessingErrors)
	assert.Equal(t, uint64(0), snapshot.PacketsSentErrors)

	m.IncrementPacketsRead()
	m.IncrementPacketsProcessed()
	m.IncrementPacketsSent(1)
	m.IncrementPacketsProcessingErrors()
	m.IncrementPacketsSentErrors()

	snapshot = m.Snapshot()
	assert.Equal(t, uint64(1), snapshot.PacketsRead)
	assert.Equal(t, uint64(1), snapshot.PacketsProcessed)
	assert.Equal(t, uint64(1), snapshot.PacketsSent)
	assert.Equal(t, uint64(1), snapshot.PacketsProcessingErrors)
	assert.Equal(t, uint64(1), snapshot.PacketsSentErrors)

	for i := 0; i < 100; i++ {
		m.IncrementPacketsRead()
	}

	snapshot = m.Snapshot()
	assert.Equal(t, uint64(101), snapshot.PacketsRead)
}

func TestMetricsSaveToFile(t *testing.T) {
	t.Run("OK", func(t *testing.T) {
		m := New()
		m.IncrementPacketsRead()
		m.IncrementPacketsRead()
		m.IncrementPacketsProcessed()
		m.IncrementPacketsSent(1)
		m.IncrementPacketsProcessingErrors()
		m.IncrementPacketsSentErrors()

		tempFile := filepath.Join(t.TempDir(), "metrics.json")

		require.NoError(t, m.SaveToFile(tempFile))

		data, err := os.ReadFile(tempFile)
		require.NoError(t, err)

		var snapshot MetricsSnapshot
		require.NoError(t, json.Unmarshal(data, &snapshot))

		assert.Equal(t, uint64(2), snapshot.PacketsRead)
		assert.Equal(t, uint64(1), snapshot.PacketsProcessed)
		assert.Equal(t, uint64(1), snapshot.PacketsSent)
		assert.Equal(t, uint64(1), snapshot.PacketsProcessingErrors)
		assert.Equal(t, uint64(1), snapshot.PacketsSentErrors)
	})

	t.Run("directory as path", func(t *testing.T) {
		tempDir := t.TempDir()

		m := New()
		err := m.SaveToFile(tempDir)

		assert.ErrorIs(t, err, ErrFailedToWriteMetrics)
	})
}

func TestMetricsLoadFromFile(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		tempFile := filepath.Join(t.TempDir(), "metrics.json")

		snapshot := MetricsSnapshot{
			PacketsRead:             100,
			PacketsProcessed:        90,
			PacketsSent:             85,
			PacketsProcessingErrors: 5,
			PacketsSentErrors:       0,
		}

		data, err := json.Marshal(snapshot)
		require.NoError(t, err)

		require.NoError(t, os.WriteFile(tempFile, data, 0644))

		m := New()
		require.NoError(t, m.LoadFromFile(tempFile))

		loadedSnapshot := m.Snapshot()
		assert.Equal(t, uint64(100), loadedSnapshot.PacketsRead)
		assert.Equal(t, uint64(90), loadedSnapshot.PacketsProcessed)
		assert.Equal(t, uint64(85), loadedSnapshot.PacketsSent)
		assert.Equal(t, uint64(5), loadedSnapshot.PacketsProcessingErrors)
		assert.Equal(t, uint64(0), loadedSnapshot.PacketsSentErrors)
	})
	t.Run("no file", func(t *testing.T) {
		m := New()
		require.NoError(t, m.LoadFromFile("/non/existent/path/metrics.json"))

		snapshot := m.Snapshot()
		assert.Equal(t, uint64(0), snapshot.PacketsRead)
		assert.Equal(t, uint64(0), snapshot.PacketsProcessed)
		assert.Equal(t, uint64(0), snapshot.PacketsSent)
		assert.Equal(t, uint64(0), snapshot.PacketsProcessingErrors)
		assert.Equal(t, uint64(0), snapshot.PacketsSentErrors)
	})
	t.Run("invalid json", func(t *testing.T) {
		tempFile := filepath.Join(t.TempDir(), "invalid.json")
		require.NoError(t, os.WriteFile(tempFile, []byte("invalid json"), 0644))

		m := New()
		require.Error(t, m.LoadFromFile(tempFile))
	})
	t.Run("permission denied", func(t *testing.T) {
		tempFile := filepath.Join(t.TempDir(), "metrics.json")
		require.NoError(t, os.WriteFile(tempFile, []byte(`{}`), 0644))
		require.NoError(t, os.Chmod(tempFile, 0000))
		defer os.Chmod(tempFile, 0644) // nolint: errcheck

		m := New()
		err := m.LoadFromFile(tempFile)

		assert.ErrorIs(t, err, ErrFailedToLoadMetrics)
	})
}
