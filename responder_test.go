package dnssd

import (
	"context"
	"github.com/miekg/dns"
	"net"
	"testing"
	"time"
)

func TestRemove(t *testing.T) {
	cfg := Config{
		Name: "Test",
		Type: "_asdf._tcp",
		Port: 1234,
	}
	si, err := NewService(cfg)
	if err != nil {
		t.Fatal(err)
	}

	msg := new(dns.Msg)
	msg.Answer = []dns.RR{SRV(si), TXT(si)}

	answers := []dns.RR{SRV(si), TXT(si), PTR(si)}
	unknown := remove(msg.Answer, answers)

	if x := len(unknown); x != 1 {
		t.Fatal(x)
	}

	rr := unknown[0]
	if _, ok := rr.(*dns.PTR); !ok {
		t.Fatal("Invalid type", rr)
	}
}

func TestRegisterServiceWithExplicitIP(t *testing.T) {
	cfg := Config{
		Host:   "Computer",
		Name:   "Test",
		Type:   "_asdf._tcp",
		Domain: "local",
		Port:   12345,
		Ifaces: []string{"lo0"},
	}
	sv, err := NewService(cfg)
	if err != nil {
		t.Fatal(err)
	}
	sv.ifaceIPs = map[string][]net.IP{
		"lo0": []net.IP{net.IP{192, 168, 0, 123}},
	}

	conn := newTestConn()
	otherConn := newTestConn()
	conn.in = otherConn.out
	conn.out = otherConn.in

	ctx, cancel := context.WithCancel(context.Background())
	t.Run("resolver", func(t *testing.T) {
		t.Parallel()

		lookupCtx, lookupCancel := context.WithTimeout(ctx, 5*time.Second)

		defer lookupCancel()
		defer cancel()

		srv, err := lookupInstance(lookupCtx, "Test._asdf._tcp.local.", otherConn)
		if err != nil {
			t.Fatal(err)
		}

		if is, want := srv.Name, "Test"; is != want {
			t.Fatalf("%v != %v", is, want)
		}

		if is, want := srv.Type, "_asdf._tcp"; is != want {
			t.Fatalf("%v != %v", is, want)
		}

		if is, want := srv.Host, "Computer"; is != want {
			t.Fatalf("%v != %v", is, want)
		}

		ips := srv.IPsAtInterface(&net.Interface{Name: "lo0"})
		if is, want := len(ips), 1; is != want {
			t.Fatalf("%v != %v", is, want)
		}

		if is, want := ips[0].String(), "192.168.0.123"; is != want {
			t.Fatalf("%v != %v", is, want)
		}
	})

	t.Run("responder", func(t *testing.T) {
		t.Parallel()

		r := newResponder(conn)
		r.addManaged(sv) // don't probe
		r.Respond(ctx)
	})
}

// A question is answered on the interfaces the service is registered on, and on no other.
func TestQueryAtOtherInterfaceIsNotAnswered(t *testing.T) {
	for _, tc := range []struct {
		ifaces   []string
		answered bool
	}{
		{[]string{"eth0"}, true},
		{[]string{"eth1"}, false},
		{nil, true}, // registered everywhere
	} {
		sv, err := NewService(Config{
			Host:   "Computer",
			Name:   "Test",
			Type:   "_asdf._tcp",
			Port:   12345,
			Ifaces: tc.ifaces,
		})
		if err != nil {
			t.Fatal(err)
		}

		conn := newTestConn()
		r := newResponder(conn)
		msg := new(dns.Msg)
		msg.SetQuestion("_asdf._tcp.local.", dns.TypePTR)
		r.handleQuery(&Request{
			msg:   msg,
			from:  &net.UDPAddr{IP: net.IP{192, 168, 0, 1}, Port: 5353},
			iface: &net.Interface{Index: 1, Name: "eth0"},
		}, []*Service{&sv})

		answered := false
		select {
		case <-conn.out:
			answered = true
		case <-time.After(100 * time.Millisecond):
		}
		if answered != tc.answered {
			t.Errorf("registered at %v, asked at eth0: answered %v, want %v", tc.ifaces, answered, tc.answered)
		}
	}
}
