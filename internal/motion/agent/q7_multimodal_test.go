package agent

import "testing"

func TestQ7P112ProductionAssetClassificationWordBoundariesAndPrecedence(t *testing.T) {
	cases := []struct {
		name       string
		prompt     string
		workType   string
		wantNeeded bool
		wantRole   string
	}{
		{
			name:       "EN pure bar chart must NOT match 'art' in 'chart'",
			prompt:     "Create an animated bar chart showing quarterly revenue growth",
			workType:   "general",
			wantNeeded: false,
			wantRole:   "procedural_only",
		},
		{
			name:       "EN product sales bar chart must stay procedural",
			prompt:     "Animated product sales bar chart comparing Q1 to Q4 metrics",
			workType:   "general",
			wantNeeded: false,
			wantRole:   "procedural_only",
		},
		{
			name:       "ZH product sales chart must stay procedural",
			prompt:     "制作一个产品销量柱状图与年度增长公式动画",
			workType:   "general",
			wantNeeded: false,
			wantRole:   "procedural_only",
		},
		{
			name:       "ZH pure kinetic typography must stay procedural",
			prompt:     "纯文字动效排版展示品牌宣言",
			workType:   "general",
			wantNeeded: false,
			wantRole:   "procedural_only",
		},
		{
			name:       "EN photorealistic product launch needs hero_subject",
			prompt:     "Luxury watch product launch intro with dramatic studio lighting",
			workType:   "card-product-show",
			wantNeeded: true,
			wantRole:   "hero_subject",
		},
		{
			name:       "ZH photorealistic product launch needs hero_subject",
			prompt:     "高端手表产品写实发布片头",
			workType:   "card-product-show",
			wantNeeded: true,
			wantRole:   "hero_subject",
		},
		{
			name:       "Hybrid chart with explicit raster studio texture background",
			prompt:     "Data chart overlay on a dark marble texture background",
			workType:   "data_story",
			wantNeeded: true,
			wantRole:   "background_texture",
		},
		{
			name:       "EN fine art showcase matches standalone word 'art'",
			prompt:     "Minimalist fine art exhibition poster motion",
			workType:   "general",
			wantNeeded: true,
			wantRole:   "background_texture",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			role, needed, reason := classifyQ7ProductionAssetNeed(tc.prompt, "", TaskAnalysis{WorkType: tc.workType})
			if needed != tc.wantNeeded || role != tc.wantRole {
				t.Fatalf("prompt=%q => got (needed=%v, role=%q, reason=%q), want (needed=%v, role=%q)",
					tc.prompt, needed, role, reason, tc.wantNeeded, tc.wantRole)
			}
		})
	}
}

func TestQ7P113StyleframeAspectRatioResolutionAndMismatchDetection(t *testing.T) {
	if sz, _ := ResolveStyleframeImageSize("16:9"); sz != "1792x1024" {
		t.Fatalf("expected 1792x1024 for 16:9, got %q", sz)
	}
	if sz, _ := ResolveStyleframeImageSize("9:16"); sz != "1024x1792" {
		t.Fatalf("expected 1024x1792 for 9:16, got %q", sz)
	}
	if sz, _ := ResolveStyleframeImageSize("1:1"); sz != "1024x1024" {
		t.Fatalf("expected 1024x1024 for 1:1, got %q", sz)
	}

	// Matching 16:9 actual dimensions (128x72) -> matched=true
	if _, matched, note := EvaluateAspectRatioMatch("16:9", 128, 72); !matched || note != "" {
		t.Fatalf("expected 128x72 to match 16:9, got matched=%v note=%q", matched, note)
	}
	// Square 1024x1024 returned for 16:9 target -> MUST NOT claim matched!
	if _, matched, note := EvaluateAspectRatioMatch("16:9", 1024, 1024); matched || note == "" {
		t.Fatalf("expected 1024x1024 for 16:9 to report aspect mismatch, got matched=%v note=%q", matched, note)
	}
}
