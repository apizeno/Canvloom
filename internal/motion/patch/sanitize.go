package patch

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var (
	disallowedSubtreeTags = map[string]bool{
		"script": true, "style": true, "iframe": true, "frame": true,
		"frameset": true, "object": true, "embed": true, "applet": true,
		"meta": true, "link": true, "base": true, "form": true,
		"input": true, "textarea": true, "select": true, "button": true,
		"foreignobject": true, "audio": true, "video": true, "source": true,
		"animate": true, "animatetransform": true, "set": true, "mpath": true,
	}

	reDangerousURI = regexp.MustCompile(`(?i)^\s*(javascript:|vbscript:|data\s*:\s*text/html|https?:|//)`)
	reDangerousCSS = regexp.MustCompile(`(?i)(url\s*\(|expression\s*\(|@import|-moz-binding|behavior\s*:)`)
	reScriptIDRef  = regexp.MustCompile(`#([a-zA-Z][a-zA-Z0-9_-]{1,63})\b|getElementById\s*\(\s*['"]([a-zA-Z][a-zA-Z0-9_-]{1,63})['"]\s*\)`)
)

// SanitizeObjectSubtree strictly validates and sanitizes a replacement HTML/SVG subtree
// for replace_object_subtree:
//   - Rejects <script>, <style>, <iframe>, <object>, <embed>, <foreignObject>, forms, etc.
//   - Rejects all on* event attributes, dangerous URIs, external SVG <use> refs, and CSS url()/expression().
//   - Enforces single root element carrying data-cv-obj="<targetObjectID>".
//   - Rejects nested data-cv-obj belonging to other objects and ID conflicts with non-target DOM elements.
//   - Rejects replacements that drop element IDs actively referenced by the document's <script>.
func SanitizeObjectSubtree(
	replacementHTML string,
	targetObjectID string,
	nonTargetIDs map[string]bool,
	requiredScriptIDs map[string]bool,
) (*html.Node, error) {
	raw := strings.TrimSpace(replacementHTML)
	if raw == "" {
		return nil, fmt.Errorf("replacement subtree is empty")
	}
	if len(raw) > 32768 {
		return nil, fmt.Errorf("replacement subtree exceeds 32KB safety limit")
	}

	// Parse inside a neutral wrapper div to preserve both HTML and SVG elements cleanly.
	doc, err := html.Parse(strings.NewReader("<!doctype html><html><body><div id=\"__cv_wrap__\">" + raw + "</div></body></html>"))
	if err != nil {
		return nil, fmt.Errorf("parse replacement subtree: %w", err)
	}
	wrap := findElementByID(doc, "__cv_wrap__")
	if wrap == nil {
		return nil, fmt.Errorf("failed to locate replacement wrapper")
	}

	var roots []*html.Node
	for c := wrap.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			roots = append(roots, c)
		}
	}
	if len(roots) != 1 {
		return nil, fmt.Errorf("replacement subtree must contain exactly 1 root element (found %d)", len(roots))
	}
	root := roots[0]

	if strings.TrimSpace(getAttr(root, "data-cv-obj")) != targetObjectID {
		return nil, fmt.Errorf("replacement root element must preserve data-cv-obj=%q", targetObjectID)
	}

	seenIDs := make(map[string]bool)
	var validateNode func(n *html.Node, isRoot bool) error
	validateNode = func(n *html.Node, isRoot bool) error {
		if n.Type == html.ElementNode {
			tag := strings.ToLower(strings.TrimSpace(n.Data))
			if disallowedSubtreeTags[tag] {
				return fmt.Errorf("disallowed tag <%s> in replacement subtree", tag)
			}
			for _, attr := range n.Attr {
				k := strings.ToLower(strings.TrimSpace(attr.Key))
				v := strings.TrimSpace(attr.Val)
				if strings.HasPrefix(k, "on") {
					return fmt.Errorf("disallowed event handler attribute %q in replacement subtree", attr.Key)
				}
				if k == "src" || k == "href" || k == "xlink:href" || k == "action" || k == "formaction" || k == "poster" {
					if reDangerousURI.MatchString(v) {
						return fmt.Errorf("disallowed external or executable URI in %q", attr.Key)
					}
					if tag == "use" && !strings.HasPrefix(v, "#") {
						return fmt.Errorf("disallowed external SVG <use> reference %q", v)
					}
				}
				if k == "style" && reDangerousCSS.MatchString(v) {
					return fmt.Errorf("disallowed CSS expression or url() in style attribute")
				}
				if !isRoot && k == "data-cv-obj" && v != "" && v != targetObjectID {
					return fmt.Errorf("replacement subtree cannot declare nested non-target object %q", v)
				}
				if k == "id" && v != "" {
					if nonTargetIDs[v] {
						return fmt.Errorf("replacement subtree introduces conflicting id=%q already used by non-target element", v)
					}
					seenIDs[v] = true
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if err := validateNode(c, false); err != nil {
				return err
			}
		}
		return nil
	}
	if err := validateNode(root, true); err != nil {
		return nil, err
	}

	for reqID := range requiredScriptIDs {
		if !seenIDs[reqID] {
			return nil, fmt.Errorf("broken_animation_selector_dependency: replacement dropped id=%q referenced by timeline script", reqID)
		}
	}

	// Detach root from wrapper so it can be spliced cleanly into the target document.
	wrap.RemoveChild(root)
	return root, nil
}

// ExtractScriptReferencedIDs returns all #id or getElementById("id") references in <script> blocks
// that intersect with IDs currently present inside the target object's subtree.
func ExtractScriptReferencedIDs(htmlSrc string, targetSubtree *html.Node) map[string]bool {
	subtreeIDs := collectElementIDs(targetSubtree)
	if len(subtreeIDs) == 0 {
		return nil
	}
	scriptText := extractAllScriptText(htmlSrc)
	if scriptText == "" {
		return nil
	}
	required := make(map[string]bool)
	for _, m := range reScriptIDRef.FindAllStringSubmatch(scriptText, -1) {
		id := m[1]
		if id == "" {
			id = m[2]
		}
		if id != "" && subtreeIDs[id] {
			required[id] = true
		}
	}
	return required
}

func collectElementIDs(root *html.Node) map[string]bool {
	ids := make(map[string]bool)
	if root == nil {
		return ids
	}
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if id := strings.TrimSpace(getAttr(n, "id")); id != "" {
				ids[id] = true
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	return ids
}

func extractAllScriptText(htmlSrc string) string {
	doc, err := html.Parse(strings.NewReader(htmlSrc))
	if err != nil {
		return ""
	}
	var buf bytes.Buffer
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && strings.EqualFold(n.Data, "script") {
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.TextNode {
					buf.WriteString(c.Data)
					buf.WriteByte('\n')
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return buf.String()
}

func findElementByID(root *html.Node, id string) *html.Node {
	if root == nil {
		return nil
	}
	var found *html.Node
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if found != nil {
			return
		}
		if n.Type == html.ElementNode && getAttr(n, "id") == id {
			found = n
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	return found
}

func getAttr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val
		}
	}
	return ""
}
