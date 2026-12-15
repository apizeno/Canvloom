package resources

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// QueryProfile holds normalized bilingual concepts, raw tokens, and explicitly
// negated concepts extracted deterministically from a user prompt (zero LLM calls).
type QueryProfile struct {
	RawLower        string
	Concepts        map[string]float64 // canonical concept -> weight
	Tokens          map[string]bool    // normalized ASCII words & CJK cues
	NegatedConcepts map[string]bool    // explicitly negated concepts ("不要卡片", "no neon")
}

type synonymGroup struct {
	Concept string
	Cues    []string
}

// bilingualSynonyms maps Chinese and English domain vocabulary to canonical
// retrieval concepts without requiring embeddings or external APIs.
var bilingualSynonyms = []synonymGroup{
	{Concept: "exploded", Cues: []string{"exploded", "cutaway", "teardown", "disassembly", "disassemble", "拆解", "爆炸", "爆炸图", "剖面", "分层", "解剖"}},
	{Concept: "hardware", Cues: []string{"hardware", "mechanical", "lens", "optics", "optical", "chip", "processor", "silicon", "battery", "engine", "device", "motor", "gear", "硬件", "机械", "镜头", "光学", "芯片", "处理器", "电池", "架构", "马达", "零件", "结构"}},
	{Concept: "3d", Cues: []string{"3d", "isometric", "spatial", "depth", "三维", "立体", "等距", "空间", "透视"}},
	{Concept: "diorama", Cues: []string{"diorama", "miniature", "papercraft", "paper-craft", "origami", "微缩", "纸艺", "立体纸艺", "微景", "沙盘"}},
	{Concept: "editorial", Cues: []string{"editorial", "ink", "paper", "print", "magazine", "journal", "book", "newspaper", "墨印", "纸墨", "宣纸", "杂志", "画报", "版画", "刊物", "书页"}},
	{Concept: "knowledge", Cues: []string{"knowledge", "explainer", "explain", "science", "education", "tutorial", "principle", "科普", "知识", "讲解", "原理", "教学", "百科", "图解"}},
	{Concept: "history", Cues: []string{"history", "historical", "dynasty", "ancient", "silk road", "voyage", "era", "chronicle", "历史", "古代", "丝绸之路", "航海", "朝代", "编年", "演变"}},
	{Concept: "map", Cues: []string{"map", "route", "geography", "atlas", "trajectory", "corridor", "地图", "航线", "路线", "地理", "疆域", "迁徙", "轨迹"}},
	{Concept: "diagram", Cues: []string{"diagram", "schematic", "flowchart", "pipeline", "process", "anatomy", "callout", "leader", "示意图", "流程图", "图解", "标注", "引线", "链路"}},
	{Concept: "data", Cues: []string{"data", "chart", "bar", "graph", "metric", "kpi", "analytics", "statistics", "growth", "revenue", "数据", "图表", "柱状图", "指标", "增长", "统计", "财报"}},
	{Concept: "brand", Cues: []string{"brand", "branding", "corporate", "keynote", "campaign", "manifesto", "luxury", "obsidian", "gold", "品牌", "企业", "宣传片", "发布会", "黑金", "形象片"}},
	{Concept: "minimal", Cues: []string{"minimal", "minimalist", "swiss", "modernist", "bauhaus", "clean", "geometric", "color-block", "极简", "简约", "瑞士", "色块", "几何", "现代主义"}},
	{Concept: "logo", Cues: []string{"logo", "ident", "emblem", "mark", "monogram", "opener", "intro", "sweep", "标志", "徽标", "片头", "扫光", "定版"}},
	{Concept: "typography", Cues: []string{"typography", "typeface", "font", "headline", "kinetic", "lettering", "title", "subtitle", "排版", "字体", "字阶", "标题", "动态文字", "文案"}},
	{Concept: "layout", Cues: []string{"layout", "composition", "margin", "safe-margin", "grid", "whitespace", "negative space", "hierarchy", "构图", "版式", "边距", "安全边距", "留白", "层级"}},
	{Concept: "contrast", Cues: []string{"contrast", "readability", "legible", "legibility", "scrim", "对比度", "可读性", "清晰度", "辨识度"}},
	{Concept: "camera", Cues: []string{"camera", "dolly", "pan", "zoom", "parallax", "framing", "orbit", "cinematic", "镜头", "运镜", "推拉", "平移", "视差", "景深", "电影感"}},
	{Concept: "transition", Cues: []string{"transition", "wipe", "morph", "bridge", "cut", "continuity", "转场", "擦除", "变形", "衔接", "过渡", "连贯"}},
	{Concept: "rhythm", Cues: []string{"rhythm", "pacing", "easing", "stagger", "tempo", "beat", "cadence", "节奏", "韵律", "缓动", "错峰", "律动", "卡点"}},
	{Concept: "card", Cues: []string{"card", "cards", "dashboard", "widget", "saas", "tile", "badge", "卡片", "仪表盘", "组件卡", "悬浮卡"}},
	{Concept: "product", Cues: []string{"product", "showcase", "launch", "feature", "highlight", "产品", "产品秀", "展示", "卖点", "发布"}},
	{Concept: "app", Cues: []string{"app", "mobile", "interface", "ui", "ux", "interaction", "interactive", "click", "cursor", "workflow", "walkthrough", "demo", "应用", "界面", "交互", "点击", "演示", "工作流", "操作"}},
	{Concept: "pixel", Cues: []string{"pixel", "8-bit", "16-bit", "retro", "arcade", "rpg", "sprite", "像素", "复古", "游戏", "像素风"}},
	{Concept: "festive", Cues: []string{"festive", "festival", "greeting", "holiday", "new year", "spring festival", "christmas", "invitation", "celebration", "blessing", "节日", "节庆", "贺卡", "新春", "春节", "新年", "祝福", "邀请函", "庆典"}},
	{Concept: "recap", Cues: []string{"recap", "portfolio", "year in review", "annual", "summary", "retrospective", "showcase site", "作品回顾", "作品集", "年度回顾", "网页式", "年终总结", "盘点"}},
	{Concept: "music", Cues: []string{"music", "audio", "sound", "spectrum", "waveform", "equalizer", "visualizer", "voiceover", "melody", "音乐", "音频", "声波", "频谱", "波形", "可视化", "配音", "旋律"}},
	{Concept: "abstract", Cues: []string{"abstract", "procedural", "generative", "particle", "fluid", "orbital", "抽象", "程序化", "粒子", "流体", "艺术视觉"}},
	{Concept: "dark-neon", Cues: []string{"neon", "cyberpunk", "dark-neon", "glowing purple", "霓虹", "赛博朋克", "暗黑霓虹", "荧光"}},
	{Concept: "vertical", Cues: []string{"vertical", "9:16", "portrait", "reel", "shorts", "tiktok", "竖屏", "手机竖版", "短视频"}},
	{Concept: "repair", Cues: []string{"repair", "fix", "defect", "overlap", "text_overlap", "clipping", "overflow", "occlusion", "misalignment", "blank_frame", "transition_glitch", "seek_drift", "修复", "重叠", "遮挡", "越界", "裁剪", "黑屏", "闪烁", "错位"}},
	{Concept: "gsap", Cues: []string{"gsap", "svg", "canvas", "timeline", "runtime", "primitives", "seek", "export", "时间轴", "矢量", "导出"}},
}

