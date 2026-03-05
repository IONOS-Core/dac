package columns

import (
	"github.com/ClickHouse/ch-go/proto"
	"github.com/IONOS-Core/dac/internal/output/clickhouse/records"
	"github.com/IONOS-Core/dac/internal/types"
)

type Columns struct {
	PacketTime              proto.ColDateTime64
	IndexTime               proto.ColDateTime64
	Server                  proto.ColStr
	IPVersion               proto.ColEnum8
	SrcIP                   proto.ColIPv6
	DstIP                   proto.ColIPv6
	Protocol                proto.ColEnum8
	Response                proto.ColBool
	OpCode                  proto.ColUInt8
	Class                   proto.ColUInt16
	Type                    proto.ColUInt16
	Edns0Present            proto.ColBool
	DoBit                   proto.ColBool
	ResponseCode            proto.ColUInt16
	Question                proto.ColStr
	Size                    proto.ColUInt16
	SrcPort                 proto.ColUInt16
	DstPort                 proto.ColUInt16
	MessageID               proto.ColUInt16
	AuthoritativeAnswer     proto.ColBool
	Truncated               proto.ColBool
	RecursionDesired        proto.ColBool
	RecursionAvailable      proto.ColBool
	ZFlag                   proto.ColBool
	AuthenticatedData       proto.ColBool
	CheckingDisabled        proto.ColBool
	CompactAnswers          proto.ColBool
	Delegation              proto.ColBool
	QuestionJSON            proto.ColJSONStr
	AnswerJSON              proto.ColJSONStr
	NsJSON                  proto.ColJSONStr
	ExtraJSON               proto.ColJSONStr
	EdnsOptionsJSON         proto.ColJSONStr
	DNSCookiePresent        proto.ColBool
	EdnsClientSubnetPresent proto.ColBool
	EdnsUdpMessageSize      proto.ColUInt16
}

func NewClickHouseColumns() *Columns {
	cols := &Columns{}

	cols.PacketTime.WithPrecision(proto.PrecisionMilli)
	cols.IndexTime.WithPrecision(proto.PrecisionMilli)

	return cols
}

func (c *Columns) Reset() {
	c.PacketTime.Reset()
	c.IndexTime.Reset()
	c.Server.Reset()
	c.IPVersion.Reset()
	c.SrcIP.Reset()
	c.DstIP.Reset()
	c.Protocol.Reset()
	c.Response.Reset()
	c.OpCode.Reset()
	c.Class.Reset()
	c.Type.Reset()
	c.Edns0Present.Reset()
	c.DoBit.Reset()
	c.ResponseCode.Reset()
	c.Question.Reset()
	c.Size.Reset()
	c.SrcPort.Reset()
	c.DstPort.Reset()
	c.MessageID.Reset()
	c.AuthoritativeAnswer.Reset()
	c.Truncated.Reset()
	c.RecursionDesired.Reset()
	c.RecursionAvailable.Reset()
	c.ZFlag.Reset()
	c.AuthenticatedData.Reset()
	c.CheckingDisabled.Reset()
	c.CompactAnswers.Reset()
	c.Delegation.Reset()
	c.QuestionJSON.Reset()
	c.AnswerJSON.Reset()
	c.NsJSON.Reset()
	c.ExtraJSON.Reset()
	c.EdnsOptionsJSON.Reset()
	c.DNSCookiePresent.Reset()
	c.EdnsClientSubnetPresent.Reset()
	c.EdnsUdpMessageSize.Reset()
}

