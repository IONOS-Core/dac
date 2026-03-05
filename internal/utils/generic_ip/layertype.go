package generic_ip

import (
	"github.com/gopacket/gopacket"
)

const (
	minIPv4HeaderLength     = 20
	headerVersionIndex      = 0
	headerVersionShiftValue = 4
)

// LayerType is a proxy of type "LayerType" that represents either a LayerTypeIPv4 or a LayerTypeIPv6.
var LayerType gopacket.LayerType

func init() {
	LayerType = gopacket.RegisterLayerType(
		1000,
		gopacket.LayerTypeMetadata{
			Name:    "IPGeneric",
			Decoder: gopacket.DecodeFunc(nil),
		},
	)
}