var (
	reASCIIWord   = regexp.MustCompile(`[a-z0-9][a-z0-9\-_:]*`)
	reZHNegClause = regexp.MustCompile(`(?:不要用|不需要|不要|不用|别用|禁止|避免|不要出现|勿用|非)([^，。；！？,\.;!\n]{1,14})`)
	reENNegClause = regexp.MustCompile(`(?i)\b(?:no|without|avoid|don't|do not|never|not)\s+([a-z0-9\- ]{2,24})`)
)

// AnalyzeQuery builds a deterministic bilingual QueryProfile from user text and
// optional explicit tags/hints, separating positive concepts from negated ones.
func AnalyzeQuery(text string) QueryProfile {
	lower := strings.ToLower(strings.TrimSpace(text))
	qp := QueryProfile{
		RawLower:        lower,
		Concepts:        make(map[string]float64),
		Tokens:          make(map[string]bool),
		NegatedConcepts: make(map[string]bool),
	}
	if lower == "" {
		return qp
	}

	// 1. Extract negated clauses first (Chinese + English)
	negSegments := make([]string, 0, 4)
	for _, m := range reZHNegClause.FindAllStringSubmatch(lower, -1) {
		if len(m) > 1 {
			negSegments = append(negSegments, m[1])
		}
	}
	for _, m := range reENNegClause.FindAllStringSubmatch(lower, -1) {
		if len(m) > 1 {
			negSegments = append(negSegments, m[1])
		}
	}
	negJoined := strings.Join(negSegments, " ")

	for _, grp := range bilingualSynonyms {
		if negJoined != "" && matchesAnyCue(negJoined, grp.Cues) {
			qp.NegatedConcepts[grp.Concept] = true
		}
	}

	// Remove negated segments from positive matching text so "不要卡片" doesn't boost "card"
	positiveText := lower
	positiveText = reZHNegClause.ReplaceAllString(positiveText, " ")
	positiveText = reENNegClause.ReplaceAllString(positiveText, " ")

	// 2. Positive ASCII tokens
	for _, w := range reASCIIWord.FindAllString(positiveText, -1) {
		if len(w) >= 2 {
			qp.Tokens[w] = true
		}
	}

	// 3. Positive bilingual concept expansion
	for _, grp := range bilingualSynonyms {
		if qp.NegatedConcepts[grp.Concept] {
			continue
		}
		hits := countCueHits(positiveText, grp.Cues)
		if hits > 0 {
			// Diminishing returns for repeated mentions of the same concept
			qp.Concepts[grp.Concept] = 1.0 + 0.35*float64(hits-1)
		}
	}
	return qp
}

