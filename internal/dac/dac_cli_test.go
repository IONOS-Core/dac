package dac

import (
	"flag"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRegisterConfigFlags(t *testing.T) {
	t.Run("use default values", func(t *testing.T) {
		flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)

		registerConfigFlags()

		assert.NotNil(t, flag.Lookup("worker-queue-length"))
		assert.NotNil(t, flag.Lookup("input"))
		assert.NotNil(t, flag.Lookup("output"))

		assert.Equal(t, "10000", flag.Lookup("worker-queue-length").DefValue)
		assert.Equal(t, "pcap", flag.Lookup("input").DefValue)
		assert.Equal(t, "clickhouse", flag.Lookup("output").DefValue)
	})
}
