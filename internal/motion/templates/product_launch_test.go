package templates

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProductLaunchShowcaseSpecAndDeterministicRender(t *testing.T) {
	reg := DefaultRegistry()
	ts, ok := reg.Get(TemplateIDProductLaunchShowcase)
	if !ok {
		t.Fatalf("expected %s to be registered in DefaultRegistry", TemplateIDProductLaunchShowcase)
	}
	if ts.Category != "experimental_product_launch" {
		t.Fatalf("expected experimental candidate category, got %q", ts.Category)
	}
	if ts.Renderer.DefaultDurationSec != 13 || ts.Renderer.DefaultFPS != 30 {
		t.Fatalf("expected 13s 30fps renderer spec, got %+v", ts.Renderer)
	}
	if len(ts.Scenes) != 7 || len(ts.Shots) != 7 || len(ts.TransitionGraph) != 6 {
		t.Fatalf("expected 7 scenes/shots and 6 causal edges, got scenes=%d shots=%d edges=%d", len(ts.Scenes), len(ts.Shots), len(ts.TransitionGraph))
	}

	// Verify both modes x both aspect ratios render deterministically with Strict CSP.
	for _, mode := range []string{ProductLaunchAssetModeLayeredHardware, ProductLaunchAssetModeSingleImage} {
		for _, ar := range []string{"16:9", "9:16"} {
			p := RenderParams{
				AspectRatio: ar,
				Seed:        20270801,
				Palette:     "daylight_studio",
				TextSlots: map[string]string{
					"assetMode":      mode,
					"productName":    "SOLIS A1",
					"launchHeadline": "声学雕塑 · 随行而至",
				},
			}
			r1, err := reg.ResolveTemplateInstance(TemplateIDProductLaunchShowcase, p, nil)
			if err != nil {
				t.Fatalf("mode=%s ar=%s render failed: %v", mode, ar, err)
			}
			r2, err := reg.ResolveTemplateInstance(TemplateIDProductLaunchShowcase, p, nil)
			if err != nil {
				t.Fatalf("repeat render failed: %v", err)
			}
			if r1.HTMLSHA256 != r2.HTMLSHA256 {
				t.Fatalf("non-deterministic HTML SHA256 for mode=%s ar=%s", mode, ar)
			}
			if !strings.Contains(r1.HTML, "Content-Security-Policy") || !strings.Contains(r1.HTML, "/motion/templates/product_launch_v1/engine.js") {
				t.Fatalf("missing Strict CSP or modular engine script in rendered HTML")
			}
		}
	}
}

