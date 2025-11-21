package readers

import (
	"net/netip"
)

// Ip address reader interface
type IpAddrReader interface {
	// read and return next available ip
	Next() (netip.Addr, error)
	// returns true if reader reach end of data source
	EOF() bool
}
