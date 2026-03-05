package database_encoder

import "codeberg.org/miekg/dns"

func IsEDNS0Present(packet *dns.Msg) (isEdns0Present bool) {
	if packet.Security {
		isEdns0Present = true

		return
	}

	if len(packet.Pseudo) != 0 {
		isEdns0Present = true

		return
	}

	if packet.CompactAnswers {
		isEdns0Present = true

		return
	}

	if packet.Delegation {
		isEdns0Present = true

		return
	}

	if packet.UDPSize > dns.MinMsgSize {
		isEdns0Present = true

		return
	}

	return
}

func IsDNSResponse(msg *dns.Msg) uint8 {
	if msg.Response {
		return 1
	}

	return 0
}

func ExtractEDNSFeatures(msg *dns.Msg) (dnsCookiePresent bool, ednsClientSubnetPresent bool) {
	for _, rr := range msg.Extra {
		if opt, ok := rr.(*dns.OPT); ok {
			for _, option := range opt.Options {
				switch option.(type) {
				case *dns.COOKIE:
					dnsCookiePresent = true
				case *dns.SUBNET:
					ednsClientSubnetPresent = true
				}
			}
		}
	}

	return dnsCookiePresent, ednsClientSubnetPresent
}
