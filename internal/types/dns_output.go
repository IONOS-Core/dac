package types

import "context"

// A DNSOutput must take care of stopping processing when the provided context is cancelled.
type DNSOutput interface {
	Configure(ctx context.Context, metrics MetricCollector) error
	Process(in <-chan DNSPacket) error
}
