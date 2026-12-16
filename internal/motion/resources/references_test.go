package resources

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createValidReferenceFixture(t *testing.T, rootDir, id string) CaseEntry {
	t.Helper()
	refDir := filepath.Join(rootDir, id)
	if err := os.MkdirAll(filepath.Join(refDir, "keyframes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(refDir, "implementation"), 0o755); err != nil {
		t.Fatal(err)
	}

	writeAndHash := func(rel, content string) string {
		abs := filepath.Join(rootDir, filepath.FromSlash(rel))
		if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		h, err := FileSHA256Hex(abs)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}

	thumbRel := id + "/thumbnail.jpg"
	vidRel := id + "/preview.mp4"
	kfRel := id + "/keyframes/kf-01.jpg"
	htmlRel := id + "/implementation/index.html"
	designRel := id + "/design-analysis.md"
	motionRel := id + "/motion-analysis.md"

	thumbHash := writeAndHash(thumbRel, "fake-jpg-thumb-bytes")
	vidHash := writeAndHash(vidRel, "fake-mp4-video-bytes")
	kfHash := writeAndHash(kfRel, "fake-jpg-kf-bytes")
	htmlHash := writeAndHash(htmlRel, "<!doctype html><html><body><svg></svg></body></html>")
	_ = writeAndHash(designRel, "# Design Analysis\nClean 7% safe margin.")
	_ = writeAndHash(motionRel, "# Motion Analysis\nSmooth power3.out timing.")

	entry := CaseEntry{
		ID:             id,
		Title:          "Test Visual Reference",
		Category:       "product",
		WorkTypes:      []string{"3d-product-explainer"},
		RecipeIDs:      []string{"recipe-3d-product-explainer"},
		Tags:           []string{"product", "exploded"},
		AspectRatio:    "16:9",
		DurationSec:    8,
		Engine:         "gsap-svg",
		Version:        "1.0.0",
		License:        "MIT",
		ResourceKind:   ResourceKindExecutableCase,
		Maturity:       MaturityCuratedApproved,
		VisualTraits:   &VisualTraits{PaletteRoles: []string{"#F4F2EB", "#182A34"}, SafeMarginPercent: 7},
		MotionTraits:   &MotionTraits{PacingProfile: "establish-explode-reassemble"},
		Preview:        &ReferencePreview{ThumbnailPath: thumbRel, ThumbnailSHA256: thumbHash, VideoPath: vidRel, VideoSHA256: vidHash, Width: 960, Height: 540, FPS: 24},
		Keyframes:      []ReferenceKeyframe{{ID: "kf-01", TimeSec: 1.0, Role: "hero", Path: kfRel, SHA256: kfHash, Width: 960, Height: 540}},
		Implementation: &ReferenceImplementation{EntryHTMLPath: htmlRel, EntryHTMLSHA256: htmlHash, SupportedEngines: []string{"gsap-svg"}, RuntimeVersion: "5.0-m1", SelfContained: true},
		Dependencies:   &ReferenceDependencies{ExternalNetworkRequired: false},
		Provenance:     &ReferenceProvenance{SourceType: "original_canvloom", License: "MIT", RedistributionAllowed: true, VerifiedAt: "2026-12-15"},
		TechnicalVerification: &TechnicalVerification{
			Status: "passed", VerifiedAt: "2026-12-15T00:00:00Z", ChromiumRendered: true, SeekVerified: true, ZeroExternalRequests: true, TechScore: 100,
		},
		DesignAnalysisPath:    designRel,
		MotionAnalysisPath:    motionRel,
		StructuredTextSummary: "Compact visual summary for pure-text fallback.",
	}

	contentHash, err := ComputeReferenceContentSHA256(entry, rootDir)
	if err != nil {
		t.Fatalf("compute content hash: %v", err)
	}
	entry.ContentSHA256 = contentHash
	entry.HumanReview = &HumanReviewRecord{
		Status:                "approved",
		Reviewer:              "apizeno",
		ReviewedAt:            "2026-12-15T12:00:00Z",
		ReviewedVersion:       "1.0.0",
		ReviewedContentSHA256: contentHash,
		RubricScores:          map[string]int{"aesthetics": 5, "composition": 5},
		Notes:                 "Verified clean composition and timing.",
	}
	return entry
}

func TestQ5_ReferenceAdmissionGatesStrictEnforcement(t *testing.T) {
	root := t.TempDir()
	valid := createValidReferenceFixture(t, root, "ref-b01-optical-cutaway")

	// 1. Valid curated_approved passes all 6 gates
	adm := EvaluateProductionAdmission(valid, root)
	if !adm.Eligible {
		t.Fatalf("expected valid reference to be admitted, got reasons: %v", adm.Reasons)
	}

	// 2. Automated/model reviewer cannot fake human approval
	autoRev := valid
	hrCopy := *valid.HumanReview
	hrCopy.Reviewer = "VLM"
	autoRev.HumanReview = &hrCopy
	if res := EvaluateProductionAdmission(autoRev, root); res.Eligible {
		t.Fatalf("expected automated reviewer 'VLM' to be rejected")
	}

	// 3. Candidate unreviewed cannot be admitted even if technical check passed
	cand := valid
	cand.Maturity = MaturityCandidateUnreviewed
	if res := EvaluateProductionAdmission(cand, root); res.Eligible {
		t.Fatalf("expected candidate_unreviewed to be rejected")
	}

	// 4. Version bump invalidates previous human approval
	bumped := valid
	bumped.Version = "1.1.0"
	if res := EvaluateProductionAdmission(bumped, root); res.Eligible {
		t.Fatalf("expected version bump without re-review to be rejected")
	}

	// 5. Mutating design analysis or source file invalidates content SHA-256 and blocks admission
	if err := os.WriteFile(filepath.Join(root, "ref-b01-optical-cutaway", "design-analysis.md"), []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if res := EvaluateProductionAdmission(valid, root); res.Eligible {
		t.Fatalf("expected mutated design-analysis.md to invalidate content SHA-256 and reject admission")
	}
}

func TestQ5_NoBypassViaExplicitIDOrRecipeOrRevocation(t *testing.T) {
	root := t.TempDir()
	valid := createValidReferenceFixture(t, root, "ref-b01-optical-cutaway")
	unreviewed := createValidReferenceFixture(t, root, "ref-b01-exploded-energy-core")
	unreviewed.Maturity = MaturityCandidateUnreviewed
	unreviewed.HumanReview.Status = "pending"

	reg := NewRegistry()
	reg.SetVisualReferences(root, []CaseEntry{valid, unreviewed})

	// Explicit ID lookup for valid succeeds
	if got, adm := reg.LookupProductionVisualReference("ref-b01-optical-cutaway"); !adm.Eligible || got == nil {
		t.Fatalf("expected admitted reference via LookupProductionVisualReference, got %+v", adm)
	}
	// Explicit ID lookup for unreviewed MUST fail (no bypass!)
	if got, adm := reg.LookupProductionVisualReference("ref-b01-exploded-energy-core"); adm.Eligible || got != nil {
		t.Fatalf("explicit ID lookup must NOT bypass human review gate")
	}
	// Legacy text_blueprint MUST fail visual admission
	if got, adm := reg.LookupProductionVisualReference("case-industrial-exploded-hardware"); adm.Eligible || got != nil {
		t.Fatalf("legacy text_blueprint must NOT be admitted as production visual reference")
	}

	// Recipe links return ONLY admitted references
	recRefs := reg.RecipeAdmittedVisualReferences("recipe-3d-product-explainer")
	if len(recRefs) != 1 || recRefs[0].ID != "ref-b01-optical-cutaway" {
		t.Fatalf("expected only 1 admitted reference for recipe-3d-product-explainer, got %d", len(recRefs))
	}

	// Revocation immediately blocks production admission
	if !reg.RevokeVisualReference("ref-b01-optical-cutaway", "quality regression") {
		t.Fatalf("expected revocation to succeed")
	}
	if got, adm := reg.LookupProductionVisualReference("ref-b01-optical-cutaway"); adm.Eligible || got != nil {
		t.Fatalf("revoked reference must immediately be blocked")
	}
	if len(reg.ProductionVisualReferences()) != 0 {
		t.Fatalf("expected 0 production visual references after revocation")
	}
}

func TestQ5_ValidateReferencePathBlocksTraversalAndURLs(t *testing.T) {
	root := t.TempDir()
	badPaths := []string{
		"",
		"../secret.txt",
		"ref-01/../../etc/passwd",
		"/etc/passwd",
		`\Windows\System32\drivers\etc\hosts`,
		"C:\\secret.txt",
		"https://evil.example/ref.jpg",
		"http://127.0.0.1:8080/api",
		"file:///etc/passwd",
		"data:image/png;base64,AAAA",
	}
	for _, p := range badPaths {
		if _, err := ValidateReferencePath(root, p); err == nil {
			t.Errorf("expected ValidateReferencePath(%q) to fail", p)
		}
	}
	if _, err := ValidateReferencePath(root, "ref-01/keyframes/kf-01.jpg"); err != nil {
		t.Errorf("expected clean relative path to pass, got: %v", err)
	}
}

func TestQ5_LoadReferencesFromDirAndStaticDirResolution(t *testing.T) {
	root := t.TempDir()
	valid := createValidReferenceFixture(t, root, "ref-b01-optical-cutaway")
	manBytes, _ := json.MarshalIndent(valid, "", "  ")
	if err := os.WriteFile(filepath.Join(root, "ref-b01-optical-cutaway", "manifest.json"), manBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	idx := ReferenceIndex{
		SchemaVersion: "2.0",
		Entries: []ReferenceIndexEntry{
			{ID: valid.ID, Version: valid.Version, ManifestPath: valid.ID + "/manifest.json", Maturity: string(valid.Maturity)},
		},
	}
	idxBytes, _ := json.MarshalIndent(idx, "", "  ")
	if err := os.WriteFile(filepath.Join(root, "index.json"), idxBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("CANVLOOM_MOTION_REFERENCES_DIR", root)
	if resolved := ResolveReferenceRootDir(""); resolved != root {
		t.Fatalf("expected env resolved root %q, got %q", root, resolved)
	}

	loaded, err := LoadReferencesFromDir(root)
	if err != nil {
		t.Fatalf("LoadReferencesFromDir failed: %v", err)
	}
	if len(loaded) != 1 || !loaded[0].ProductionAdmitted {
		t.Fatalf("expected 1 admitted reference loaded, got %+v", loaded)
	}
}

func TestQ5_LegacyBlueprintsAndRecipesCleanOfUnconditionalSealStamp(t *testing.T) {
	reg := NewRegistry()
	cat := reg.Catalog()
	for _, c := range cat.Cases {
		if c.ResourceKind == ResourceKindTextBlueprint {
			if c.ProductionAdmitted {
				t.Errorf("legacy text_blueprint %s must never be production admitted", c.ID)
			}
			if c.TechnicalVerification == nil || c.TechnicalVerification.Status != "not_applicable" {
				t.Errorf("legacy text_blueprint %s must mark technicalVerification=not_applicable", c.ID)
			}
		}
		if c.ID == "case-editorial-kinetic-type" {
			combined := strings.ToLower(c.Concept + " " + c.MotionLanguage + " " + strings.Join(c.SceneBlueprint, " "))
			if strings.Contains(combined, "seal") || strings.Contains(combined, "stamp") {
				t.Errorf("case-editorial-kinetic-type still contains unconditional seal/stamp inducement")
			}
		}
	}
	for _, r := range cat.Recipes {
		if r.ID == "recipe-knowledge-explainer" {
			if strings.Contains(strings.ToLower(r.PacingAndCamera), "seal") {
				t.Errorf("recipe-knowledge-explainer PacingAndCamera still induces 'seal'")
			}
		}
	}
}
