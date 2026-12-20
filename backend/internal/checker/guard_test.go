package checker

import (
	"errors"
	"testing"
)

func TestGuard(t *testing.T) {
	for _, tc := range []struct {
		address string
		allow   bool
	}{
		{"1.1.1.1:443", true},
		{"[2606:4700:4700::1111]:443", true},
		{"[::ffff:8.8.8.8]:80", true},
		{"localhost:80", false},
		{"0.0.0.0:80", false},
		{"127.0.0.1:8080", false},
		{"10.42.0.2:80", false},
		{"10.43.0.1:443", false},
		{"172.16.1.1:80", false},
		{"192.168.1.1:80", false},
		{"169.254.169.254:80", false},
		{"100.100.100.200:80", false},
		{"198.18.0.1:80", false},
		{"224.0.0.1:80", false},
		{"[::1]:80", false},
		{"[::ffff:127.0.0.1]:80", false},
		{"[fd00:ec2::254]:80", false},
		{"[fe80::1%eth0]:80", false},
		{"[64:ff9b::a9fe:a9fe]:80", false},
		{"[2002:7f00:1::]:80", false},
		{"[2001:db8::1]:80", false},
	} {
		t.Run(tc.address, func(t *testing.T) {
			err := guard("tcp", tc.address, nil)
			if (err == nil) != tc.allow {
				t.Fatalf("allow = %v, got error %v", tc.allow, err)
			}
		})
	}
}

func TestClientBlocksLoopback(t *testing.T) {
	client := newClient()
	defer client.CloseIdleConnections()
	resp, err := client.Get("http://127.0.0.1:8080")
	if resp != nil {
		_ = resp.Body.Close()
	}
	if !errors.Is(err, errBlocked) {
		t.Fatalf("expected blocked connection, got %v", err)
	}
}
