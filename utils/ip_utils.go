package utils

import "net/netip"

// convert ipv4 to uint
func IPv4ToUint32(ip netip.Addr) uint32 {
	ip4 := ip.As4()
	// if ip4 == nil {
	// 	return 0 // not IPv4
	// }

	return uint32(ip4[0])<<24 |
		uint32(ip4[1])<<16 |
		uint32(ip4[2])<<8 |
		uint32(ip4[3])
}
