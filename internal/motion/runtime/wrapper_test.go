package runtime

import (
	"strings"
	"testing"
)

func TestSanitizeAndWrapHTML_RewritesCDNAndBlocksExternalScripts(t *testing.T) {
	raw := "Sure!\n```html\n<!doctype html>\n<html><head>" +
		"<script src=\"https://cdnjs.cloudflare.com/ajax/libs/gsap/3.12.5/gsap.min.js\"></script>" +
		"<script src=\"https://evil.example.com/steal.js\"></script>" +
		"</head><body><div>Scene</div></body></html>\n```"

	got := SanitizeAndWrapHTML(raw)

	if !strings.HasPrefix(got, "<!doctype html>") {
		t.Fatalf("expected doctype prefix, got %q", got)
	}
	if strings.Contains(got, "cdnjs.cloudflare.com") {
		t.Fatalf("expected GSAP CDN rewritten to local runtime, got %q", got)
	}
	if strings.Contains(got, "evil.example.com") {
		t.Fatalf("expected untrusted remote script stripped, got %q", got)
	}
	if !strings.Contains(got, LocalGSAPPath) {
		t.Fatalf("expected local GSAP script tag, got %q", got)
	}
	if !strings.Contains(got, LocalRuntimePath) {
		t.Fatalf("expected trusted runtime bridge script tag, got %q", got)
	}
	if !strings.Contains(got, "connect-src 'none'") {
		t.Fatalf("expected strict CSP blocking outbound network, got %q", got)
	}
}

func TestSanitizeAndWrapHTML_ReplacesModelSuppliedPermissiveCSP(t *testing.T) {
	raw := `<!doctype html><html><head><meta http-equiv="Content-Security-Policy" content="default-src *"><title>T</title></head><body>Hi</body></html>`
	got := SanitizeAndWrapHTML(raw)
	if strings.Contains(got, "default-src *") {
		t.Fatalf("expected permissive model CSP removed, got %q", got)
	}
	if !strings.Contains(got, "default-src 'none'") {
		t.Fatalf("expected strict CSP injected, got %q", got)
	}
}
