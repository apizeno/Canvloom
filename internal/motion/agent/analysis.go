package agent

import (
	"math"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/resources"
)

// DefaultAvailableMotionTools reflects the actual trusted local runtime engines
// currently supported by Canvloom without fabricating unimplemented engines.
var DefaultAvailableMotionTools = []string{"gsap-svg", "gsap-html", "gsap-canvas"}

// TaskAnalysis captures lightweight, deterministic complexity, work-type,
// negation, and modality analysis derived from the user brief, style preset,
// duration, and asset inputs without incurring an extra LLM round-trip (Q1-01 / Q3-10).
type TaskAnalysis struct {
	Purpose                 string   `json:"purpose"`
	WorkType                string   `json:"workType"`
	ContentCategory         string   `json:"contentCategory,omitempty"`
	NarrativeMode           string   `json:"narrativeMode,omitempty"`
	AllowMultiTheme         bool     `json:"allowMultiTheme,omitempty"`
	AllowTextless           bool     `json:"allowTextless,omitempty"`
	SecondaryWorkTypes      []string `json:"secondaryWorkTypes,omitempty"`
	NegatedConcepts         []string `json:"negatedConcepts,omitempty"`
	AvailableTools          []string `json:"availableTools,omitempty"`
	CapabilityGaps          []string `json:"capabilityGaps,omitempty"`
	DurationSeconds         int      `json:"durationSeconds"`
	EstimatedScenes         int      `json:"estimatedScenes"`
	Complexity              string   `json:"complexity"` // low | medium | high
	ComplexityScore         int      `json:"complexityScore"`
	ObjectDensity           string   `json:"objectDensity"` // low | medium | high
	MotionType              string   `json:"motionType"`
	VisualDifficulty        string   `json:"visualDifficulty"` // low | medium | high
	NeedsAssets             bool     `json:"needsAssets"`
	RecommendedEngine       string   `json:"recommendedEngine"` // gsap-svg | gsap-html | gsap-canvas | hybrid
	NeedsAudio              bool     `json:"needsAudio"`
	NeedsVideoUnderstanding bool     `json:"needsVideoUnderstanding"`
	Reasons                 []string `json:"reasons"`
}

