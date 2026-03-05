// nolint: funlen
package dac

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/IONOS-Core/dac/internal/metrics"
	"github.com/IONOS-Core/dac/internal/mocks"
	"github.com/IONOS-Core/dac/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

var errConfigIO = errors.New("io configure failed")

func TestNew(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		ctx, stop := context.WithCancel(context.TODO())
		defer stop()

		dac := New(ctx, stop)

		assert.NotNil(t, dac)
		assert.NotNil(t, dac.signalCtx)
		assert.NotNil(t, dac.signalCtxStop)
		assert.NotNil(t, dac.stopWG)
		assert.NotNil(t, dac.inputs)
		assert.NotNil(t, dac.outputs)
		assert.GreaterOrEqual(t, len(dac.inputs), 1)
		assert.GreaterOrEqual(t, len(dac.outputs), 1)
	})
}

func TestDACProcess_registerInputs(t *testing.T) {
	t.Run("registers inputs", func(t *testing.T) {
		d := &DACProcess{}
		d.registerInputs()

		assert.NotNil(t, d.inputs)
		assert.GreaterOrEqual(t, len(d.inputs), 1)
		assert.Contains(t, d.inputs, "pcap")
	})
}

func TestDACProcess_registerOutputs(t *testing.T) {
	t.Run("registers outputs", func(t *testing.T) {
		d := &DACProcess{}
		d.registerOutputs()

		assert.NotNil(t, d.outputs)
		assert.GreaterOrEqual(t, len(d.outputs), 1)
		assert.Contains(t, d.outputs, "clickhouse")
	})
}

func TestDACProcess_initalizeIO(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	t.Run("valid input and output", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		mockInput := mocks.NewMockDNSInput(ctrl)
		mockInput.EXPECT().Configure(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)

		mockOutput := mocks.NewMockDNSOutput(ctrl)
		mockOutput.EXPECT().Configure(gomock.Any(), gomock.Any()).Return(nil)

		d := &DACProcess{
			signalCtx:     ctx,
			signalCtxStop: cancel,
			metrics:       metrics.New(),
			inputs:        map[string]types.DNSInput{"mock": mockInput},
			outputs:       map[string]types.DNSOutput{"mock": mockOutput},
		}

		input, output, err := d.initalizeIO("mock", "mock")

		require.NoError(t, err)
		assert.Equal(t, mockInput, input)
		assert.Equal(t, mockOutput, output)
	})

	t.Run("input not found", func(t *testing.T) {
		d := &DACProcess{
			inputs:  map[string]types.DNSInput{},
			outputs: map[string]types.DNSOutput{},
		}

		input, output, err := d.initalizeIO("nonexistent", "mock")

		assert.Nil(t, input)
		assert.Nil(t, output)
		assert.ErrorIs(t, err, ErrInputNotFound)
	})

	t.Run("output not found", func(t *testing.T) {
		d := &DACProcess{
			inputs:  map[string]types.DNSInput{"mock": &mocks.MockDNSInput{}},
			outputs: map[string]types.DNSOutput{},
		}

		input, output, err := d.initalizeIO("mock", "nonexistent")

		assert.Nil(t, input)
		assert.Nil(t, output)
		assert.ErrorIs(t, err, ErrOutputNotFound)
	})

	t.Run("input configure error", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		mockInput := mocks.NewMockDNSInput(ctrl)
		mockInput.EXPECT().Configure(gomock.Any(), gomock.Any(), gomock.Any()).Return(errConfigIO)

		d := &DACProcess{
			signalCtx:     ctx,
			signalCtxStop: cancel,
			metrics:       metrics.New(),
			inputs:        map[string]types.DNSInput{"mock": mockInput},
			outputs:       map[string]types.DNSOutput{"mock": &mocks.MockDNSOutput{}},
		}

		input, output, err := d.initalizeIO("mock", "mock")

		assert.Nil(t, input)
		assert.Nil(t, output)
		assert.ErrorIs(t, err, errConfigIO)
	})

	t.Run("output configure error", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		mockInput := mocks.NewMockDNSInput(ctrl)
		mockInput.EXPECT().Configure(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)

		mockOutput := mocks.NewMockDNSOutput(ctrl)
		mockOutput.EXPECT().Configure(gomock.Any(), gomock.Any()).Return(errConfigIO)

		d := &DACProcess{
			signalCtx:     ctx,
			signalCtxStop: cancel,
			metrics:       metrics.New(),
			inputs:        map[string]types.DNSInput{"mock": mockInput},
			outputs:       map[string]types.DNSOutput{"mock": mockOutput},
		}

		input, output, err := d.initalizeIO("mock", "mock")

		assert.Nil(t, input)
		assert.Nil(t, output)
		assert.ErrorIs(t, err, errConfigIO)
	})
}

