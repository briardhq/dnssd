package dnssd

import (
	"testing"

	"github.com/miekg/dns"
)

// A message for an interface has to leave by it. The socket is asked afterwards, because what is on
// the wire can only be seen from another machine.
func TestMulticastLeavesByTheInterfaceItIsFor(t *testing.T) {
	conn, err := newMDNSConn()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.close()

	tested := 0
	for _, iface := range MulticastInterfaces() {
		msg := new(dns.Msg)
		msg.SetQuestion("_test._tcp.local.", dns.TypePTR)

		if conn.ipv4 != nil && conn.writeMsgTo(msg, iface, AddrIPv4LinkLocalMulticast) == nil {
			got, err := conn.ipv4.MulticastInterface()
			if err != nil || got == nil || got.Index != iface.Index {
				t.Errorf("IPv4 message for %s left by %v (%v)", iface.Name, got, err)
			}
			tested++
		}
		if conn.ipv6 != nil && conn.writeMsgTo(msg, iface, AddrIPv6LinkLocalMulticast) == nil {
			got, err := conn.ipv6.MulticastInterface()
			if err != nil || got == nil || got.Index != iface.Index {
				t.Errorf("IPv6 message for %s left by %v (%v)", iface.Name, got, err)
			}
			tested++
		}
	}
	if tested == 0 {
		t.Skip("no interface took a message")
	}
}
