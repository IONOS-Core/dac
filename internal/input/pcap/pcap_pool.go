package pcap

import (
	"sync"
	"time"

	"codeberg.org/miekg/dns"
	"github.com/IONOS-Core/dac/internal/utils/generic_ip"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

var packetRawDataPool = sync.Pool{
	New: func() any {
		buf := make([]byte, 0, 4096)

		return &buf
	},
}

var packetMetadataPool = sync.Pool{
	New: func() any {
		return &packetMetadata{}
	},
}

// packetMetadata currently contains only used metadata
type packetMetadata struct {
	timestamp time.Time
}

var parserPool = sync.Pool{
	New: func() any {
		state := &parserState{
			decodedLayers: make([]gopacket.LayerType, 0, 3),
			dnsMsg:        new(dns.Msg),
		}
		state.parser = gopacket.NewDecodingLayerParser(generic_ip.LayerType, &state.ipLayer, &state.udpLayer, &state.tcpLayer)

		return state
	},
}

type parserState struct {
	tcpLayer      layers.TCP
	udpLayer      layers.UDP
	parser        *gopacket.DecodingLayerParser
	dnsMsg        *dns.Msg
	decodedLayers []gopacket.LayerType
	ipLayer       generic_ip.Layer
}

func (state *parserState) reset() {
	state.decodedLayers = state.decodedLayers[:0]
	state.dnsMsg.Reset()
	state.dnsMsg.Security = false
	state.dnsMsg.CompactAnswers = false
	state.dnsMsg.Delegation = false
	state.dnsMsg.Version = 0
	state.dnsMsg.UDPSize = 0
}
