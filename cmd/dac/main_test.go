package main

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintVersion(t *testing.T) {
	t.Run("prints version information", func(t *testing.T) {
		buf := new(bytes.Buffer)
		logger := slog.New(slog.NewTextHandler(buf, nil))
		slog.SetDefault(logger)

		version, commit, date = "1.0.0", "abc123", "2024-01-01"

		printVersion()

		output := buf.String()
		assert.Contains(t, output, "1.0.0")
		assert.Contains(t, output, "abc123")
		assert.Contains(t, output, "2024-01-01")
		assert.Contains(t, output, runtime.Version()[2:])
	})
}

func TestInitializeLogger(t *testing.T) {
	t.Run("default log level", func(t *testing.T) {
		var buf bytes.Buffer
		profilePath = ""

		initializeLogger(&buf)

		assert.True(t, slog.Default().Enabled(context.TODO(), slog.LevelInfo))
	})

	t.Run("debug log level when profiling", func(t *testing.T) {
		var buf bytes.Buffer
		verbose = true

		initializeLogger(&buf)

		assert.True(t, slog.Default().Enabled(context.TODO(), slog.LevelDebug))
	})

	t.Run("write to target", func(t *testing.T) {
		buf := new(bytes.Buffer)
		profilePath = ""

		initializeLogger(buf)

		slog.Info("test message")

		output := buf.String()
		assert.Contains(t, output, "test message")
	})
}

func TestWriteMemoryProfile(t *testing.T) {
	t.Run("creates memory profile file", func(t *testing.T) {
		profileFile := filepath.Join(t.TempDir(), "mem.pprof")

		writeMemoryProfile(filepath.Dir(profileFile), filepath.Base(profileFile))

		_, err := os.Stat(profileFile)
		require.NoError(t, err)

		info, err := os.Stat(profileFile)
		require.NoError(t, err)
		assert.Greater(t, info.Size(), int64(0))
	})
	t.Run("invalid profile path", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "nonexistent/")

		buf := new(bytes.Buffer)
		logger := slog.New(slog.NewTextHandler(buf, nil))
		slog.SetDefault(logger)

		writeMemoryProfile(path, "mem.pprof")

		assert.Contains(t, buf.String(), "could not create memory profile file")
	})
}
