// nolint: funlen
package generic_ip

import (
	"net"
	"testing"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLayerLayerType(t *testing.T) {
	t.Run("ipv4", func(t *testing.T) {
		layer := Layer{isIPv6: false}

		actual := layer.LayerType()

		assert.IsType(t, layers.LayerTypeIPv4, actual)
	})

	t.Run("ipv6", func(t *testing.T) {
		layer := Layer{isIPv6: true}

		actual := layer.LayerType()
		assert.IsType(t, layers.LayerTypeIPv6, actual)
	})
}

func TestLayerDecodeFromBytes(t *testing.T) {
	t.Run("ipv4", func(t *testing.T) {
		ip4 := &layers.IPv4{
			Version:  4,
			IHL:      5,
			TTL:      64,
			Protocol: layers.IPProtocolUDP,
			SrcIP:    []byte{192, 168, 1, 1},
			DstIP:    []byte{8, 8, 8, 8},
		}

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}
		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip4))

		var ipLayer Layer
		require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

		assert.False(t, ipLayer.isIPv6)
	})
	t.Run("ipv6", func(t *testing.T) {
		ip6 := &layers.IPv6{
			Version:    6,
			HopLimit:   64,
			NextHeader: layers.IPProtocolUDP,
			SrcIP:      net.ParseIP("2001::d"),
			DstIP:      net.ParseIP("2001::42"),
		}

		udp := &layers.UDP{
			SrcPort: 1234,
			DstPort: 53,
		}
		require.NoError(t, udp.SetNetworkLayerForChecksum(ip6))

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}
		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip6, udp, gopacket.Payload([]byte("test"))))

		var ipLayer Layer
		require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

		assert.True(t, ipLayer.isIPv6)
	})
	t.Run("inavlid too short header", func(t *testing.T) {
		var ipLayer Layer
		err := ipLayer.DecodeFromBytes([]byte{}, gopacket.NilDecodeFeedback)
		assert.EqualError(t, err, ErrHeaderTooShort.Error())
	})
	t.Run("inavlid ip version", func(t *testing.T) {
		invalidData := make([]byte, 20)

		var ipLayer Layer
		err := ipLayer.DecodeFromBytes(invalidData, gopacket.NilDecodeFeedback)
		assert.EqualError(t, err, ErrIPVersionUnknown.Error())
	})
}

func TestLayerNextLayerType(t *testing.T) {
	t.Run("ipv4", func(t *testing.T) {
		ip4 := &layers.IPv4{
			Version:  4,
			IHL:      5,
			TTL:      64,
			Protocol: layers.IPProtocolUDP,
			SrcIP:    []byte{192, 168, 1, 1},
			DstIP:    []byte{8, 8, 8, 8},
		}

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}
		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip4))

		var ipLayer Layer
		require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

		assert.IsType(t, layers.LayerTypeUDP, ipLayer.NextLayerType())
	})

	t.Run("ipv6", func(t *testing.T) {
		ip6 := &layers.IPv6{
			Version:    6,
			HopLimit:   64,
			NextHeader: layers.IPProtocolUDP,
			SrcIP:      net.ParseIP("2001::1"),
			DstIP:      net.ParseIP("2001::42"),
		}

		udp := &layers.UDP{
			SrcPort: 1234,
			DstPort: 53,
		}
		require.NoError(t, udp.SetNetworkLayerForChecksum(ip6))

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}
		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip6, udp, gopacket.Payload([]byte("test"))))

		var ipLayer Layer
		require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

		assert.IsType(t, layers.LayerTypeUDP, ipLayer.NextLayerType())
	})
}

func TestLayerCanDecode(t *testing.T) {
	var ipLayer Layer
	actual := ipLayer.CanDecode()

	assert.IsType(t, LayerType, actual)
}