// AnalyzeTask evaluates the creative brief and parameters deterministically.
func AnalyzeTask(in GenerateInput) TaskAnalysis {
	prompt := strings.TrimSpace(in.Prompt)
	style := strings.TrimSpace(in.StylePreset)
	promptLower := strings.ToLower(prompt)
	lower := strings.ToLower(prompt + " " + style)
	qp := resources.AnalyzeQuery(prompt)
	dur := in.DurationSec
	if dur < 3 {
		dur = 8
	}
	if dur > 360 {
		dur = 360
	}

	score := 25
	reasons := make([]string, 0, 8)
	gaps := make([]string, 0, 2)

	// Score candidate work types from prompt (primary) + style preset (secondary)
	// so work type and visual style stay distinct and mixed types are captured cleanly.
	type wtScore struct {
		workType   string
		motionType string
		engine     string
		scoreBoost int
		reason     string
		weight     float64
	}

	candidates := []wtScore{
		{
			workType: "3d-product-explainer", motionType: "spatial-exploded", engine: "hybrid", scoreBoost: 40,
			reason: "spatial/exploded structural breakdown requires layered geometry and callouts",
			weight: workTypeWeight(qp, promptLower, style, "3d-product-explainer",
				[]string{"exploded", "hardware"}, []string{"3d", "diagram"},
				[]string{"3d", "爆炸", "拆解", "原理", "镜头", "芯片", "电池", "硬件", "架构", "exploded", "cutaway", "hardware", "mechanical", "isometric"}),
		},
		{
			workType: "miniature-diorama", motionType: "layered-diorama", engine: "hybrid", scoreBoost: 30,
			reason: "miniature paper-craft/diorama relies on multi-plane depth and parallax staging",
			weight: workTypeWeight(qp, promptLower, style, "miniature-diorama",
				[]string{"diorama"}, []string{"3d", "camera"},
				[]string{"微缩", "纸艺", "立体纸艺", "沙盘", "diorama", "miniature", "papercraft", "origami"}),
		},
		{
			workType: "festive-card", motionType: "ceremonial-reveal", engine: "gsap-svg", scoreBoost: 15,
			reason: "festive greeting card centers on ornamental framing and ceremonial typography",
			weight: workTypeWeight(qp, promptLower, style, "festive-card",
				[]string{"festive"}, []string{"typography"},
				[]string{"贺卡", "节日", "节庆", "新春", "春节", "新年", "祝福", "邀请函", "festive", "greeting", "holiday", "new year", "invitation"}),
		},
		{
			workType: "web-portfolio-recap", motionType: "editorial-scroll", engine: "hybrid", scoreBoost: 24,
			reason: "portfolio/year-in-review recap pairs chapter transitions with milestone metrics",
			weight: workTypeWeight(qp, promptLower, style, "web-portfolio-recap",
				[]string{"recap"}, []string{"data", "brand"},
				[]string{"作品回顾", "作品集", "年度回顾", "网页式", "年终总结", "portfolio", "year in review", "recap", "retrospective"}),
		},
		{
			workType: "music-visualizer", motionType: "procedural-rhythm", engine: "gsap-canvas", scoreBoost: 24,
			reason: "music/audio visualization requires rhythmic procedural graphics",
			weight: workTypeWeight(qp, promptLower, style, "music-visualizer",
				[]string{"music"}, []string{"abstract", "rhythm"},
				[]string{"音乐视觉", "频谱", "声波", "波形", "音频可视化", "music visualizer", "audio visualizer", "waveform", "spectrum", "equalizer"}),
		},
		{
			workType: "pixel-explainer", motionType: "pixel-sprite", engine: "gsap-canvas", scoreBoost: 25,
			reason: "pixel-art scene requires crisp grid/canvas rendering",
			weight: workTypeWeight(qp, promptLower, style, "pixel-explainer",
				[]string{"pixel"}, []string{"knowledge"},
				[]string{"像素", "pixel", "8-bit", "16-bit", "retro", "游戏面板", "rpg"}),
		},
		{
			workType: "app-feature-demo", motionType: "ui-interaction", engine: "hybrid", scoreBoost: 25,
			reason: "app interaction demo requires legible viewport framing and cursor choreography",
			weight: workTypeWeight(qp, promptLower, style, "app-feature-demo",
				[]string{"app"}, []string{"product"},
				[]string{"app", "界面", "交互", "点击", "工作流", "walkthrough", "demo", "cursor", "应用演示"}),
		},
		{
			workType: "card-product-show", motionType: "tactile-cards", engine: "hybrid", scoreBoost: 22,
			reason: "product card showcase highlights hero frame with staggered feature badges",
			weight: workTypeWeight(qp, promptLower, style, "card-product-show",
				[]string{"card", "product"}, []string{"brand"},
				[]string{"卡片", "产品秀", "card", "product showcase", "卖点展示"}),
		},
		{
			workType: "knowledge-explainer", motionType: "editorial-kinetic", engine: "hybrid", scoreBoost: 22,
			reason: "editorial/knowledge storytelling requires clear typography, diagrams, and pacing",
			weight: workTypeWeight(qp, promptLower, style, "knowledge-explainer",
				[]string{"knowledge", "history", "map", "editorial", "diagram"}, []string{"data"},
				[]string{"地图", "航线", "历史", "数据", "图表", "增长", "科普", "纸墨", "墨印", "map", "chart", "infographic", "knowledge", "explainer", "history", "science"}),
		},
		{
			workType: "logo-intro", motionType: "specular-reveal", engine: "gsap-svg", scoreBoost: -5,
			reason: "focused logo reveal has compact object count",
			weight: workTypeWeight(qp, promptLower, style, "logo-intro",
				[]string{"logo"}, nil,
				[]string{"logo", "片头", "扫光", "标志", "ident", "opener"}),
		},
		{
			workType: "brand-narrative", motionType: "geometric-morph", engine: "hybrid", scoreBoost: 18,
			reason: "brand narrative relies on bold typography and geometric transitions",
			weight: workTypeWeight(qp, promptLower, style, "brand-narrative",
				[]string{"brand", "minimal"}, []string{"typography"},
				[]string{"品牌", "叙事", "几何", "色块", "变形", "黑金", "宣传片", "杂志风", "brand", "minimal", "kinetic", "keynote", "magazine"}),
		},
	}

	// Suppress card-product-show if user explicitly negated cards ("不要卡片" / "no cards")
	if qp.NegatedConcepts["card"] {
		for i := range candidates {
			if candidates[i].workType == "card-product-show" {
				candidates[i].weight = 0
			}
		}
	}

	// Pick highest-weight primary work type and up to 2 secondary work types
	purpose := "general"
	motionType := "editorial-motion"
	engine := "gsap-svg"
	bestIdx := -1
	bestWeight := 0.0
	for i, c := range candidates {
		if c.weight > bestWeight {
			bestWeight = c.weight
			bestIdx = i
		}
	}
	secondary := make([]string, 0, 2)
	if bestIdx >= 0 && bestWeight >= 2.0 {
		best := candidates[bestIdx]
		purpose = best.workType
		motionType = best.motionType
		engine = best.engine
		score += best.scoreBoost
		reasons = append(reasons, best.reason)

		for i, c := range candidates {
			if i == bestIdx || c.weight < 2.2 {
				continue
			}
			// Keep secondary types concise (max 2)
			if len(secondary) < 2 {
				secondary = append(secondary, c.workType)
			}
		}
	}

	// Explicit capability gaps (honest reporting, never fabricating engines)
	if purpose == "music-visualizer" || containsAny(promptLower, "音频分析", "实时频谱", "audio analysis", "fft", "beat detection") {
		gaps = appendUnique(gaps, "real-time-audio-analysis-unavailable")
	}
	if containsAny(promptLower, "webgl", "three.js", "threejs", "gltf", "glb", "真实三维渲染", "raytracing", "blender") {
		gaps = appendUnique(gaps, "webgl-3d-engine-unavailable")
	}

	// Duration contribution
	if dur >= 15 {
		score += 25
		reasons = append(reasons, "extended duration (>=15s) increases scene count and choreography length")
	} else if dur >= 8 {
		score += 10
	} else if dur <= 5 {
		score -= 10
		reasons = append(reasons, "short duration (<=5s) keeps beat count compact")
	}

	// Information / multi-subject density heuristic
	detailHits := countHits(lower, "光学", "镜头", "芯片", "电池", "架构", "原理", "数据", "指标", "标注", "对话", "字幕", "节点", "航线", "层", "光影", "材质", "视角", "转场", "layer", "callout", "metric", "shader", "lighting")
	if detailHits >= 4 {
		score += 18
		reasons = append(reasons, "high subject/detail density detected in prompt")
	} else if detailHits >= 2 {
		score += 8
	}

	if len([]rune(prompt)) >= 60 {
		score += 8
		reasons = append(reasons, "detailed multi-clause creative brief")
	}

	needsAssets := strings.TrimSpace(in.LogoURL) != "" || containsAny(lower, "logo", "上传", "图片", "标志", "photo", "image")
	needsAudio := containsAny(lower, "配音", "音乐", "节奏", "节拍", "audio", "music", "voiceover")
	needsVideo := containsAny(lower, "连续运动", "运镜", "3d", "爆炸", "变形", "流畅")

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	complexity := "medium"
	objectDensity := "medium"
	visualDifficulty := "medium"
	switch {
	case score >= 68:
		complexity = "high"
		objectDensity = "high"
		visualDifficulty = "high"
	case score <= 34:
		complexity = "low"
		objectDensity = "low"
		visualDifficulty = "low"
	}

	estScenes := int(math.Round(float64(dur) / 2.2))
	if estScenes < 2 {
		estScenes = 2
	}
	if complexity == "low" && estScenes > 3 {
		estScenes = 3
	}
	if estScenes > 8 {
		estScenes = 8
	}

	if len(reasons) == 0 {
		reasons = append(reasons, "standard multi-beat motion task")
	}

	availTools := append([]string(nil), DefaultAvailableMotionTools...)
	contentCat, narrativeMode, allowMulti, allowTextless := classifyNarrativeSignals(purpose, promptLower, lower)

	return TaskAnalysis{
		Purpose:                 purpose,
		WorkType:                purpose,
		ContentCategory:         contentCat,
		NarrativeMode:           narrativeMode,
		AllowMultiTheme:         allowMulti,
		AllowTextless:           allowTextless,
		SecondaryWorkTypes:      secondary,
		NegatedConcepts:         qp.NegatedList(),
		AvailableTools:          availTools,
		CapabilityGaps:          gaps,
		DurationSeconds:         dur,
		EstimatedScenes:         estScenes,
		Complexity:              complexity,
		ComplexityScore:         score,
		ObjectDensity:           objectDensity,
		MotionType:              motionType,
		VisualDifficulty:        visualDifficulty,
		NeedsAssets:             needsAssets,
		RecommendedEngine:       engine,
		NeedsAudio:              needsAudio,
		NeedsVideoUnderstanding: needsVideo,
		Reasons:                 reasons,
	}
}

