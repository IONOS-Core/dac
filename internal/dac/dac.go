package dac

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/IONOS-Core/dac/internal/input/pcap"
	"github.com/IONOS-Core/dac/internal/metrics"
	"github.com/IONOS-Core/dac/internal/output/clickhouse"
	"github.com/IONOS-Core/dac/internal/types"
)

func init() {
	registerConfigFlags()
}

type DACProcess struct {
	inputs  map[string]types.DNSInput
	outputs map[string]types.DNSOutput

	signalCtx     context.Context
	signalCtxStop context.CancelFunc

	stopWG  *sync.WaitGroup
	metrics *metrics.Metrics
}

func New(ctx context.Context, stop context.CancelFunc) *DACProcess {
	dac := new(DACProcess)

	dac.signalCtx = ctx
	dac.signalCtxStop = stop
	dac.stopWG = new(sync.WaitGroup)
	dac.metrics = metrics.New()

	dac.registerInputs()
	dac.registerOutputs()

	return dac
}

func (d *DACProcess) Run() error {
	if err := d.initalizeMetrics(metricsFilePath); err != nil {
		return err
	}

	input, output, err := d.initalizeIO(selectedInput, selectedOutput)
	if err != nil {
		return err
	}

	packetChannel := make(chan types.DNSPacket, workerQueueLength)
	d.stopWG.Add(2)

	d.asyncStartIO(input, output, packetChannel)

	done := make(chan struct{}, 1)
	go func() {
		d.stopWG.Wait()
		close(done)
	}()

	select {
	case <-done:
		slog.Debug("all workers completed")
		d.signalCtxStop()
	case <-d.signalCtx.Done():
		slog.Debug("context cancelled, waiting for workers to finish")
		d.stopWG.Wait()
	}

	if len(metricsFilePath) == 0 {
		return nil
	}

	if err := d.metrics.SaveToFile(metricsFilePath); err != nil {
		slog.Error("failed to save metrics to file", "error", err)
	}

	return nil

}

func (d *DACProcess) asyncStartIO(input types.DNSInput, output types.DNSOutput, packetChannel chan types.DNSPacket) {
	go func() {
		defer d.stopWG.Done()

		slog.Info("starting input processing")

		if err := input.Process(packetChannel); err != nil {
			slog.Error("input processing error", "error", err)
			d.signalCtxStop()
		}

		slog.Info("input processing stopped")
	}()

	go func() {
		defer d.stopWG.Done()

		slog.Info("starting output processing")

		if err := output.Process(packetChannel); err != nil {
			slog.Error("output processing error", "error", err)
		}

		slog.Info("output processing stopped")
		d.signalCtxStop()
	}()
}

func (d *DACProcess) initalizeMetrics(path string) error {
	if len(path) == 0 {
		return nil
	}
	if err := d.metrics.LoadFromFile(path); err != nil {
		slog.Error("failed to load metrics from file", "error", err)

		return err
	}

	d.saveMetricsLoop(10*time.Second, path)

	return nil
}

func (d *DACProcess) initalizeIO(currentInput, currentOutput string) (types.DNSInput, types.DNSOutput, error) {
	input, ok := d.inputs[currentInput]
	if !ok {
		return nil, nil, ErrInputNotFound
	}

	output, ok := d.outputs[currentOutput]
	if !ok {
		return nil, nil, ErrOutputNotFound
	}

	if err := input.Configure(d.signalCtx, d.signalCtxStop, d.metrics); err != nil {
		slog.Error("failed to configure input", "error", err)

		return nil, nil, err
	}

	if err := output.Configure(d.signalCtx, d.metrics); err != nil {
		slog.Error("failed to configure output", "error", err)

		return nil, nil, err
	}

	return input, output, nil
}

func (d *DACProcess) saveMetricsLoop(interval time.Duration, path string) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-d.signalCtx.Done():
				slog.Info("stopping metric saver")

				return
			case <-ticker.C:
				if err := d.metrics.SaveToFile(path); err != nil {
					slog.Error("failed to save metrics", "error", err)
				}
			}
		}
	}()
}

func (d *DACProcess) registerInputs() {
	d.inputs = map[string]types.DNSInput{
		"pcap": &pcap.PcapInput{},
	}
}

func (d *DACProcess) registerOutputs() {
	d.outputs = map[string]types.DNSOutput{
		"clickhouse": &clickhouse.Output{},
	}
}
