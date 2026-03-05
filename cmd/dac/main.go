package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"syscall"
	"time"

	"github.com/IONOS-Core/dac/internal/dac"
)

var (
	version     = "dev"
	commit      = "none"
	date        = "unknown"
	showVersion = false
	verbose     = false
	profilePath = ""
)

func init() {
	flag.BoolVar(&showVersion, "version", false, "print version and exit")
	flag.BoolVar(&verbose, "verbose", false, "enable verbose logging")
	flag.StringVar(&profilePath, "profile", "", "enable profiling and write profiles in this directory (includes CPU and memory profiles)")
}

func main() {
	flag.Parse()
	initializeLogger(os.Stdout)

	if showVersion {
		printVersion()

		return
	}

	if len(profilePath) != 0 {
		timestamp := time.Now().Unix()
		cpuProfileFile := fmt.Sprintf("cpu.%v.pprof", timestamp)
		memProfileFile := fmt.Sprintf("mem.%v.pprof", timestamp)

		f, err := os.Create(filepath.Join(profilePath, cpuProfileFile)) // nolint: gosec
		if err != nil {
			slog.Error("could not create cpu profile file", "error", err)

			return
		}

		defer f.Close() // nolint: errcheck
		if err := pprof.StartCPUProfile(f); err != nil {
			slog.Error("could not start cpu profiling", "error", err)

			return
		}
		defer pprof.StopCPUProfile()
		defer writeMemoryProfile(profilePath, memProfileFile)
	}

	ctx := context.Background()
	mainCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	dacCli := dac.New(mainCtx, stop)

	if err := dacCli.Run(); err != nil {
		slog.Error("can't start processing", "error", err)

		stop()
		os.Exit(1) // nolint: gocritic
	}

	<-mainCtx.Done()

	slog.Debug("shutting down")
}

func printVersion() {
	slog.Info("build info", "version", version, "commit", commit, "date", date, "go_version", runtime.Version()[2:])
}

func writeMemoryProfile(path, filename string) {
	f, err := os.Create(filepath.Join(path, filename)) // nolint: gosec
	if err != nil {
		slog.Error("could not create memory profile file", "error", err)

		return
	}

	defer f.Close() // nolint: errcheck
	runtime.GC()
	if err := pprof.WriteHeapProfile(f); err != nil {
		slog.Error("could not write memory profile", "error", err)
	}
}

func initializeLogger(logTarget io.Writer) {
	logLevel := slog.LevelInfo
	if verbose {
		logLevel = slog.LevelDebug
	}

	logger := slog.New(slog.NewTextHandler(logTarget, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(logger)
}
