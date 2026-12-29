package outbound

import (
	"context"
	"net"
	"net/netip"
	"path/filepath"
	"testing"
)

func TestAllowedAddresses(t *testing.T) {
	for address, want := range map[string]bool{
		"10.0.0.5": true, "192.168.1.2": true, "203.0.113.1": true, "fd00::1": true,
		"127.0.0.1": false, "::1": false, "::ffff:127.0.0.1": false, "0.0.0.0": false, "::": false,
		"169.254.169.254": false, "169.254.170.2": false, "::ffff:169.254.169.254": false, "fe80::1%eth0": false, "fd00:ec2::254": false, "224.0.0.1": false,
	} {
		if got := allowed(netip.MustParseAddr(address), false); got != want {
			t.Errorf("%s = %v", address, got)
		}
	}
	if !allowed(netip.MustParseAddr("127.0.0.1"), true) || allowed(netip.MustParseAddr("169.254.169.254"), true) {
		t.Error("development allows loopback only")
	}
}

func TestAUnixSocketIsNotConnected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if conn, err := NewDialer(true).DialContext(context.Background(), "unix", path); err == nil {
		_ = conn.Close()
		t.Error("connected")
	}
}
