package agent

import (
	"math"
	"strings"
)

// TaskAnalysis captures lightweight, deterministic complexity and modality analysis
// derived from the user brief, style preset, duration, and asset inputs without
// incurring an extra LLM round-trip (Q1-01).
type TaskAnalysis struct {
	Purpose                 string   `json:"purpose"`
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
	lower := strings.ToLower(prompt + " " + strings.TrimSpace(in.StylePreset))
	dur := in.DurationSec
	if dur < 3 {
		dur = 8
	}
	if dur > 360 {
		dur = 360
	}

	score := 25
	reasons := make([]string, 0, 6)

	purpose := "general"
	motionType := "editorial-motion"
	engine := "gsap-svg"

	switch {
	case containsAny(lower, "3d", "爆炸", "拆解", "原理", "镜头", "芯片", "电池", "硬件", "架构", "exploded", "cutaway", "hardware", "mechanical", "isometric"):
		purpose = "3d-product-explainer"
		motionType = "spatial-exploded"
		engine = "hybrid"
		score += 40
		reasons = append(reasons, "spatial/exploded structural breakdown requires layered geometry and callouts")
	case containsAny(lower, "像素", "pixel", "8-bit", "retro", "游戏面板"):
		purpose = "pixel-explainer"
		motionType = "pixel-sprite"
		engine = "gsap-canvas"
		score += 25
		reasons = append(reasons, "pixel-art scene requires crisp grid/canvas rendering")
	case containsAny(lower, "app", "界面", "交互", "点击", "工作流", "卡片", "dashboard", "ui", "walkthrough"):
		purpose = "app-feature-demo"
		motionType = "ui-interaction"
		engine = "hybrid"
		score += 25
		reasons = append(reasons, "UI/card showcase requires multi-panel hierarchy and cursor/state choreography")
	case containsAny(lower, "地图", "航线", "历史", "数据", "图表", "增长", "年度", "科普", "纸墨", "墨印", "map", "chart", "infographic", "knowledge"):
		purpose = "knowledge-explainer"
		motionType = "editorial-kinetic"
		engine = "hybrid"
		score += 22
		reasons = append(reasons, "editorial/knowledge storytelling requires clear typography, diagrams, and pacing")
	case containsAny(lower, "logo", "片头", "扫光", "标志", "ident"):
		purpose = "logo-intro"
		motionType = "specular-reveal"
		engine = "gsap-svg"
		score -= 5
		reasons = append(reasons, "focused logo reveal has compact object count")
	case containsAny(lower, "品牌", "叙事", "几何", "色块", "变形", "brand", "minimal", "kinetic"):
		purpose = "brand-narrative"
		motionType = "geometric-morph"
		engine = "hybrid"
		score += 18
		reasons = append(reasons, "brand narrative relies on bold typography and geometric transitions")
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

	return TaskAnalysis{
		Purpose:                 purpose,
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
