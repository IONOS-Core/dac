package types

import "context"

// A DNSInput must take care of cancelling the provided context when finished.
type DNSInput interface {
	Configure(ctx context.Context, stop context.CancelFunc, metrics MetricCollector) error
	Process(out chan<- DNSPacket) error
}
