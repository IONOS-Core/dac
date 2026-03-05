package generic_ip

import (
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

var _ gopacket.DecodingLayer = (*Layer)(nil)

// Layer is a proxy for a IPv4 and IPv6 layer which implements the DecodingLayer interface.
type Layer struct {
	layers.BaseLayer

	ipv4Layer layers.IPv4
	ipv6Layer layers.IPv6
	isIPv6    bool
}

func (i *Layer) LayerType() gopacket.LayerType {
	if i.isIPv6 {
		return layers.LayerTypeIPv6
	}

	return layers.LayerTypeIPv4
}

func (i *Layer) DecodeFromBytes(data []byte, df gopacket.DecodeFeedback) error {
	if len(data) < minIPv4HeaderLength {
		return ErrHeaderTooShort
	}

	version := data[headerVersionIndex] >> headerVersionShiftValue

	switch version {
	case 4:
		i.isIPv6 = false

		return i.ipv4Layer.DecodeFromBytes(data, df)
	case 6:
		i.isIPv6 = true

		return i.ipv6Layer.DecodeFromBytes(data, df)
	}

	return ErrIPVersionUnknown
}

func (ip *Layer) CanDecode() gopacket.LayerClass {
	return LayerType
}

func (i *Layer) NextLayerType() gopacket.LayerType {
	if i.isIPv6 {
		return i.ipv6Layer.NextLayerType()
	}

	return i.ipv4Layer.NextLayerType()
}

func (i *Layer) LayerPayload() []byte {
	if i.isIPv6 {
		return i.ipv6Layer.LayerPayload()
	}

	return i.ipv4Layer.LayerPayload()
}

func (i *Layer) GetSrcIP() []byte {
	if i.isIPv6 {
		return i.ipv6Layer.SrcIP
	}

	return i.ipv4Layer.SrcIP
}

func (i *Layer) GetDstIP() []byte {
	if i.isIPv6 {
		return i.ipv6Layer.DstIP
	}

	return i.ipv4Layer.DstIP
}
