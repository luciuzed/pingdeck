package checker

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

var errBlocked = errors.New("monitor destination is not a public address")

// These ranges can pass IsGlobalUnicast even though they are reserved,
// used for translation or shared inside a provider's network.
var excluded = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}

var globalIPv6 = netip.MustParsePrefix("2000::/3")

// Control runs after DNS resolution, including on new connections for redirects.
func guard(_, address string, _ syscall.RawConn) error {
	dst, err := netip.ParseAddrPort(address)
	if err != nil || dst.Addr().Zone() != "" {
		return errBlocked
	}
	ip := dst.Addr().Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return errBlocked
	}
	if ip.Is6() && !globalIPv6.Contains(ip) {
		return errBlocked
	}
	for _, block := range excluded {
		if block.Contains(ip) {
			return errBlocked
		}
	}
	return nil
}

func newClient() *http.Client {
	dialer := &net.Dialer{Control: guard}
	return &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			// A redirect can itself be the expected response.
			return http.ErrUseLastResponse
		},
		Transport: &http.Transport{
			DialContext:            dialer.DialContext,
			IdleConnTimeout:        90 * time.Second,
			MaxResponseHeaderBytes: 64 << 10,
		},
	}
}
