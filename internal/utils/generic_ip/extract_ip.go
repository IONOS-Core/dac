package generic_ip

import (
	"net/netip"
)

func ExtractIPv4(ipLayer Layer, prefix int) (srcIP, dstIP netip.Addr) {
	srcIP = netip.AddrFrom4([4]byte(ipLayer.GetSrcIP()))
	dstIP = netip.AddrFrom4([4]byte(ipLayer.GetDstIP()))
	if prefix < 32 {
		srcIP = netip.PrefixFrom(srcIP, prefix).Masked().Addr()
		dstIP = netip.PrefixFrom(dstIP, prefix).Masked().Addr()
	}

	return
}

func ExtractIPv6(ipLayer Layer, prefix int) (srcIP, dstIP netip.Addr) {
	srcIP = netip.AddrFrom16([16]byte(ipLayer.GetSrcIP()))
	dstIP = netip.AddrFrom16([16]byte(ipLayer.GetDstIP()))
	if prefix < 128 {
		srcIP = netip.PrefixFrom(srcIP, prefix).Masked().Addr()
		dstIP = netip.PrefixFrom(dstIP, prefix).Masked().Addr()
	}

	return
}
