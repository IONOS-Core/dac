package database_encoder

import (
	"testing"

	"codeberg.org/miekg/dns"
	"github.com/stretchr/testify/assert"
)

func TestIsDNSResponse(t *testing.T) {
	t.Run("is response", func(t *testing.T) {
		msg := &dns.Msg{
			MsgHeader: dns.MsgHeader{Response: true},
		}

		result := IsDNSResponse(msg)

		assert.EqualValues(t, 1, result)
	})

	t.Run("is not response", func(t *testing.T) {
		msg := &dns.Msg{
			MsgHeader: dns.MsgHeader{Response: false},
		}

		result := IsDNSResponse(msg)
		assert.Zero(t, result)
	})
}

func TestIsEDNS0Present(t *testing.T) {
	t.Run("has do bit set", func(t *testing.T) {
		msg := &dns.Msg{
			MsgHeader: dns.MsgHeader{Security: true},
		}

		actual := IsEDNS0Present(msg)

		assert.True(t, actual)
	})
	t.Run("No EDNS", func(t *testing.T) {
		msg := new(dns.Msg)

		actual := IsEDNS0Present(msg)

		assert.EqualValues(t, false, actual)
	})
	t.Run("EDNS present via Pseudo", func(t *testing.T) {
		msg := new(dns.Msg)
		msg.Pseudo = []dns.RR{new(dns.OPT)}

		actual := IsEDNS0Present(msg)

		assert.EqualValues(t, true, actual)
	})
	t.Run("EDNS present via CompactAnswers", func(t *testing.T) {
		msg := new(dns.Msg)
		msg.CompactAnswers = true

		actual := IsEDNS0Present(msg)

		assert.EqualValues(t, true, actual)
	})
	t.Run("EDNS present via Delegation", func(t *testing.T) {
		msg := new(dns.Msg)
		msg.Delegation = true

		actual := IsEDNS0Present(msg)

		assert.EqualValues(t, true, actual)
	})
	t.Run("EDNS present via UDPSize", func(t *testing.T) {
		msg := new(dns.Msg)
		msg.UDPSize = dns.MinMsgSize + 1

		actual := IsEDNS0Present(msg)

		assert.EqualValues(t, true, actual)
	})
}

func TestExtractEDNSFeatures(t *testing.T) {
	t.Run("no edns options", func(t *testing.T) {
		msg := new(dns.Msg)

		dnsCookiePresent, ednsClientSubnetPresent := ExtractEDNSFeatures(msg)

		assert.False(t, dnsCookiePresent)
		assert.False(t, ednsClientSubnetPresent)
	})

	t.Run("with edns options", func(t *testing.T) {
		opt := &dns.OPT{
			Options: []dns.EDNS0{
				&dns.COOKIE{},
				&dns.SUBNET{},
			},
		}

		msg := new(dns.Msg)
		msg.Extra = []dns.RR{opt}

		dnsCookiePresent, ednsClientSubnetPresent := ExtractEDNSFeatures(msg)

		assert.True(t, dnsCookiePresent)
		assert.True(t, ednsClientSubnetPresent)
	})
}
