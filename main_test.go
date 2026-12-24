package main

import (
	"net"
	"testing"
)

func TestURL(t *testing.T) {
	if !valid("https://example.com") || valid("file:///etc/passwd") || valid("http://example.com:22") {
		t.Fatal("URL validation")
	}
}
func TestPrivateIP(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "10.0.0.1", "169.254.169.254", "::1"} {
		if publicIP(net.ParseIP(s)) {
			t.Fatal(s)
		}
	}
}

func TestCombinedURL(t *testing.T) {
	if valid("https://www.google.comhttps://www.cloudflare.com") {
		t.Fatal("combined URL accepted")
	}
}
func TestInterval(t *testing.T) {
	if interval(0) != 30 || interval(9000) != 3600 || interval(60) != 60 {
		t.Fatal("interval")
	}
}
func TestReservedIP(t *testing.T) {
	for _, s := range []string{"100.64.0.1", "198.18.0.1", "192.0.2.1", "2001:db8::1"} {
		if publicIP(net.ParseIP(s)) {
			t.Fatal(s)
		}
	}
}
