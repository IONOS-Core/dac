package types

type IPProtocol int8
type TransportProtocol int8

const (
	IPV4            IPProtocol = 4
	IPV6            IPProtocol = 6
	CHIPProtocolDDL            = "'IPv4' = 4, 'IPv6' = 6"

	UDP                    TransportProtocol = 17
	TCP                    TransportProtocol = 6
	CHTransportProtocolDDL                   = "'UDP' = 17, 'TCP' = 6"
)
