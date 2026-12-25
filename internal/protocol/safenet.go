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

const maxSafeRedirects = 5

type safeDialAuthKey struct{}

type safeDialAuth struct {
	allowPrivate     bool
	expectedHostPort string
}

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
	if !allowPrivate && strings.EqualFold(host, "localhost") {
		return fmt.Errorf("%w: loopback host %q is blocked", ErrBlockedOutboundTarget, host)
	}
	if ip := net.ParseIP(host); ip != nil {
		return checkIP(ip, allowPrivate)
	}
	return nil
}

// SameOrigin reports whether two HTTP(S) URLs share the exact same scheme and normalized host:port.
func SameOrigin(a, b string) bool {
	ua, errA := url.Parse(strings.TrimSpace(a))
	ub, errB := url.Parse(strings.TrimSpace(b))
	if errA != nil || errB != nil {
		return false
	}
	if !strings.EqualFold(ua.Scheme, ub.Scheme) {
		return false
	}
	return strings.EqualFold(canonicalHostPort(ua), canonicalHostPort(ub))
}

func canonicalHostPort(u *url.URL) string {
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if port == "" {
		if strings.EqualFold(u.Scheme, "https") {
			port = "443"
		} else {
			port = "80"
		}
	}
	return net.JoinHostPort(host, port)
}

// NewSafeHTTPClient returns an http.Client whose dialer validates resolved IPs to prevent DNS-rebinding SSRF,
// validates every redirect hop, and strips sensitive auth headers across origins.
func NewSafeHTTPClient(allowPrivate bool) *http.Client {
	return newSafeClient(allowPrivate, "", true, 0)
}

// NewSafeAssetHTTPClient returns a hardened http.Client for untrusted asset downloads:
//   - disables HTTP_PROXY/HTTPS_PROXY bypasses
//   - validates DNS-resolved IPs on actual dial (blocks link-local/metadata always, private/loopback unless allowPrivate)
//   - caps redirects and validates every redirect target
//   - strips Authorization/Cookie/API-key headers on cross-origin redirects
func NewSafeAssetHTTPClient(allowPrivate bool, timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 45 * time.Second
	}
	return newSafeClient(allowPrivate, "", false, timeout)
}

// NewSafeOriginScopedAssetClient returns a hardened http.Client that permits private/loopback
// connections ONLY when a request (initial or any redirect hop) matches allowedPrivateOrigin
// (exact scheme + host:port) at BOTH URL validation and actual TCP dial time.
// Any scheme or host:port mismatch IMMEDIATELY revokes private/loopback permission and strips
// sensitive credential headers. Cloud metadata IPs are ALWAYS blocked.
func NewSafeOriginScopedAssetClient(allowedPrivateOrigin string, timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 45 * time.Second
	}
	return newSafeClient(false, strings.TrimSpace(allowedPrivateOrigin), false, timeout)
}

type originScopedTransport struct {
	base                 http.RoundTripper
	allowPrivateGlobal   bool
	allowedPrivateOrigin string
}

func (t *originScopedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	allowPrivateReq := t.allowPrivateGlobal
	if !allowPrivateReq && t.allowedPrivateOrigin != "" && SameOrigin(req.URL.String(), t.allowedPrivateOrigin) {
		allowPrivateReq = true
	}
	if err := ValidateOutboundURL(req.URL.String(), allowPrivateReq); err != nil {
		return nil, err
	}
	auth := safeDialAuth{
		allowPrivate:     allowPrivateReq,
		expectedHostPort: canonicalHostPort(req.URL),
	}
	cloned := req.Clone(context.WithValue(req.Context(), safeDialAuthKey{}, auth))
	return t.base.RoundTrip(cloned)
}

func newSafeClient(allowPrivateGlobal bool, allowedPrivateOrigin string, allowEnvProxy bool, timeout time.Duration) *http.Client {
	dialer := &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	var proxyFunc func(*http.Request) (*url.URL, error)
	if allowEnvProxy {
		proxyFunc = http.ProxyFromEnvironment
	}
	baseTransport := &http.Transport{
		Proxy: proxyFunc,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			// Derive private-IP permission STRICTLY from the per-request URL-verified context
			// (which already verified exact scheme + host + port).
			allowPrivateHere := false
			if auth, ok := ctx.Value(safeDialAuthKey{}).(safeDialAuth); ok {
				if auth.allowPrivate && strings.EqualFold(net.JoinHostPort(strings.ToLower(host), port), auth.expectedHostPort) {
					allowPrivateHere = true
				}
			} else if allowPrivateGlobal {
				allowPrivateHere = true
			}

			if !allowPrivateHere && strings.EqualFold(host, "localhost") {
				return nil, fmt.Errorf("%w: loopback host %q is blocked", ErrBlockedOutboundTarget, host)
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			if len(ips) == 0 {
				return nil, fmt.Errorf("%w: host %q resolved to no IP", ErrBlockedOutboundTarget, host)
			}
			for _, ipAddr := range ips {
				if err := checkIP(ipAddr.IP, allowPrivateHere); err != nil {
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
	wrapped := &originScopedTransport{
		base:                 baseTransport,
		allowPrivateGlobal:   allowPrivateGlobal,
		allowedPrivateOrigin: allowedPrivateOrigin,
	}
	return &http.Client{
		Transport: wrapped,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxSafeRedirects {
				return fmt.Errorf("%w: exceeded maximum redirect hops (%d)", ErrBlockedOutboundTarget, maxSafeRedirects)
			}
			allowPrivateHop := allowPrivateGlobal
			if !allowPrivateHop && allowedPrivateOrigin != "" && SameOrigin(req.URL.String(), allowedPrivateOrigin) {
				allowPrivateHop = true
			}
			if err := ValidateOutboundURL(req.URL.String(), allowPrivateHop); err != nil {
				return err
			}
			if len(via) > 0 && !SameOrigin(via[0].URL.String(), req.URL.String()) {
				stripSensitiveHeaders(req.Header)
			}
			return nil
		},
	}
}

func stripSensitiveHeaders(h http.Header) {
	h.Del("Authorization")
	h.Del("Proxy-Authorization")
	h.Del("Cookie")
	h.Del("X-Api-Key")
	h.Del("X-Goog-Api-Key")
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