func workTypeWeight(qp resources.QueryProfile, promptLower, stylePreset, wtID string, primaryConcepts, secondaryConcepts, rawCues []string) float64 {
	w := 0.0
	for _, c := range primaryConcepts {
		if v, ok := qp.Concepts[c]; ok {
			w += 2.6 * v
		}
	}
	for _, c := range secondaryConcepts {
		if v, ok := qp.Concepts[c]; ok {
			w += 1.1 * v
		}
	}
	// Extra specificity for direct phrase cues in prompt (excluding negated clauses via qp)
	rawHits := 0
	for _, cue := range rawCues {
		if strings.Contains(promptLower, cue) {
			rawHits++
		}
	}
	if rawHits > 0 {
		w += math.Min(3.0, float64(rawHits)*0.85)
	}
	// Style preset contributes a modest tie-break without overriding an explicit contrasting prompt
	styleLower := strings.ToLower(stylePreset)
	if styleLower != "" && (styleLower == wtID || strings.Contains(styleLower, wtID)) {
		w += 2.1
	}
	return math.Round(w*100) / 100
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func countHits(s string, subs ...string) int {
	n := 0
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			n++
		}
	}
	return n
}

func classifyNarrativeSignals(workType, promptLower, combinedLower string) (category, mode string, allowMulti, allowTextless bool) {
	allowMulti = containsAny(promptLower, "多主题", "几个方面", "非线性", "合集", "片段集", "multi-theme", "multi theme", "nonlinear", "non-linear", "anthology")
	allowTextless = containsAny(promptLower, "无文字", "不要文字", "纯视觉", "纯画面", "无字幕", "no text", "textless", "wordless", "pure visual", "visual only")

	switch {
	case workType == "3d-product-explainer":
		category = "industrial_breakdown"
	case workType == "festive-card":
		category = "festive_ceremonial"
	case workType == "music-visualizer" || containsAny(promptLower, "抽象", "视觉艺术", "流体艺术", "几何律动", "生成艺术", "abstract art", "abstract visual", "generative art"):
		category = "abstract_visual"
	case containsAny(promptLower, "情绪", "治愈", "孤独", "诗意", "梦境", "氛围感", "意境", "emotional", "poetic", "mood piece", "ambient"):
		category = "emotional_mood"
	case containsAny(promptLower, "数据故事", "数据变化", "增长曲线", "统计图表", "data story", "data visualization", "growth chart", "metrics"):
		category = "data_story"
	case workType == "knowledge-explainer" || workType == "pixel-explainer":
		category = "explainer_science"
	case workType == "card-product-show" || workType == "app-feature-demo":
		category = "product_showcase"
	case workType == "brand-narrative" || workType == "logo-intro" || workType == "web-portfolio-recap":
		category = "brand_narrative"
	default:
		if containsAny(combinedLower, "科普", "原理", "机制", "explainer", "how it works") {
			category = "explainer_science"
		} else {
			category = "general"
		}
	}

	switch {
	case allowTextless:
		mode = "pure_visual"
	case category == "abstract_visual" || allowMulti:
		mode = "non_linear_visual"
	case category == "emotional_mood" || category == "festive_ceremonial":
		mode = "emotional_montage"
	case category == "industrial_breakdown":
		mode = "structural_reveal"
	case category == "data_story":
		mode = "data_progression"
	case category == "brand_narrative":
		mode = "emotional_montage"
	default:
		mode = "progressive_explanation"
	}
	return category, mode, allowMulti, allowTextless
}