func (c *Columns) Append(record *records.Record) {
	c.PacketTime.Append(record.PacketTime)
	c.IndexTime.Append(record.IndexTime)
	c.Server.Append(record.Server)
	c.IPVersion.Append(proto.Enum8(record.IPVersion))
	c.SrcIP.Append(proto.ToIPv6(record.SrcIP))
	c.DstIP.Append(proto.ToIPv6(record.DstIP))
	c.Protocol.Append((proto.Enum8(record.Protocol)))
	c.Response.Append(record.Response)
	c.OpCode.Append(record.OpCode)
	c.Class.Append(record.Class)
	c.Type.Append(record.Type)
	c.Edns0Present.Append(record.Edns0Present)
	c.DoBit.Append(record.DoBit)
	c.ResponseCode.Append(record.ResponseCode)
	c.Question.Append(record.Question)
	c.Size.Append(record.Size)
	c.SrcPort.Append(record.SrcPort)
	c.DstPort.Append(record.DstPort)
	c.MessageID.Append(record.MessageID)
	c.AuthoritativeAnswer.Append(record.AuthoritativeAnswer)
	c.Truncated.Append(record.Truncated)
	c.RecursionDesired.Append(record.RecursionDesired)
	c.RecursionAvailable.Append(record.RecursionAvailable)
	c.ZFlag.Append(record.ZFlag)
	c.AuthenticatedData.Append(record.AuthenticatedData)
	c.CheckingDisabled.Append(record.CheckingDisabled)
	c.CompactAnswers.Append(record.CompactAnswers)
	c.Delegation.Append(record.Delegation)
	c.QuestionJSON.Append(record.QuestionJSON)
	c.AnswerJSON.Append(record.AnswerJSON)
	c.NsJSON.Append(record.NsJSON)
	c.ExtraJSON.Append(record.ExtraJSON)
	c.EdnsOptionsJSON.Append(record.EdnsOptionsJSON)
	c.DNSCookiePresent.Append(record.DNSCookiePresent)
	c.EdnsClientSubnetPresent.Append(record.EdnsClientSubnetPresent)
	c.EdnsUdpMessageSize.Append(record.EdnsUdpMessageSize)
}

func (c *Columns) Input() proto.Input {
	return proto.Input{
		{Name: "PacketTime", Data: c.PacketTime},
		{Name: "IndexTime", Data: c.IndexTime},
		{Name: "Server", Data: c.Server},
		{Name: "IPVersion", Data: proto.Wrap(&c.IPVersion, types.CHIPProtocolDDL)},
		{Name: "SrcIP", Data: c.SrcIP},
		{Name: "DstIP", Data: c.DstIP},
		{Name: "Protocol", Data: proto.Wrap(&c.Protocol, types.CHTransportProtocolDDL)},
		{Name: "Response", Data: c.Response},
		{Name: "OpCode", Data: c.OpCode},
		{Name: "Class", Data: c.Class},
		{Name: "Type", Data: c.Type},
		{Name: "Edns0Present", Data: c.Edns0Present},
		{Name: "DoBit", Data: c.DoBit},
		{Name: "ResponseCode", Data: c.ResponseCode},
		{Name: "Question", Data: c.Question},
		{Name: "Size", Data: c.Size},
		{Name: "SrcPort", Data: c.SrcPort},
		{Name: "DstPort", Data: c.DstPort},
		{Name: "MessageID", Data: c.MessageID},
		{Name: "AuthoritativeAnswer", Data: c.AuthoritativeAnswer},
		{Name: "Truncated", Data: c.Truncated},
		{Name: "RecursionDesired", Data: c.RecursionDesired},
		{Name: "RecursionAvailable", Data: c.RecursionAvailable},
		{Name: "ZFlag", Data: c.ZFlag},
		{Name: "AuthenticatedData", Data: c.AuthenticatedData},
		{Name: "CheckingDisabled", Data: c.CheckingDisabled},
		{Name: "CompactAnswers", Data: c.CompactAnswers},
		{Name: "Delegation", Data: c.Delegation},
		{Name: "QuestionJson", Data: &c.QuestionJSON},
		{Name: "AnswerJson", Data: &c.AnswerJSON},
		{Name: "NsJson", Data: &c.NsJSON},
		{Name: "ExtraJson", Data: &c.ExtraJSON},
		{Name: "EdnsOptionsJson", Data: &c.EdnsOptionsJSON},
		{Name: "DNSCookiePresent", Data: c.DNSCookiePresent},
		{Name: "EdnsClientSubnetPresent", Data: c.EdnsClientSubnetPresent},
		{Name: "EdnsUdpMessageSize", Data: c.EdnsUdpMessageSize},
	}
}
