package types

import (
	"net/netip"
	"time"

	"codeberg.org/miekg/dns"
)

type DNSPacket struct {
	Timestamp         time.Time
	SrcIP             netip.Addr
	DstIP             netip.Addr
	RawDNSMessage     *dns.Msg
	SrcPort           uint16
	DstPort           uint16
	IPProtocolVersion IPProtocol
	TransportProtocol TransportProtocol
}
