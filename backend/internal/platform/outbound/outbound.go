// Package outbound connects to hosts that people registered, so that it does not become a way into
// the auth app's own host.
package outbound

import (
	"fmt"
	"net"
	"net/netip"
	"syscall"
)

// awsMetadataV6 is the cloud's metadata service, which over IPv4 is link-local.
var awsMetadataV6 = netip.MustParseAddr("fd00:ec2::254")

// NewDialer does not connect to the auth app's own host, a Unix socket or a link-local address,
// whatever the name resolves to. loopback allows the auth app's own host, for development.
func NewDialer(loopback bool) *net.Dialer {
	return &net.Dialer{Control: func(_, address string, _ syscall.RawConn) error {
		to, err := netip.ParseAddrPort(address)
		if err != nil {
			return err
		}
		if !allowed(to.Addr(), loopback) {
			return fmt.Errorf("%s is not allowed", to.Addr())
		}
		return nil
	}}
}

func allowed(ip netip.Addr, loopback bool) bool {
	ip = ip.Unmap().WithZone("")
	switch {
	case ip.IsLoopback():
		return loopback
	case ip.IsUnspecified(), ip.IsMulticast(), ip.IsLinkLocalUnicast(), ip == awsMetadataV6:
		return false
	}
	return true
}
