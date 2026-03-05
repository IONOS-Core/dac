package generic_ip

import (
	"net"
	"testing"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractIPv4(t *testing.T) {
	t.Run("ok/prefix-32", func(t *testing.T) {
		ip4Layer := &layers.IPv4{
			Version:  4,
			IHL:      5,
			TTL:      64,
			Protocol: layers.IPProtocolUDP,
			SrcIP:    []byte{192, 168, 1, 1},
			DstIP:    []byte{10, 0, 0, 1},
		}

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}
		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip4Layer))

		ipLayer := new(Layer)
		require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

		srcIP, dstIP := ExtractIPv4(*ipLayer, 32)

		assert.EqualValues(t, "192.168.1.1", srcIP.String())
		assert.EqualValues(t, "10.0.0.1", dstIP.String())
	})
	t.Run("ok/prefix-24", func(t *testing.T) {
		ip4Layer := &layers.IPv4{
			Version:  4,
			IHL:      5,
			TTL:      64,
			Protocol: layers.IPProtocolUDP,
			SrcIP:    []byte{192, 168, 1, 1},
			DstIP:    []byte{10, 0, 0, 1},
		}

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}
		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip4Layer))

		ipLayer := new(Layer)
		require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

		srcIP, dstIP := ExtractIPv4(*ipLayer, 24)

		assert.EqualValues(t, "192.168.1.0", srcIP.String())
		assert.EqualValues(t, "10.0.0.0", dstIP.String())
	})
}

func TestExtractIPv6(t *testing.T) {
	ip6Layer := &layers.IPv6{
		Version:    6,
		HopLimit:   64,
		NextHeader: layers.IPProtocolUDP,
		SrcIP:      net.ParseIP("fe80::1234:5"),
		DstIP:      net.ParseIP("fe80::1234:1"),
	}
	udp := &layers.UDP{
		SrcPort: 1234,
		DstPort: 53,
	}
	require.NoError(t, udp.SetNetworkLayerForChecksum(ip6Layer))

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{
		FixLengths:       true,
		ComputeChecksums: true,
	}
	require.NoError(t, gopacket.SerializeLayers(buf, opts, ip6Layer, udp))

	ipLayer := new(Layer)
	require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

	t.Run("ok/prefix-128", func(t *testing.T) {
		srcIP, dstIP := ExtractIPv6(*ipLayer, 128)

		assert.EqualValues(t, "fe80::1234:5", srcIP.String())
		assert.EqualValues(t, "fe80::1234:1", dstIP.String())
	})
	t.Run("ok/prefix-64", func(t *testing.T) {
		srcIP, dstIP := ExtractIPv6(*ipLayer, 64)

		assert.EqualValues(t, "fe80::", srcIP.String())
		assert.EqualValues(t, "fe80::", dstIP.String())
	})
}

func BenchmarkExtractIPv4(b *testing.B) {
	ip4Layer := &layers.IPv4{
		Version:  4,
		IHL:      5,
		TTL:      64,
		Protocol: layers.IPProtocolUDP,
		SrcIP:    []byte{192, 168, 1, 1},
		DstIP:    []byte{10, 0, 0, 1},
	}

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{
		FixLengths:       true,
		ComputeChecksums: true,
	}
	require.NoError(b, gopacket.SerializeLayers(buf, opts, ip4Layer))

	ipLayer := new(Layer)
	require.NoError(b, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		ExtractIPv4(*ipLayer, 16)
	}

}

func BenchmarkExtractIPv6(b *testing.B) {
	ip6Layer := &layers.IPv6{
		Version:    6,
		HopLimit:   64,
		NextHeader: layers.IPProtocolUDP,
		SrcIP:      net.ParseIP("fe80::1234:5"),
		DstIP:      net.ParseIP("fe80::1234:1"),
	}

	udp := &layers.UDP{
		SrcPort: 1234,
		DstPort: 53,
	}
	require.NoError(b, udp.SetNetworkLayerForChecksum(ip6Layer))

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{
		FixLengths:       true,
		ComputeChecksums: true,
	}
	require.NoError(b, gopacket.SerializeLayers(buf, opts, ip6Layer, udp))

	ipLayer := new(Layer)
	require.NoError(b, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		ExtractIPv6(*ipLayer, 64)
	}
}
