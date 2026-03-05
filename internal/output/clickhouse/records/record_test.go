// nolint: funlen
package records

import (
	"net/netip"
	"testing"
	"time"

	"codeberg.org/miekg/dns"
	"github.com/IONOS-Core/dac/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPacketToCHRecord(t *testing.T) {
	t.Run("basic dns query", func(t *testing.T) {
		dnsMsg := dns.NewMsg("example.com", dns.TypeA)

		packet := types.DNSPacket{
			Timestamp:         time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
			IPProtocolVersion: 4,
			TransportProtocol: types.UDP,
			SrcIP:             netip.MustParseAddr("192.168.1.1"),
			DstIP:             netip.MustParseAddr("8.8.8.8"),
			SrcPort:           12345,
			DstPort:           53,
			RawDNSMessage:     dnsMsg,
		}

		record := Append(nil, packet, "test-server")[0]

		assert.Equal(t, packet.Timestamp, record.PacketTime)
		assert.Equal(t, "test-server", record.Server)
		assert.Equal(t, types.IPV4, record.IPVersion)
		assert.Equal(t, packet.SrcIP, record.SrcIP)
		assert.Equal(t, packet.DstIP, record.DstIP)
		assert.EqualValues(t, types.UDP, record.Protocol)
		assert.Zero(t, record.Response)
		assert.Equal(t, uint8(0), record.OpCode)
		assert.Equal(t, uint16(0), record.ResponseCode)
		assert.Equal(t, "example.com.", record.Question)
		assert.Equal(t, uint16(dns.ClassINET), record.Class)
		assert.Equal(t, dns.TypeA, record.Type)
		assert.Equal(t, uint16(12345), record.SrcPort)
		assert.Equal(t, uint16(53), record.DstPort)
	})

	t.Run("response edns0", func(t *testing.T) {
		dnsMsg := dns.NewMsg("example.com", dns.TypeA)
		dnsMsg.Response = true
		dnsMsg.Security = true
		require.NoError(t, dnsMsg.Pack())
		dnsMsg.Question = []dns.RR{
			&dns.A{Hdr: dns.Header{Name: "example.com.", Class: dns.ClassINET}},
		}

		packet := types.DNSPacket{
			Timestamp:         time.Now(),
			IPProtocolVersion: 6,
			TransportProtocol: types.TCP,
			SrcIP:             netip.MustParseAddr("2001::1"),
			DstIP:             netip.MustParseAddr("2001::2"),
			SrcPort:           54321,
			DstPort:           53,
			RawDNSMessage:     dnsMsg,
		}

		record := Append(nil, packet, "test-server")[0]

		assert.EqualValues(t, true, record.Response)
		assert.EqualValues(t, true, record.Edns0Present)
		assert.EqualValues(t, true, record.DoBit)
		assert.Equal(t, dns.TypeA, record.Type)
	})

	t.Run("opcode too big", func(t *testing.T) {
		dnsMsg := &dns.Msg{
			MsgHeader: dns.MsgHeader{Opcode: 20},
			Question:  []dns.RR{&dns.A{}},
		}

		packet := types.DNSPacket{
			Timestamp:         time.Now(),
			IPProtocolVersion: 4,
			TransportProtocol: types.UDP,
			SrcIP:             netip.MustParseAddr("192.168.1.1"),
			DstIP:             netip.MustParseAddr("8.8.8.8"),
			RawDNSMessage:     dnsMsg,
		}

		record := Append(nil, packet, "test-server")[0]

		assert.Equal(t, uint8(20), record.OpCode)
	})

	t.Run("rcode too big", func(t *testing.T) {
		dnsMsg := &dns.Msg{
			MsgHeader: dns.MsgHeader{Rcode: 20},
			Question:  []dns.RR{&dns.A{}},
		}

		packet := types.DNSPacket{
			Timestamp:         time.Now(),
			IPProtocolVersion: 4,
			TransportProtocol: types.UDP,
			SrcIP:             netip.MustParseAddr("192.168.1.1"),
			DstIP:             netip.MustParseAddr("8.8.8.8"),
			RawDNSMessage:     dnsMsg,
		}

		record := Append(nil, packet, "test-server")[0]

		assert.Equal(t, uint16(20), record.ResponseCode)
	})
}

func BenchmarkAppendPacketRecords(b *testing.B) {
	dnsMsg := dns.NewMsg("example.com", dns.TypeA)

	packet := types.DNSPacket{
		Timestamp:         time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
		IPProtocolVersion: 4,
		TransportProtocol: types.UDP,
		SrcIP:             netip.MustParseAddr("fe80::1"),
		DstIP:             netip.MustParseAddr("fe80::42"),
		SrcPort:           12345,
		DstPort:           53,
		RawDNSMessage:     dnsMsg,
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = Append(nil, packet, "test-server")
	}
}
