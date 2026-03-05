package generic_ip

import "errors"

var (
	ErrHeaderTooShort   = errors.New("packet too short for IP header")
	ErrIPVersionUnknown = errors.New("unknown IP version")
)
