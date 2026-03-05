package database_encoder

import (
	"log/slog"

	"codeberg.org/miekg/dns"
)

func BoolToUint8(b bool) uint8 {
	if b {
		return 1
	}

	return 0
}

func IsNotNil(obj any) uint8 {
	if obj != nil {
		return 1
	}

	return 0
}

func RecordListToJSONString(rrs []dns.RR) string {
	if len(rrs) == 0 {
		return "{}"
	}

	je := encoderPool.Get().(*jsonEncoder)
	je.buf.Reset()

	// we're saving us the usage of a wrapper struct to only marshal the records itself
	je.buf.WriteString(`{"r":`)

	if err := je.enc.Encode(rrs); err != nil {
		je.buf.Reset()
		encoderPool.Put(je)
		slog.Debug("can't marshal to JSON", "error", err)

		return "{}"
	}

	// close outer json
	je.buf.WriteString("}")

	result := je.buf.String()
	encoderPool.Put(je)

	return result
}
