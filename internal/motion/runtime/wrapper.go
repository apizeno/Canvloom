package runtime

import (
	"regexp"
	"strings"
)

// StrictCSP blocks arbitrary outbound network requests, external scripts, and object/frame embeds
// inside sandboxed AI-generated motion HTML documents.
const StrictCSP = "default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; media-src 'self' data: blob:; connect-src 'none'; frame-src 'none'; object-src 'none'; base-uri 'none'"

const (
	LocalGSAPPath       = "/motion/gsap.min.js"
	LocalRuntimePath    = "/motion/canvloom-runtime.js"
	LocalPrimitivesPath = "/motion/canvloom-primitives.js"
)

var (
	fenceRe            = regexp.MustCompile("(?s)```(?:html)?\\s*(.*?)\\s*```")
	gsapCDNRe          = regexp.MustCompile(`https?://[^"'\s>]+gsap(?:\.min)?\.js`)
	externalScriptRe   = regexp.MustCompile(`(?is)<script\b[^>]*\bsrc\s*=\s*["']https?://[^"']+["'][^>]*>\s*</script>`)
	existingCSPRe      = regexp.MustCompile(`(?is)<meta\b[^>]*http-equiv\s*=\s*["']content-security-policy["'][^>]*>`)
	headOpenRe         = regexp.MustCompile(`(?i)<head\b[^>]*>`)
	localThreeScriptRe = regexp.MustCompile(`(?is)<script\b[^>]*\bsrc\s*=\s*["'](?:/motion/vendor/three/[^"']+|/motion/canvloom-three-bridge\.js)["'][^>]*>\s*</script>`)
)

// StripUnauthorizedThreeScripts removes local Three.js vendor and bridge <script> tags when
// enableThreeHybrid is NOT authorized for the run, preventing models from bypassing the 3D gate (P0-23).
func StripUnauthorizedThreeScripts(html string) (string, bool) {
	if !localThreeScriptRe.MatchString(html) {
		return html, false
	}
	return localThreeScriptRe.ReplaceAllString(html, ""), true
}

// SanitizeAndWrapHTML extracts HTML from LLM output, rewrites external GSAP CDN scripts to
// the local runtime, strips untrusted remote script tags, and injects a strict CSP meta tag
// plus the trusted Canvloom Motion runtime bridge.
func SanitizeAndWrapHTML(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if m := fenceRe.FindStringSubmatch(s); len(m) > 1 {
		s = strings.TrimSpace(m[1])
	}

	lower := strings.ToLower(s)
	if idx := strings.Index(lower, "<!doctype html"); idx >= 0 {
		s = s[idx:]
	} else if idx := strings.Index(lower, "<html"); idx >= 0 {
		s = s[idx:]
	}

	// 1. Rewrite any external GSAP CDN URLs to our locally bundled copy.
	s = gsapCDNRe.ReplaceAllString(s, LocalGSAPPath)

	// 2. Strip any remaining remote <script src="http(s)://..."> tags.
	s = externalScriptRe.ReplaceAllString(s, "")

	// 3. Remove any model-supplied CSP meta tag so our strict policy is authoritative.
	s = existingCSPRe.ReplaceAllString(s, "")

	// 4. Inject strict CSP + trusted runtime & primitives bridge right after <head>.
	inject := "\n<meta http-equiv=\"Content-Security-Policy\" content=\"" + StrictCSP + "\" />"
	if !strings.Contains(s, LocalGSAPPath) {
		inject += "\n<script src=\"" + LocalGSAPPath + "\"></script>"
	}
	if !strings.Contains(s, LocalRuntimePath) {
		inject += "\n<script src=\"" + LocalRuntimePath + "\"></script>"
	}
	if !strings.Contains(s, LocalPrimitivesPath) {
		inject += "\n<script src=\"" + LocalPrimitivesPath + "\"></script>"
	}

	if loc := headOpenRe.FindStringIndex(s); loc != nil {
		s = s[:loc[1]] + inject + s[loc[1]:]
	} else {
		s = "<!doctype html>\n<html><head><meta charset=\"utf-8\" />" + inject + "</head><body>" + s + "</body></html>"
	}

	return strings.TrimSpace(s)
}
