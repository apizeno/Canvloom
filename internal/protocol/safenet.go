package protocol

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrBlockedOutboundTarget = errors.New("outbound target address is blocked by SSRF policy")

// ValidateOutboundURL checks scheme and host against SSRF rules.
// Cloud metadata IPs (169.254.169.254, etc.) and non-HTTP(S) schemes are always blocked.
// Private/loopback IPs are blocked when allowPrivate is false.
func ValidateOutboundURL(rawURL string, allowPrivate bool) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: scheme %q is not allowed", ErrBlockedOutboundTarget, u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("%w: empty host", ErrBlockedOutboundTarget)
	}
	if ip := net.ParseIP(host); ip != nil {
		return checkIP(ip, allowPrivate)
	}
	return nil
}

// NewSafeHTTPClient returns an http.Client whose dialer validates resolved IPs to prevent DNS-rebinding SSRF.
func NewSafeHTTPClient(allowPrivate bool) *http.Client {
	dialer := &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			for _, ipAddr := range ips {
				if err := checkIP(ipAddr.IP, allowPrivate); err != nil {
					return nil, err
				}
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
		},
		MaxIdleConns:          64,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &http.Client{Transport: transport}
}

func checkIP(ip net.IP, allowPrivate bool) error {
	if ip == nil {
		return ErrBlockedOutboundTarget
	}
	// Always block link-local / cloud metadata addresses (e.g., 169.254.169.254, fe80::/10).
	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return fmt.Errorf("%w: link-local/metadata IP %s", ErrBlockedOutboundTarget, ip.String())
	}
	if !allowPrivate && (ip.IsLoopback() || ip.IsPrivate()) {
		return fmt.Errorf("%w: private/loopback IP %s", ErrBlockedOutboundTarget, ip.String())
	}
	return nil
}
