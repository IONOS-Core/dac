package columns

import (
	"net/netip"
	"testing"
	"time"

	"github.com/ClickHouse/ch-go/proto"
	"github.com/IONOS-Core/dac/internal/output/clickhouse/records"
	"github.com/IONOS-Core/dac/internal/types"
	"github.com/stretchr/testify/assert"
)

func TestNewClickHouseColumns(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		cols := NewClickHouseColumns()

		assert.NotNil(t, cols)
		assert.Equal(t, proto.PrecisionMilli, cols.PacketTime.Precision)
	})
}

func TestClickHouseColumnsInput(t *testing.T) {
	t.Run("returns correct proto input", func(t *testing.T) {
		cols := NewClickHouseColumns()

		input := cols.Input()

		assert.NotNil(t, input)
		assert.Len(t, input, 36)
	})
}

func TestClickHouseColumnsAppend(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		cols := NewClickHouseColumns()

		record := records.Record{
			PacketTime:              time.Now(),
			Server:                  "test-server",
			IPVersion:               4,
			SrcIP:                   netip.MustParseAddr("fe80::1"),
			DstIP:                   netip.MustParseAddr("fe80::2"),
			Protocol:                types.UDP,
			Response:                false,
			OpCode:                  0,
			Class:                   1,
			Type:                    1,
			Edns0Present:            true,
			DoBit:                   true,
			ResponseCode:            0,
			Question:                "example.com.",
			Size:                    64,
			SrcPort:                 12345,
			DstPort:                 53,
			MessageID:               1234,
			AuthoritativeAnswer:     false,
			Truncated:               false,
			RecursionDesired:        true,
			RecursionAvailable:      false,
			ZFlag:                   false,
			AuthenticatedData:       false,
			CheckingDisabled:        false,
			CompactAnswers:          false,
			Delegation:              false,
			QuestionJSON:            "{}",
			AnswerJSON:              "{}",
			NsJSON:                  "{}",
			ExtraJSON:               "{}",
			EdnsOptionsJSON:         "{}",
			DNSCookiePresent:        false,
			EdnsClientSubnetPresent: false,
			EdnsUdpMessageSize:      512,
		}

		cols.Append(&record)

		assert.Equal(t, 1, cols.PacketTime.Rows())
	})
}

func TestClickHouseColumnsReset(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		cols := NewClickHouseColumns()

		record := records.Record{
			PacketTime:              time.Now(),
			Server:                  "test-server",
			IPVersion:               4,
			SrcIP:                   netip.MustParseAddr("fe80::1"),
			DstIP:                   netip.MustParseAddr("fe80::2"),
			Protocol:                types.UDP,
			Response:                false,
			OpCode:                  0,
			Class:                   1,
			Type:                    1,
			Edns0Present:            true,
			DoBit:                   true,
			ResponseCode:            0,
			Question:                "example.com.",
			Size:                    64,
			SrcPort:                 12345,
			DstPort:                 53,
			MessageID:               1234,
			AuthoritativeAnswer:     false,
			Truncated:               false,
			RecursionDesired:        true,
			RecursionAvailable:      false,
			ZFlag:                   false,
			AuthenticatedData:       false,
			CheckingDisabled:        false,
			CompactAnswers:          false,
			Delegation:              false,
			QuestionJSON:            "{}",
			AnswerJSON:              "{}",
			NsJSON:                  "{}",
			ExtraJSON:               "{}",
			EdnsOptionsJSON:         "{}",
			DNSCookiePresent:        false,
			EdnsClientSubnetPresent: false,
			EdnsUdpMessageSize:      512,
		}

		cols.Append(&record)
		assert.Equal(t, 1, cols.PacketTime.Rows())

		cols.Reset()
		assert.Equal(t, 0, cols.PacketTime.Rows())

	})
}
