package database_encoder

import (
	"testing"

	"codeberg.org/miekg/dns"
	"github.com/stretchr/testify/assert"
)

func TestBoolToUint8(t *testing.T) {
	t.Run("true", func(t *testing.T) {
		result := BoolToUint8(true)
		assert.Equal(t, uint8(1), result)
	})

	t.Run("false", func(t *testing.T) {
		result := BoolToUint8(false)
		assert.Equal(t, uint8(0), result)
	})
}

func TestIsNotNil(t *testing.T) {
	t.Run("not nil", func(t *testing.T) {
		obj := "test"
		result := IsNotNil(obj)
		assert.Equal(t, uint8(1), result)
	})

	t.Run("nil", func(t *testing.T) {
		result := IsNotNil(nil)
		assert.Equal(t, uint8(0), result)
	})
}

func TestRecordListToJSONString(t *testing.T) {
	t.Run("empty list", func(t *testing.T) {
		result := RecordListToJSONString([]dns.RR{})
		assert.JSONEq(t, "{}", result)
	})

	t.Run("non-empty list", func(t *testing.T) {
		rrs := []dns.RR{
			&dns.A{
				Hdr: dns.Header{
					Name:  "example.com.",
					Class: dns.ClassINET,
					TTL:   3600,
				},
			},
		}
		result := RecordListToJSONString(rrs)
		expected := `{"r":[{"Addr":"", "Hdr":{"Name":"example.com.","Class": 1,"TTL": 3600}}]}`
		assert.JSONEq(t, expected, result)
	})
}

func BenchmarkRecordListToJSONString(b *testing.B) {
	rrs := []dns.RR{
		&dns.A{
			Hdr: dns.Header{
				Name:  "example.com.",
				Class: dns.ClassINET,
				TTL:   3600,
			},
		},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		RecordListToJSONString(rrs)
	}
}