// NegatedList returns sorted negated concepts for deterministic tracing.
func (qp QueryProfile) NegatedList() []string {
	if len(qp.NegatedConcepts) == 0 {
		return nil
	}
	out := make([]string, 0, len(qp.NegatedConcepts))
	for k := range qp.NegatedConcepts {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ScoreDocumentFields scores a resource document's title, tags, summary, and body
// against a QueryProfile using deterministic bilingual lexical matching.
func ScoreDocumentFields(qp QueryProfile, title string, tags []string, summary string, bodyLines []string) (float64, []string) {
	if len(qp.Concepts) == 0 && len(qp.Tokens) == 0 {
		return 0, nil
	}
	titleLower := strings.ToLower(title)
	summaryLower := strings.ToLower(summary)
	bodyLower := strings.ToLower(strings.Join(bodyLines, " "))
	tagSet := make(map[string]bool, len(tags))
	for _, t := range tags {
		tl := strings.ToLower(strings.TrimSpace(t))
		if tl != "" {
			tagSet[tl] = true
		}
	}

	score := 0.0
	reasons := make([]string, 0, 4)

	// Concept-level bilingual matching across tags, title, summary, body
	concepts := make([]string, 0, len(qp.Concepts))
	for c := range qp.Concepts {
		concepts = append(concepts, c)
	}
	sort.Strings(concepts)

	for _, concept := range concepts {
		w := qp.Concepts[concept]
		cues := cuesForConcept(concept)
		matched := false
		if tagSet[concept] || matchesTagSet(tagSet, cues) {
			score += 3.2 * w
			matched = true
		}
		if matchesAnyCue(titleLower, cues) {
			score += 2.2 * w
			matched = true
		}
		if matchesAnyCue(summaryLower, cues) {
			score += 1.4 * w
			matched = true
		}
		if matchesAnyCue(bodyLower, cues) {
			score += 0.9 * w
			matched = true
		}
		if matched {
			reasons = append(reasons, "concept:"+concept)
		}
	}

	// Direct ASCII token matches in tags or title (helps novel/unseen English terms & M8 custom terms)
	directHits := 0
	for tok := range qp.Tokens {
		if len(tok) < 3 {
			continue
		}
		if tagSet[tok] {
			score += 2.6
			directHits++
		} else if containsWholeToken(titleLower, tok) {
			score += 1.8
			directHits++
		} else if containsWholeToken(summaryLower, tok) {
			score += 1.0
			directHits++
		}
	}
	if directHits > 0 && len(reasons) < 4 {
		reasons = append(reasons, "lexical-token-match")
	}

	// Direct Chinese substring overlap for unseen/custom Chinese terms in M8 external titles/summaries
	if zhOverlap := countSharedCjkBigrams(qp.RawLower, titleLower+" "+summaryLower); zhOverlap >= 2 {
		bonus := math.Min(4.5, float64(zhOverlap)*0.75)
		score += bonus
		reasons = append(reasons, "cjk-lexical-match")
	}

	// Apply negation penalty if the document's primary tags match an explicitly negated concept
	for neg := range qp.NegatedConcepts {
		cues := cuesForConcept(neg)
		if tagSet[neg] || matchesTagSet(tagSet, cues) || matchesAnyCue(titleLower, cues) {
			score -= 6.0
			reasons = append(reasons, "negated-penalty:"+neg)
		}
	}

	return math.Round(score*100) / 100, reasons
}

// EstimateTokens provides a deterministic, CJK-aware token estimate for budget
// accounting. Explicitly an estimate, separate from actual provider token usage.
func EstimateTokens(text string) int {
	if strings.TrimSpace(text) == "" {
		return 0
	}
	cjk := 0
	other := 0
	for _, r := range text {
		if unicode.Is(unicode.Han, r) || (r >= 0x3000 && r <= 0x303F) || (r >= 0xFF00 && r <= 0xFFEF) {
			cjk++
		} else {
			other++
		}
	}
	est := int(math.Ceil(float64(cjk)*1.5 + float64(other)/3.8))
	if est < 1 {
		est = 1
	}
	return est
}

// ContentFingerprint computes a normalized short SHA-256 fingerprint for deduplication.
func ContentFingerprint(text string) string {
	norm := strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(text)), " "))
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:8])
}

