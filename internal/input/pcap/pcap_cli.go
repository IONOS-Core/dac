package pcap

import (
	"flag"
	"runtime"
)

var (
	pcapFilePath string
	inputWorkers int
	cnt          int
	ipv4Prefix   int
	ipv6Prefix   int
)

func init() {
	flag.StringVar(&pcapFilePath, "pcap-file", "", "PCAP file to read from")
	flag.IntVar(&inputWorkers, "pcap-input-workers", runtime.NumCPU(), "Number of workers to process packets from PCAP file")
	flag.IntVar(&ipv4Prefix, "src-ipv4-prefix", 32, "IPv4 prefix size for address masking (default: 32, no masking)")
	flag.IntVar(&ipv6Prefix, "src-ipv6-prefix", 128, "IPv6 prefix size for address masking (default: 128, no masking)")
}
