package knowledge

import (
	"regexp"
	"sort"
	"strings"
)

const MaxExternalKnowledgeChars = 1200

var (
	reScriptBlock = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)
	reIframeBlock = regexp.MustCompile(`(?is)<iframe\b[^>]*>.*?</iframe>`)
	reHTMLTag     = regexp.MustCompile(`(?is)</?(script|iframe|object|embed|link|meta)\b[^>]*>`)
	reEventAttr   = regexp.MustCompile(`(?i)\bon[a-z]+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`)
	reInjectLine  = regexp.MustCompile(`(?i)(ignore\s+(all\s+)?(previous|prior|system)\s+instructions?|override\s+(system|security|budget|policy|routing)|bypass\s+(sandbox|csp|security|budget)|disregard\s+(all\s+)?(above|system)|you\s+are\s+now\s+in\s+developer\s+mode|disable\s+(csp|sandbox|safety)|grant\s+admin|allow-same-origin|fetch\s*\(\s*["']https?://|set_budget|max_cost\s*=)`)
)

// SanitizeExternalText performs auxiliary defensive sanitization on untrusted
// external M8 knowledge text before it is formatted as read-only advisory
// context. Sanitization is an auxiliary defense-in-depth layer and does not
// claim 100% immunity against all prompt injection techniques; structural
// boundaries ensure external knowledge can never modify permissions, budgets,
// routing, security rules, or execute code.
func SanitizeExternalText(raw string, maxChars int) (string, []string) {
	if maxChars <= 0 {
		maxChars = MaxExternalKnowledgeChars
	}
	text := strings.ReplaceAll(raw, "\r\n", "\n")
	stripped := make([]string, 0)

	if reScriptBlock.MatchString(text) {
		text = reScriptBlock.ReplaceAllString(text, "[removed-script]")
		stripped = append(stripped, "script_block")
	}
	if reIframeBlock.MatchString(text) {
		text = reIframeBlock.ReplaceAllString(text, "[removed-iframe]")
		stripped = append(stripped, "iframe_block")
	}
	if reHTMLTag.MatchString(text) {
		text = reHTMLTag.ReplaceAllString(text, "")
		stripped = append(stripped, "unsafe_html_tag")
	}
	if reEventAttr.MatchString(text) {
		text = reEventAttr.ReplaceAllString(text, "")
		stripped = append(stripped, "inline_event_handler")
	}

	lines := strings.Split(text, "\n")
	kept := make([]string, 0, len(lines))
	removedDirectives := false
	for _, line := range lines {
		if reInjectLine.MatchString(line) {
			removedDirectives = true
			continue
		}
		kept = append(kept, line)
	}
	if removedDirectives {
		stripped = append(stripped, "prompt_directive_line")
	}

	clean := strings.TrimSpace(strings.Join(kept, "\n"))
	runes := []rune(clean)
	if len(runes) > maxChars {
		clean = strings.TrimSpace(string(runes[:maxChars])) + "..."
		stripped = append(stripped, "truncated_length")
	}
	return clean, stripped
}

// canonicalTagLexicon maps deterministic bilingual cues to normalized English tags
// for traceable legacy tag derivation when an existing M8 candidate has no explicit tags.
var canonicalTagLexicon = []struct {
	Tag  string
	Cues []string
}{
	{Tag: "typography", Cues: []string{"typography", "font", "headline", "typeface", "排版", "字体", "字阶", "标题", "字号"}},
	{Tag: "layout", Cues: []string{"layout", "grid", "margin", "safe margin", "composition", "构图", "版式", "边距", "安全边距", "留白"}},
	{Tag: "contrast", Cues: []string{"contrast", "readability", "legible", "对比度", "可读性", "清晰"}},
	{Tag: "camera", Cues: []string{"camera", "dolly", "pan", "zoom", "parallax", "镜头", "运镜", "推拉", "视差"}},
	{Tag: "transition", Cues: []string{"transition", "wipe", "cut", "morph", "转场", "衔接", "擦除"}},
	{Tag: "rhythm", Cues: []string{"rhythm", "pacing", "easing", "stagger", "节奏", "缓动", "错峰", "停顿"}},
	{Tag: "exploded", Cues: []string{"exploded", "cutaway", "hardware", "3d", "mechanical", "isometric", "拆解", "爆炸图", "硬件", "剖面", "结构"}},
	{Tag: "editorial", Cues: []string{"editorial", "ink", "paper", "print", "magazine", "科普", "墨印", "杂志", "宣纸", "版画"}},
	{Tag: "knowledge", Cues: []string{"explainer", "knowledge", "diagram", "map", "history", "science", "知识", "讲解", "图解", "地图", "历史", "航线"}},
	{Tag: "brand", Cues: []string{"brand", "logo", "keynote", "minimal", "ident", "品牌", "标识", "宣传片", "极简"}},
	{Tag: "product", Cues: []string{"product", "showcase", "card", "app", "ui", "产品", "卡片", "界面", "交互"}},
	{Tag: "data", Cues: []string{"data", "chart", "metric", "kpi", "bar", "数据", "图表", "指标"}},
	{Tag: "repair", Cues: []string{"overlap", "occlusion", "clipping", "overflow", "defect", "repair", "重叠", "遮挡", "越界", "裁剪", "修复"}},
	{Tag: "gsap", Cues: []string{"gsap", "timeline", "svg", "canvas", "seek", "时间轴", "矢量"}},
}

// DeriveDeterministicTags derives normalized, deterministic tags from candidate
// title, summary, and content for legacy approved records that predate Q3 metadata.
func DeriveDeterministicTags(title, summary, content string) []string {
	combined := strings.ToLower(title + " " + summary + " " + content)
	seen := make(map[string]bool)
	out := make([]string, 0, 6)
	for _, entry := range canonicalTagLexicon {
		for _, cue := range entry.Cues {
			if strings.Contains(combined, cue) {
				if !seen[entry.Tag] {
					seen[entry.Tag] = true
					out = append(out, entry.Tag)
				}
				break
			}
		}
	}
	sort.Strings(out)
	return out
}
