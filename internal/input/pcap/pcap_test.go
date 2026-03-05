// nolint: cyclop, funlen
package pcap

import (
	"net"
	"net/netip"
	"testing"
	"time"

	"codeberg.org/miekg/dns"
	"github.com/IONOS-Core/dac/internal/metrics"
	"github.com/IONOS-Core/dac/internal/types"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcessPacket(t *testing.T) {
	dnsMsg := dns.NewMsg("example.com.", dns.TypeA)
	err := dnsMsg.Pack()
	require.NoError(t, err)

	t.Run("udp", func(t *testing.T) {
		t.Run("ipv4", func(t *testing.T) {
			out := make(chan types.DNSPacket, 1)

			ip := &layers.IPv4{
				Version:  4,
				IHL:      5,
				TTL:      64,
				Protocol: layers.IPProtocolUDP,
				SrcIP:    []byte{192, 168, 1, 1},
				DstIP:    []byte{8, 8, 8, 8},
			}

			udp := &layers.UDP{
				SrcPort: 12345,
				DstPort: 53,
			}
			require.NoError(t, udp.SetNetworkLayerForChecksum(ip))

			buf := gopacket.NewSerializeBuffer()
			opts := gopacket.SerializeOptions{
				FixLengths:       true,
				ComputeChecksums: true,
			}

			require.NoError(t, gopacket.SerializeLayers(buf, opts, ip, udp, gopacket.Payload(dnsMsg.Data)))

			meta := &packetMetadata{timestamp: time.Now()}
			processPacketData(out, buf.Bytes(), meta, metrics.New())

			expectedPacket := types.DNSPacket{
				IPProtocolVersion: 4,
				SrcIP:             netip.AddrFrom4([4]byte{192, 168, 1, 1}),
				DstIP:             netip.AddrFrom4([4]byte{8, 8, 8, 8}),
				SrcPort:           12345,
				DstPort:           53,
				TransportProtocol: types.UDP,
			}

			select {
			case result := <-out:
				assert.Equal(t, expectedPacket.IPProtocolVersion, result.IPProtocolVersion)
				assert.Equal(t, expectedPacket.SrcIP, result.SrcIP)
				assert.Equal(t, expectedPacket.DstIP, result.DstIP)
				assert.Equal(t, expectedPacket.SrcPort, result.SrcPort)
				assert.Equal(t, expectedPacket.DstPort, result.DstPort)
				assert.Equal(t, expectedPacket.TransportProtocol, result.TransportProtocol)
				assert.Equal(t, []dns.RR{&dns.A{Hdr: dns.Header{Name: "example.com.", TTL: 0, Class: dns.ClassINET}}}, result.RawDNSMessage.Question)
			case <-time.After(1 * time.Second):
				t.Fatal("timeout waiting for processed packet")
			}
		})
		t.Run("ipv6", func(t *testing.T) {
			out := make(chan types.DNSPacket, 1)

			ip := &layers.IPv6{
				Version:    6,
				HopLimit:   64,
				NextHeader: layers.IPProtocolUDP,
				SrcIP:      net.ParseIP("2001::d"),
				DstIP:      net.ParseIP("2001::42"),
			}

			udp := &layers.UDP{
				SrcPort: 54321,
				DstPort: 53,
			}
			require.NoError(t, udp.SetNetworkLayerForChecksum(ip))

			buf := gopacket.NewSerializeBuffer()
			opts := gopacket.SerializeOptions{
				FixLengths:       true,
				ComputeChecksums: true,
			}

			require.NoError(t, gopacket.SerializeLayers(buf, opts, ip, udp, gopacket.Payload(dnsMsg.Data)))

			meta := &packetMetadata{timestamp: time.Now()}
			processPacketData(out, buf.Bytes(), meta, metrics.New())

			expectedPacket := types.DNSPacket{
				IPProtocolVersion: 6,
				SrcIP:             netip.MustParseAddr("2001::d"),
				DstIP:             netip.MustParseAddr("2001::42"),
				SrcPort:           54321,
				DstPort:           53,
				TransportProtocol: types.UDP,
			}

			select {
			case result := <-out:
				assert.Equal(t, expectedPacket.IPProtocolVersion, result.IPProtocolVersion)
				assert.Equal(t, expectedPacket.SrcIP, result.SrcIP)
				assert.Equal(t, expectedPacket.DstIP, result.DstIP)
				assert.Equal(t, expectedPacket.SrcPort, result.SrcPort)
				assert.Equal(t, expectedPacket.DstPort, result.DstPort)
				assert.Equal(t, expectedPacket.TransportProtocol, result.TransportProtocol)
				assert.Equal(t, []dns.RR{&dns.A{Hdr: dns.Header{Name: "example.com.", TTL: 0, Class: dns.ClassINET}}}, result.RawDNSMessage.Question)
			case <-time.After(1 * time.Second):
				t.Fatal("timeout waiting for processed packet")
			}
		})
	})
	t.Run("tcp", func(t *testing.T) {
		t.Run("ipv4", func(t *testing.T) {
			out := make(chan types.DNSPacket, 1)

			ip := &layers.IPv4{
				Version:  4,
				IHL:      5,
				TTL:      64,
				Protocol: layers.IPProtocolTCP,
				SrcIP:    []byte{10, 0, 0, 1},
				DstIP:    []byte{1, 1, 1, 1},
			}

			tcp := &layers.TCP{
				SrcPort: 49152,
				DstPort: 53,
				Seq:     1000,
				Ack:     0,
				Window:  65535,
				SYN:     false,
				ACK:     true,
				PSH:     true,
			}
			require.NoError(t, tcp.SetNetworkLayerForChecksum(ip))

			buf := gopacket.NewSerializeBuffer()
			opts := gopacket.SerializeOptions{
				FixLengths:       true,
				ComputeChecksums: true,
			}

			require.NoError(t, gopacket.SerializeLayers(buf, opts, ip, tcp, gopacket.Payload(dnsMsg.Data)))

			meta := &packetMetadata{timestamp: time.Now()}
			processPacketData(out, buf.Bytes(), meta, metrics.New())

			expectedPacket := types.DNSPacket{
				IPProtocolVersion: 4,
				SrcIP:             netip.AddrFrom4([4]byte{10, 0, 0, 1}),
				DstIP:             netip.AddrFrom4([4]byte{1, 1, 1, 1}),
				SrcPort:           49152,
				DstPort:           53,
				TransportProtocol: types.TCP,
			}

			select {
			case result := <-out:
				assert.Equal(t, expectedPacket.IPProtocolVersion, result.IPProtocolVersion)
				assert.Equal(t, expectedPacket.SrcIP, result.SrcIP)
				assert.Equal(t, expectedPacket.DstIP, result.DstIP)
				assert.Equal(t, expectedPacket.SrcPort, result.SrcPort)
				assert.Equal(t, expectedPacket.DstPort, result.DstPort)
				assert.Equal(t, expectedPacket.TransportProtocol, result.TransportProtocol)
				assert.Equal(t, []dns.RR{&dns.A{Hdr: dns.Header{Name: "example.com.", TTL: 0, Class: dns.ClassINET}}}, result.RawDNSMessage.Question)
			case <-time.After(1 * time.Second):
				t.Fatal("timeout waiting for processed packet")
			}
		})
		t.Run("ipv6", func(t *testing.T) {
			out := make(chan types.DNSPacket, 1)

			ip := &layers.IPv6{
				Version:    6,
				HopLimit:   64,
				NextHeader: layers.IPProtocolTCP,
				SrcIP:      net.ParseIP("2001::d"),
				DstIP:      net.ParseIP("2001::42"),
			}

			tcp := &layers.TCP{
				SrcPort: 49152,
				DstPort: 53,
				Seq:     1000,
				Ack:     0,
				Window:  65535,
				SYN:     false,
				ACK:     true,
				PSH:     true,
			}
			require.NoError(t, tcp.SetNetworkLayerForChecksum(ip))

			buf := gopacket.NewSerializeBuffer()
			opts := gopacket.SerializeOptions{
				FixLengths:       true,
				ComputeChecksums: true,
			}

			require.NoError(t, gopacket.SerializeLayers(buf, opts, ip, tcp, gopacket.Payload(dnsMsg.Data)))

			meta := &packetMetadata{timestamp: time.Now()}
			processPacketData(out, buf.Bytes(), meta, metrics.New())

			expectedPacket := types.DNSPacket{
				IPProtocolVersion: 6,
				SrcIP:             netip.MustParseAddr("2001::d"),
				DstIP:             netip.MustParseAddr("2001::42"),
				SrcPort:           49152,
				DstPort:           53,
				TransportProtocol: types.TCP,
			}

			select {
			case result := <-out:
				assert.Equal(t, expectedPacket.IPProtocolVersion, result.IPProtocolVersion)
				assert.Equal(t, expectedPacket.SrcIP, result.SrcIP)
				assert.Equal(t, expectedPacket.DstIP, result.DstIP)
				assert.Equal(t, expectedPacket.SrcPort, result.SrcPort)
				assert.Equal(t, expectedPacket.DstPort, result.DstPort)
				assert.Equal(t, expectedPacket.TransportProtocol, result.TransportProtocol)
				assert.Equal(t, []dns.RR{&dns.A{Hdr: dns.Header{Name: "example.com.", TTL: 0, Class: dns.ClassINET}}}, result.RawDNSMessage.Question)
			case <-time.After(1 * time.Second):
				t.Fatal("timeout waiting for processed packet")
			}
		})
	})
	t.Run("non-dns", func(t *testing.T) {
		out := make(chan types.DNSPacket, 1)

		ip := &layers.IPv4{
			Version:  4,
			IHL:      5,
			TTL:      64,
			Protocol: layers.IPProtocolUDP,
			SrcIP:    []byte{192, 168, 1, 1},
			DstIP:    []byte{8, 8, 8, 8},
		}

		udp := &layers.UDP{
			SrcPort: 12345,
			DstPort: 9999,
		}
		require.NoError(t, udp.SetNetworkLayerForChecksum(ip))

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}

		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip, udp, gopacket.Payload([]byte("broken"))))

		meta := &packetMetadata{timestamp: time.Now()}
		go processPacketData(out, buf.Bytes(), meta, metrics.New())
		select {
		case result := <-out:
			t.Errorf("expected no packet output for non-DNS packet, but got: %+v", result)
		case currentTime := <-time.After(500 * time.Millisecond):
			assert.IsType(t, time.Time{}, currentTime)
		}
	})
}

func BenchmarkProcessPacket(b *testing.B) {
	dnsMsg := dns.NewMsg("example.com.", dns.TypeA)
	require.NoError(b, dnsMsg.Pack())

	ip := &layers.IPv4{
		Version:  4,
		IHL:      5,
		TTL:      64,
		Protocol: layers.IPProtocolUDP,
		SrcIP:    []byte{192, 168, 1, 1},
		DstIP:    []byte{10, 0, 0, 1},
	}

	udp := &layers.UDP{
		SrcPort: 12345,
		DstPort: 53,
	}
	require.NoError(b, udp.SetNetworkLayerForChecksum(ip))

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{
		FixLengths:       true,
		ComputeChecksums: true,
	}

	require.NoError(b, gopacket.SerializeLayers(buf, opts, ip, udp, gopacket.Payload(dnsMsg.Data)))
	data := buf.Bytes()
	meta := &packetMetadata{timestamp: time.Now()}

	out := make(chan types.DNSPacket, 1)
	defer close(out)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		processPacketData(out, data, meta, metrics.New())
		<-out
	}
}