func TestLayer_LayerPayload(t *testing.T) {
	t.Run("ipv4", func(t *testing.T) {
		payload := []byte("test payload data")
		ip4 := &layers.IPv4{
			Version:  4,
			IHL:      5,
			TTL:      64,
			Protocol: layers.IPProtocolUDP,
			SrcIP:    []byte{192, 168, 1, 1},
			DstIP:    []byte{8, 8, 8, 8},
		}

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}
		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip4, gopacket.Payload(payload)))

		var ipLayer Layer
		require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

		result := ipLayer.LayerPayload()
		assert.Equal(t, payload, result)
	})

	t.Run("ipv6", func(t *testing.T) {
		payload := []byte("ipv6 test payload")
		ip6 := &layers.IPv6{
			Version:    6,
			HopLimit:   64,
			NextHeader: layers.IPProtocolUDP,
			SrcIP:      net.ParseIP("2001::1"),
			DstIP:      net.ParseIP("2001::42"),
		}

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}
		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip6, gopacket.Payload(payload)))

		var ipLayer Layer
		require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

		result := ipLayer.LayerPayload()
		assert.Equal(t, payload, result)
	})
}

func TestLayer_GetSrcIP(t *testing.T) {
	t.Run("ipv4", func(t *testing.T) {
		expectedSrcIP := []byte{192, 168, 1, 100}
		ip4 := &layers.IPv4{
			Version:  4,
			IHL:      5,
			TTL:      64,
			Protocol: layers.IPProtocolUDP,
			SrcIP:    expectedSrcIP,
			DstIP:    []byte{8, 8, 8, 8},
		}

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}
		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip4))

		var ipLayer Layer
		require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

		result := ipLayer.GetSrcIP()
		assert.Equal(t, expectedSrcIP, result)
	})

	t.Run("ipv6", func(t *testing.T) {
		expectedSrcIP := net.ParseIP("2001:db8::1")
		ip6 := &layers.IPv6{
			Version:    6,
			HopLimit:   64,
			NextHeader: layers.IPProtocolUDP,
			SrcIP:      expectedSrcIP,
			DstIP:      net.ParseIP("2001:db8::2"),
		}

		udp := &layers.UDP{
			SrcPort: 1234,
			DstPort: 53,
		}
		require.NoError(t, udp.SetNetworkLayerForChecksum(ip6))

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}
		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip6, udp))

		var ipLayer Layer
		require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

		result := ipLayer.GetSrcIP()
		assert.EqualValues(t, expectedSrcIP.To16(), result)
	})
}

func TestLayer_GetDstIP(t *testing.T) {
	t.Run("ipv4", func(t *testing.T) {
		expectedDstIP := []byte{8, 8, 4, 4}
		ip4 := &layers.IPv4{
			Version:  4,
			IHL:      5,
			TTL:      64,
			Protocol: layers.IPProtocolUDP,
			SrcIP:    []byte{192, 168, 1, 1},
			DstIP:    expectedDstIP,
		}

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}
		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip4))

		var ipLayer Layer
		require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

		result := ipLayer.GetDstIP()
		assert.Equal(t, expectedDstIP, result)
	})

	t.Run("ipv6", func(t *testing.T) {
		expectedDstIP := net.ParseIP("2001:4860:4860::8888")
		ip6 := &layers.IPv6{
			Version:    6,
			HopLimit:   64,
			NextHeader: layers.IPProtocolUDP,
			SrcIP:      net.ParseIP("2001::1"),
			DstIP:      expectedDstIP,
		}

		udp := &layers.UDP{
			SrcPort: 1234,
			DstPort: 53,
		}
		require.NoError(t, udp.SetNetworkLayerForChecksum(ip6))

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{
			FixLengths:       true,
			ComputeChecksums: true,
		}
		require.NoError(t, gopacket.SerializeLayers(buf, opts, ip6, udp))

		var ipLayer Layer
		require.NoError(t, ipLayer.DecodeFromBytes(buf.Bytes(), gopacket.NilDecodeFeedback))

		result := ipLayer.GetDstIP()
		assert.EqualValues(t, expectedDstIP.To16(), result)
	})
}