func cuesForConcept(concept string) []string {
	for _, grp := range bilingualSynonyms {
		if grp.Concept == concept {
			return grp.Cues
		}
	}
	return []string{concept}
}

func matchesTagSet(tagSet map[string]bool, cues []string) bool {
	for _, cue := range cues {
		if tagSet[cue] {
			return true
		}
	}
	return false
}

func matchesAnyCue(text string, cues []string) bool {
	for _, cue := range cues {
		if isASCII(cue) {
			if containsWholeToken(text, cue) {
				return true
			}
		} else if strings.Contains(text, cue) {
			return true
		}
	}
	return false
}

func countCueHits(text string, cues []string) int {
	hits := 0
	for _, cue := range cues {
		if isASCII(cue) {
			if containsWholeToken(text, cue) {
				hits++
			}
		} else if strings.Contains(text, cue) {
			hits++
		}
	}
	return hits
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 128 {
			return false
		}
	}
	return true
}

func containsWholeToken(text, tok string) bool {
	if tok == "" || text == "" {
		return false
	}
	start := 0
	for {
		idx := strings.Index(text[start:], tok)
		if idx < 0 {
			return false
		}
		abs := start + idx
		leftOK := abs == 0 || !isWordByte(text[abs-1])
		rightPos := abs + len(tok)
		rightOK := rightPos >= len(text) || !isWordByte(text[rightPos])
		if leftOK && rightOK {
			return true
		}
		start = abs + 1
	}
}

func isWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_'
}

func countSharedCjkBigrams(a, b string) int {
	aBigrams := extractCjkBigrams(a)
	if len(aBigrams) == 0 {
		return 0
	}
	bBigrams := extractCjkBigrams(b)
	if len(bBigrams) == 0 {
		return 0
	}
	shared := 0
	for bg := range aBigrams {
		if bBigrams[bg] {
			shared++
		}
	}
	return shared
}

func extractCjkBigrams(s string) map[string]bool {
	runes := make([]rune, 0, len(s))
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			runes = append(runes, r)
		}
	}
	if len(runes) < 2 {
		return nil
	}
	out := make(map[string]bool, len(runes)-1)
	for i := 0; i < len(runes)-1; i++ {
		out[string(runes[i:i+2])] = true
	}
	return out
}
