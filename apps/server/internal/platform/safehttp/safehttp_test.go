package safehttp

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"
)

func TestIsPublic(t *testing.T) {
	for ip, want := range map[string]bool{
		"8.8.8.8": true, "2606:4700::1111": true,
		"127.0.0.1": false, "169.254.169.254": false, "10.0.0.4": false,
		"172.18.0.2": false, "100.100.1.1": false, "::1": false, "::ffff:127.0.0.1": false, "0.0.0.0": false,
	} {
		if got := IsPublic(netip.MustParseAddr(ip)); got != want {
			t.Errorf("%s: got %v want %v", ip, got, want)
		}
	}
}

func TestClientRefusesLoopback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	if _, err := NewClient(2 * time.Second).Get(srv.URL); err == nil {
		t.Fatal("expected loopback fetch to be blocked")
	}
}