func TestDACProcess_initalizeMetrics(t *testing.T) {
	t.Run("empty metrics file path", func(t *testing.T) {
		d := &DACProcess{
			metrics: metrics.New(),
		}

		err := d.initalizeMetrics("")

		assert.NoError(t, err)
	})

	t.Run("valid metrics file", func(t *testing.T) {
		tempFile := filepath.Join(t.TempDir(), "metrics.json")

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		d := &DACProcess{
			signalCtx:     ctx,
			signalCtxStop: cancel,
			metrics:       metrics.New(),
		}

		err := d.initalizeMetrics(tempFile)

		assert.NoError(t, err)
		assert.NoFileExists(t, tempFile)
	})

	t.Run("load error", func(t *testing.T) {
		tempFile := filepath.Join(t.TempDir(), "metrics.json")
		require.NoError(t, os.WriteFile(tempFile, []byte("invalid json"), 0600))

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		d := &DACProcess{
			signalCtx:     ctx,
			signalCtxStop: cancel,
			metrics:       metrics.New(),
		}

		require.FileExists(t, tempFile)

		err := d.initalizeMetrics(tempFile)

		assert.Error(t, err)
	})
}

func TestDACProcess_saveMetricsLoop(t *testing.T) {
	t.Run("saves metrics periodically", func(t *testing.T) {
		tempFile := filepath.Join(t.TempDir(), "metrics.json")
		ctx, cancel := context.WithCancel(context.Background())

		d := &DACProcess{
			signalCtx:     ctx,
			signalCtxStop: cancel,
			metrics:       metrics.New(),
		}

		require.NoFileExists(t, tempFile)

		d.saveMetricsLoop(10*time.Millisecond, tempFile)
		time.Sleep(30 * time.Millisecond)
		cancel()

		assert.FileExists(t, tempFile)
	})

	t.Run("stops on context cancel", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "metrics.json")
		ctx, cancel := context.WithCancel(context.Background())

		d := &DACProcess{
			signalCtx:     ctx,
			signalCtxStop: cancel,
			metrics:       metrics.New(),
		}

		d.saveMetricsLoop(1*time.Second, path)
		cancel()

		time.Sleep(20 * time.Millisecond)
		assert.NoFileExists(t, path)
	})
}

func TestDACProcess_asyncStartIO(t *testing.T) {
	t.Run("starts and completes", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		inputProcessed := false
		outputProcessed := false

		ctrl := gomock.NewController(t)

		mockInput := mocks.NewMockDNSInput(ctrl)
		mockInput.EXPECT().Process(gomock.Any()).DoAndReturn(func(out chan<- types.DNSPacket) error {
			inputProcessed = true
			close(out)

			return nil
		})

		mockOutput := mocks.NewMockDNSOutput(ctrl)
		mockOutput.EXPECT().Process(gomock.Any()).DoAndReturn(func(in <-chan types.DNSPacket) error {
			<-in
			outputProcessed = true

			return nil
		})

		d := &DACProcess{
			signalCtx:     ctx,
			signalCtxStop: cancel,
			stopWG:        new(sync.WaitGroup),
		}

		packetChannel := make(chan types.DNSPacket, 1)
		d.stopWG.Add(2)
		d.asyncStartIO(mockInput, mockOutput, packetChannel)
		d.stopWG.Wait()

		assert.True(t, inputProcessed)
		assert.True(t, outputProcessed)
	})
}