func TestProductLaunchParameterBoundsInjectionAndPatchUndo(t *testing.T) {
	reg := DefaultRegistry()

	// 1. Long bilingual text truncation + XSS script breakout neutralization
	res, err := reg.ResolveTemplateInstance(TemplateIDProductLaunchShowcase, RenderParams{
		AspectRatio: "16:9",
		TextSlots: map[string]string{
			"productName":    "UltraLongProductName-超长中英文混排测试产品名称12345",
			"launchHeadline": "</script><script>alert(1)</script>超级长标题测试",
			"assetMode":      "invalid_mode_enum",
		},
		Keywords: []string{"卖点一超长文案测试超过二十八个字符边界保护验证一二三四五六", "卖点二", "卖点三", "多余卖点四"},
	}, nil)
	if err != nil {
		t.Fatalf("unexpected error on clamped bounds: %v", err)
	}
	if !res.FallbackUsed || len(res.DegradedReasons) < 2 {
		t.Fatalf("expected honest FallbackUsed=true and degraded reasons, got fallback=%v reasons=%v", res.FallbackUsed, res.DegradedReasons)
	}
	if strings.Contains(res.HTML, "</script><script>alert") {
		t.Fatalf("HTML/JS injection was not neutralized!")
	}
	if res.ResolvedParams["assetMode"] != ProductLaunchAssetModeSingleImage {
		t.Fatalf("expected invalid assetMode fallback to single_image, got %q", res.ResolvedParams["assetMode"])
	}

	// 2. Empty optional features list hides highlights cleanly (no fabricated defaults)
	resEmpty, err := reg.ResolveTemplateInstance(TemplateIDProductLaunchShowcase, RenderParams{
		AspectRatio: "9:16",
		TextSlots: map[string]string{
			"productName": "VELA T1",
			"subtitle":    "",
			"ctaText":     "",
		},
		Keywords: []string{},
	}, nil)
	if err != nil {
		t.Fatalf("empty optional fields failed: %v", err)
	}
	if resEmpty.ResolvedParams["features"] != "" || resEmpty.ResolvedParams["subtitle"] != "" || resEmpty.ResolvedParams["ctaText"] != "" {
		t.Fatalf("expected empty optional fields to remain hidden, got %+v", resEmpty.ResolvedParams)
	}

	// 3. Strict asset governance rejects inline base64 / external URL / unverified asset
	strictVerifier := func(slotID, assetID string) (*VerifiedAssetEvidence, error) {
		if assetID == "ast-prod-ok" {
			return &VerifiedAssetEvidence{
				AssetID: "ast-prod-ok", URL: "/api/v1/assets/ast-prod-ok/content",
				MimeType: "image/png", SHA256: strings.Repeat("a", 64),
				UsageClass: "production_asset", License: "MIT",
				AuthorizationScope: "public_redistribution", PublicRedistributionAllow: true, Verified: true,
			}, nil
		}
		return nil, fmt.Errorf("unauthorized asset %s", assetID)
	}

	for _, badURL := range []string{
		"data:image/png;base64,iVBORw0KGgo=",
		"https://evil.example.com/p.png",
		"/api/v1/assets/../../etc/passwd",
		"/api/v1/assets/ast-unverified/content",
	} {
		_, err := reg.ResolveTemplateInstance(TemplateIDProductLaunchShowcase, RenderParams{
			AspectRatio:           "16:9",
			StrictAssetGovernance: true,
			AssetSlots:            map[string]string{"productImageUrl": badURL},
		}, strictVerifier)
		if err == nil {
			t.Fatalf("expected strict asset governance rejection for %q", badURL)
		}
	}

	// 4. Local Patch + Undo exact restoration & cross-template isolation
	baseParams := RenderParams{
		AspectRatio: "16:9",
		Seed:        20270801,
		Palette:     "daylight_studio",
		TextSlots:   map[string]string{"productName": "KRONO M1", "launchHeadline": "光学雕塑 · 真实定格", "assetMode": "single_image"},
		AssetSlots:  map[string]string{"productImageUrl": "/api/v1/assets/ast-prod-ok/content"},
	}
	rBefore, err := reg.ResolveTemplateInstance(TemplateIDProductLaunchShowcase, baseParams, strictVerifier)
	if err != nil {
		t.Fatalf("base render failed: %v", err)
	}

	newName := "KRONO M2 PRO"
	newMode := ProductLaunchAssetModeLayeredHardware
	// Stage 5-A2: Switching to layered_hardware while single-image productImageUrl is still bound MUST be rejected.
	if _, _, incompatErr := ApplyTemplatePatch(ProductLaunchShowcaseSpec(), baseParams, TemplatePatch{
		ProductName: &newName,
		AssetMode:   &newMode,
	}); incompatErr == nil {
		t.Fatalf("Stage 5-A2 violation: expected layered_mode_incompatible_single_image when productImageUrl remains bound")
	}

	emptyImg := ""
	patchedParams, undoSnap, err := ApplyTemplatePatch(ProductLaunchShowcaseSpec(), baseParams, TemplatePatch{
		ProductName:     &newName,
		AssetMode:       &newMode,
		ProductImageURL: &emptyImg,
	})
	if err != nil {
		t.Fatalf("ApplyTemplatePatch failed: %v", err)
	}
	rAfter, err := reg.ResolveTemplateInstance(TemplateIDProductLaunchShowcase, patchedParams, strictVerifier)
	if err != nil {
		t.Fatalf("patched render failed: %v", err)
	}
	if rAfter.HTMLSHA256 == rBefore.HTMLSHA256 || rAfter.ResolvedParams["productName"] != "KRONO M2 PRO" {
		t.Fatalf("expected patch to change rendered output")
	}
	rUndo, err := reg.ResolveTemplateInstance(TemplateIDProductLaunchShowcase, undoSnap, strictVerifier)
	if err != nil {
		t.Fatalf("undo render failed: %v", err)
	}
	if rUndo.HTMLSHA256 != rBefore.HTMLSHA256 {
		t.Fatalf("undo did not restore exact original HTML SHA256")
	}

	// Cross-template isolation: productName must be rejected on seaside template
	_, _, crossErr := ApplyTemplatePatch(SeasideBirthdayPostcardSpec(), RenderParams{AspectRatio: "16:9"}, TemplatePatch{
		ProductName: &newName,
	})
	if crossErr == nil {
		t.Fatalf("expected cross_template_slot_forbidden when patching productName onto seaside template")
	}
}

