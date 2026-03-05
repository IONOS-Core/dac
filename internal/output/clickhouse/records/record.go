package records

import (
	"net/netip"
	"time"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnsutil"
	"github.com/IONOS-Core/dac/internal/types"
	"github.com/IONOS-Core/dac/internal/utils/database_encoder"
)

type Record struct {
	IndexTime               time.Time
	PacketTime              time.Time
	SrcIP                   netip.Addr
	DstIP                   netip.Addr
	Question                string
	Server                  string
	EdnsOptionsJSON         string
	ExtraJSON               string
	NsJSON                  string
	AnswerJSON              string
	QuestionJSON            string
	Size                    uint16
	MessageID               uint16
	ResponseCode            uint16
	EdnsUdpMessageSize      uint16
	SrcPort                 uint16
	DstPort                 uint16
	Class                   uint16
	Type                    uint16
	OpCode                  uint8
	Protocol                types.TransportProtocol
	IPVersion               types.IPProtocol
	CheckingDisabled        bool
	Edns0Present            bool
	RecursionAvailable      bool
	ZFlag                   bool
	AuthenticatedData       bool
	Truncated               bool
	CompactAnswers          bool
	Delegation              bool
	AuthoritativeAnswer     bool
	RecursionDesired        bool
	Response                bool
	DNSCookiePresent        bool
	EdnsClientSubnetPresent bool
	DoBit                   bool
}

func Append(records []Record, packet types.DNSPacket, originServer string) []Record { // nolint: funlen
	msg := packet.RawDNSMessage

	isEdns0Present := database_encoder.IsEDNS0Present(msg)
	dnsCookiePresent, ednsClientSubnetPresent := database_encoder.ExtractEDNSFeatures(msg)

	indexTime := time.Now().UTC()

	questionJSON := database_encoder.RecordListToJSONString(msg.Question)
	answerJSON := database_encoder.RecordListToJSONString(msg.Answer)
	nsJSON := database_encoder.RecordListToJSONString(msg.Ns)
	extraJSON := database_encoder.RecordListToJSONString(msg.Extra)
	ednsOptionsJSON := database_encoder.RecordListToJSONString(msg.Pseudo)

	var safeMsgLen uint16
	var msgLen = msg.Len()
	if msgLen >= 0 && msgLen < 2^16 {
		safeMsgLen = uint16(msgLen)
	}

	for _, q := range msg.Question {
		records = append(records, Record{
			PacketTime:              packet.Timestamp,
			IndexTime:               indexTime,
			Server:                  originServer,
			IPVersion:               packet.IPProtocolVersion,
			SrcIP:                   packet.SrcIP,
			DstIP:                   packet.DstIP,
			Protocol:                packet.TransportProtocol,
			Response:                msg.Response,
			OpCode:                  msg.Opcode,
			Edns0Present:            isEdns0Present,
			DoBit:                   msg.Security,
			ResponseCode:            msg.Rcode,
			Size:                    safeMsgLen,
			Type:                    dns.RRToType(q),
			Question:                dnsutil.Canonical(q.Header().Name),
			Class:                   q.Header().Class,
			SrcPort:                 packet.SrcPort,
			DstPort:                 packet.DstPort,
			MessageID:               msg.ID,
			AuthoritativeAnswer:     msg.Authoritative,
			Truncated:               msg.Truncated,
			RecursionDesired:        msg.RecursionDesired,
			RecursionAvailable:      msg.RecursionAvailable,
			ZFlag:                   msg.Zero,
			AuthenticatedData:       msg.AuthenticatedData,
			CheckingDisabled:        msg.CheckingDisabled,
			CompactAnswers:          msg.CompactAnswers,
			Delegation:              msg.Delegation,
			QuestionJSON:            questionJSON,
			AnswerJSON:              answerJSON,
			NsJSON:                  nsJSON,
			ExtraJSON:               extraJSON,
			EdnsOptionsJSON:         ednsOptionsJSON,
			DNSCookiePresent:        dnsCookiePresent,
			EdnsClientSubnetPresent: ednsClientSubnetPresent,
			EdnsUdpMessageSize:      msg.UDPSize,
		})
	}

	return records
}
