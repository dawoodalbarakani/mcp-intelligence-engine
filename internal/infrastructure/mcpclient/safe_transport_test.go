package mcpclient

import (
	"context"
	"errors"
	"net"
	"testing"
)

type staticResolver struct { addresses []net.IPAddr; err error }
func (r staticResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) { return r.addresses, r.err }

func TestSafeDialContextRejectsPrivateResolvedAddressBeforeDial(t *testing.T) {
	dialCalled := false
	dial := func(context.Context, string, string) (net.Conn, error) {
		dialCalled = true
		return nil, errors.New("should not dial")
	}
	_, err := safeDialContext(context.Background(), staticResolver{addresses: []net.IPAddr{{IP: net.ParseIP("10.0.0.8")}}}, dial, "tcp", "provider.example:443")
	if err == nil { t.Fatal("expected private address to be rejected") }
	if dialCalled { t.Fatal("dialer must not be called for a private address") }
}

func TestSafeDialContextRejectsMixedPublicAndPrivateDNSAnswers(t *testing.T) {
	dialCalled := false
	dial := func(context.Context, string, string) (net.Conn, error) {
		dialCalled = true
		return nil, errors.New("should not dial")
	}
	_, err := safeDialContext(context.Background(), staticResolver{addresses: []net.IPAddr{
		{IP: net.ParseIP("93.184.216.34")}, {IP: net.ParseIP("127.0.0.1")},
	}}, dial, "tcp", "provider.example:443")
	if err == nil { t.Fatal("expected mixed DNS answers to be rejected") }
	if dialCalled { t.Fatal("dialer must not be called when any DNS answer is unsafe") }
}

func TestSafeDialContextPinsConnectionToResolvedPublicIP(t *testing.T) {
	want := "93.184.216.34:443"
	var got string
	dial := func(_ context.Context, network, address string) (net.Conn, error) {
		got = address
		return nil, errors.New("stop after inspecting pinned address")
	}
	_, _ = safeDialContext(context.Background(), staticResolver{addresses: []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}}, dial, "tcp", "provider.example:443")
	if got != want { t.Fatalf("dial target = %q, want pinned address %q", got, want) }
}

func TestSafeDialContextRejectsMissingDNSAnswers(t *testing.T) {
	_, err := safeDialContext(context.Background(), staticResolver{}, func(context.Context, string, string) (net.Conn, error) {
		t.Fatal("dialer must not run without DNS answers")
		return nil, nil
	}, "tcp", "provider.example:443")
	if err == nil { t.Fatal("expected empty DNS response to be rejected") }
}

func TestSafeDialContextRejectsCarrierGradeNATAndDocumentationRanges(t *testing.T) {
	for _, address := range []string{"100.64.0.1", "192.0.2.10", "198.51.100.20", "203.0.113.7"} {
		_, err := safeDialContext(context.Background(), staticResolver{addresses: []net.IPAddr{{IP: net.ParseIP(address)}}}, func(context.Context, string, string) (net.Conn, error) {
			t.Fatalf("dialer must not run for reserved address %s", address)
			return nil, nil
		}, "tcp", "provider.example:443")
		if err == nil { t.Errorf("expected reserved address %s to be rejected", address) }
	}
}

func TestSafeDialContextRejectsIPv4MappedPrivateAddress(t *testing.T) {
	_, err := safeDialContext(context.Background(), staticResolver{addresses: []net.IPAddr{{IP: net.ParseIP("::ffff:127.0.0.1")}}}, func(context.Context, string, string) (net.Conn, error) {
		t.Fatal("dialer must not run for an IPv4-mapped loopback address")
		return nil, nil
	}, "tcp", "provider.example:443")
	if err == nil { t.Fatal("expected IPv4-mapped loopback address to be rejected") }
}