func TestProductLaunchP103NoFictionalDemoInheritanceAndP2Guards(t *testing.T) {
	reg := DefaultRegistry()

	// P1-03: Single-image real user product with omitted optional copy MUST NOT inherit SOLIS A1 demo specs.
	resUser, err := reg.ResolveTemplateInstance(TemplateIDProductLaunchShowcase, RenderParams{
		AspectRatio: "16:9",
		TextSlots:   map[string]string{"assetMode": ProductLaunchAssetModeSingleImage},
		AssetSlots:  map[string]string{"productImageUrl": "/api/v1/assets/ast-real-user/content"},
	}, nil)
	if err != nil {
		t.Fatalf("single_image render failed: %v", err)
	}
	for _, forbidden := range []string{"SOLIS A1", "118 dB", "48 小时", "48 HRS", "12ms", "STUDIO ACOUSTIC EDITION", "四层精密声学解构"} {
		if strings.Contains(resUser.HTML, forbidden) {
			t.Fatalf("P1-03 violation: single_image user product silently inherited demo claim %q", forbidden)
		}
	}
	if resUser.ResolvedParams["features"] != "" || resUser.ResolvedParams["subtitle"] != "" {
		t.Fatalf("P1-03 violation: expected omitted optional features/subtitle to stay empty on single_image, got %+v", resUser.ResolvedParams)
	}

	// P1-02: All declared editable text spans must be present in #cv-governed-assets and read by bootstrap script.
	for _, objID := range []string{
		"obj-s01-title", "obj-bg-title", "obj-s02-title", "obj-s03-climax",
		"obj-s04-feature", "obj-s05-feature", "obj-s06-feature", "obj-s07-lockup",
	} {
		if !strings.Contains(resUser.HTML, fmt.Sprintf(`data-cv-obj="%s"`, objID)) {
			t.Fatalf("P1-02 violation: missing governed span for declared editable object %s", objID)
		}
		if !strings.Contains(resUser.HTML, fmt.Sprintf(`readSpan('%s')`, objID)) &&
			!strings.Contains(resUser.HTML, fmt.Sprintf(`#cv-governed-assets [data-cv-obj="%s"]`, objID)) {
			t.Fatalf("P1-02 violation: bootstrap script does not read patched span %s", objID)
		}
	}

	// P2: Real engine.js LF-normalized content SHA-256 must match ProductLaunchShowcaseSpec().AssetManifest[0].SHA256.
	enginePath := filepath.Join("..", "..", "..", "frontend", "public", "motion", "templates", "product_launch_v1", "engine.js")
	rawBytes, readErr := os.ReadFile(enginePath)
	if readErr != nil {
		t.Fatalf("read engine.js for P2 SHA-256 check: %v", readErr)
	}
	normalized := strings.ReplaceAll(string(rawBytes), "\r\n", "\n")
	sum := sha256.Sum256([]byte(normalized))
	actualSHA := hex.EncodeToString(sum[:])
	specSHA := ProductLaunchShowcaseSpec().AssetManifest[0].SHA256
	if actualSHA != specSHA {
		t.Fatalf("P2 engine.js SHA-256 mismatch: spec=%s actual=%s", specSHA, actualSHA)
	}

	// P2: Experimental candidate MUST NOT be auto-recommended by prompt heuristics or unrequested mock proposal.
	autoRes := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		Prompt: "制作一个高端科技产品发布与核心功能亮点展示宣传短片",
	})
	if autoRes.TemplateID == TemplateIDProductLaunchShowcase {
		t.Fatalf("P2 violation: experimental candidate was auto-recommended by prompt heuristic")
	}

	mockUnrequested := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		Prompt:           "产品发布短片",
		MockProposalJSON: `{"templateId":"tpl-product-launch-showcase","confidence":0.95,"reason":"auto"}`,
	})
	if mockUnrequested.Accepted || mockUnrequested.TemplateID == TemplateIDProductLaunchShowcase {
		t.Fatalf("P2 violation: unrequested mock proposal should not select experimental candidate: %+v", mockUnrequested)
	}

	explicitRes := SelectAndValidateTemplate(reg, TemplateSelectionRequest{
		Prompt:              "产品发布短片",
		PreferredTemplateID: TemplateIDProductLaunchShowcase,
	})
	if !explicitRes.Accepted || explicitRes.TemplateID != TemplateIDProductLaunchShowcase {
		t.Fatalf("expected explicit PreferredTemplateID selection of experimental candidate to succeed, got %+v", explicitRes)
	}
}
