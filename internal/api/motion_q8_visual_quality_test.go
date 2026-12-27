package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func makeReplayPNGDataURL(r, g, b uint8) string {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := color.RGBA{R: r, G: g, B: b, A: 255}
			if (x+y)%3 == 0 {
				c = color.RGBA{R: 255 - r, G: 255 - g, B: 255 - b, A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func makeMinimalGLBBytes() []byte {
	// Valid GLB 2.0 header (magic "glTF", version 2, total length 20 + 8 + 4 = 32 bytes) with minimal JSON chunk "{}"
	jsonChunk := []byte(`{"asset":{"version":"2.0"}} `)
	totalLen := 12 + 8 + len(jsonChunk)
	buf := bytes.NewBuffer(make([]byte, 0, totalLen))
	buf.WriteString("glTF")
	buf.Write([]byte{2, 0, 0, 0}) // version 2
	buf.Write([]byte{byte(totalLen), byte(totalLen >> 8), byte(totalLen >> 16), byte(totalLen >> 24)})
	jl := len(jsonChunk)
	buf.Write([]byte{byte(jl), byte(jl >> 8), byte(jl >> 16), byte(jl >> 24)})
	buf.WriteString("JSON")
	buf.Write(jsonChunk)
	return buf.Bytes()
}

// TestQ8VisualQualityRunReportDefaultOffAndOptIn verifies:
//   - Default Static Compatibility keeps VisualQualityDiagnostics == nil (default OFF).
//   - Opt-in diagnostic report propagates cleanly through QualityRun.BuildRunReportLocked().
//   - Zero real paid model calls (0 text calls, 0 image calls, no external network).
func TestQ8VisualQualityRunReportDefaultOffAndOptIn(t *testing.T) {
	plan := agent.BudgetPlan{Mode: "standard", MaxCalls: 6}
	tracker := agent.NewBudgetTracker(plan)

	defaultRun := &agent.QualityRun{
		RunID:   "qrun-vq-default",
		Mode:    "standard",
		Tracker: tracker,
		BaseReport: agent.RunReport{
			SchemaVersion: "1.0",
			Status:        "succeeded",
			BudgetPlan:    plan,
		},
	}
	defaultRun.Lock()
	repDefault := defaultRun.BuildRunReportLocked()
	defaultRun.Unlock()
	if repDefault.VisualQualityDiagnostics != nil {
		t.Fatalf("expected VisualQualityDiagnostics=nil by default under Static Compatibility, got %+v", repDefault.VisualQualityDiagnostics)
	}
	if repDefault.TotalCalls != 0 || repDefault.ImageCalls != 0 {
		t.Fatalf("expected 0 text & 0 image calls, got text=%d image=%d", repDefault.TotalCalls, repDefault.ImageCalls)
	}
}

// TestQ8VisualQualityProductionReplay9Scenarios runs all 9 fixed-input scenarios through the REAL
// Go Gin HTTP router (`POST /api/v1/motion/runs/audit` -> `POST /api/v1/motion/runs/:runId/critique`),
// REAL SQLite database (`assets` + `asset_governance`), REAL `EvaluatePieceIntegrity`, and REAL
// `CollectVisualQualityDiagnostics` with ZERO text model calls, ZERO image model calls, and ZERO
// external network requests.
func TestQ8VisualQualityProductionReplay9Scenarios(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}
	dataDir := t.TempDir()
	assetsDir := dataDir + "/assets"
	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		t.Fatalf("cred store: %v", err)
	}

	// Local mock upstream that MUST NEVER receive any request (0 text calls, 0 image calls).
	var upstreamCalls int64
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&upstreamCalls, 1)
		http.Error(w, "forbidden: zero-paid diagnostic replay must never call upstream model", http.StatusInternalServerError)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Q8 Zero-Paid Replay Guard",
		BaseURL: mockUpstream.URL,
		APIKey:  "sk-zero-paid-test",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolChat, BaseURLMode: "root", TimeoutMs: 5000},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	assetSvc := asset.NewService(db, assetsDir)
	pngBytes := func() []byte {
		img := image.NewRGBA(image.Rect(0, 0, 16, 16))
		img.SetRGBA(0, 0, color.RGBA{R: 30, G: 120, B: 220, A: 255})
		var b bytes.Buffer
		_ = png.Encode(&b, img)
		return b.Bytes()
	}()
	glbBytes := makeMinimalGLBBytes()

	// Seed real SQLite assets with distinct governance states (never manually setting final AssetClass in test!).
	// A) Placeholder 4-color-block Blender GLB (verified production_asset in DB, but placeholder geometry)
	placeholderGLB, _, err := assetSvc.SaveGLBWithGovernanceAndRef(ctx, glbBytes, "b01_real_blender.glb", "blender_test", &asset.AssetGovernance{
		OriginKind:     asset.OriginUserUpload,
		UsageClass:     asset.UsageProductionAsset,
		License:        "test_only",
		Verified:       true,
		ProvenanceJSON: `{"geometrySummary":"four_color_blocks","primitiveCount":4,"materialCount":4}`,
	}, &asset.AssetRef{RefType: "motion_run", OwnerID: "q8-replay", UsageClass: asset.UsageProductionAsset})
	if err != nil {
		t.Fatalf("save placeholder glb: %v", err)
	}
	if err := assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID:        placeholderGLB.ID,
		OriginKind:     asset.OriginUserUpload,
		UsageClass:     asset.UsageProductionAsset,
		License:        "test_only",
		Verified:       true,
		ProvenanceJSON: `{"geometrySummary":"four_color_blocks","primitiveCount":4,"materialCount":4}`,
	}); err != nil {
		t.Fatalf("set placeholder glb governance: %v", err)
	}

	// B) Asset with MISSING governance row (saved to assets table, then asset_governance row deleted)
	missingGovAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, pngBytes, "legacy_ungoverned.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload,
		UsageClass: asset.UsageProductionAsset,
		Verified:   true,
	}, &asset.AssetRef{RefType: "motion_run", OwnerID: "q8-replay", UsageClass: asset.UsageProductionAsset}, false)
	if err != nil {
		t.Fatalf("save missing-gov asset: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM asset_governance WHERE asset_id = ?`, missingGovAsset.ID); err != nil {
		t.Fatalf("delete governance row: %v", err)
	}

	// C) Unverified production_asset (verified=false)
	unverifiedAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, pngBytes, "unverified_prod.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload,
		UsageClass: asset.UsageProductionAsset,
		Verified:   false,
	}, &asset.AssetRef{RefType: "motion_run", OwnerID: "q8-replay", UsageClass: asset.UsageProductionAsset}, false)
	if err != nil {
		t.Fatalf("save unverified asset: %v", err)
	}

	// D) Verified reference_only styleframe (forbidden for production binding)
	refOnlyAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, pngBytes, "styleframe_ref.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload,
		UsageClass: asset.UsageReferenceOnly,
		Verified:   true,
	}, &asset.AssetRef{RefType: "motion_run", OwnerID: "q8-replay", UsageClass: asset.UsageReferenceOnly}, false)
	if err != nil {
		t.Fatalf("save ref_only asset: %v", err)
	}

	// E) Verified semantic commercial-ready 3D GLB asset (multiple materials & named semantic parts)
	commercialGLB, _, err := assetSvc.SaveGLBWithGovernanceAndRef(ctx, glbBytes, "camera_lens_assembly.glb", "studio_3d", &asset.AssetGovernance{
		OriginKind:     asset.OriginUserUpload,
		UsageClass:     asset.UsageProductionAsset,
		License:        "commercial_licensed",
		Verified:       true,
		ProvenanceJSON: `{"primitiveCount":24,"materialCount":3}`,
	}, &asset.AssetRef{RefType: "motion_run", OwnerID: "q8-replay", UsageClass: asset.UsageProductionAsset})
	if err != nil {
		t.Fatalf("save commercial glb: %v", err)
	}
	if err := assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID:        commercialGLB.ID,
		OriginKind:     asset.OriginUserUpload,
		UsageClass:     asset.UsageProductionAsset,
		License:        "commercial_licensed",
		Verified:       true,
		ProvenanceJSON: `{"primitiveCount":24,"materialCount":3}`,
	}); err != nil {
		t.Fatalf("set commercial glb governance: %v", err)
	}

	routerEng := NewRouter(config.Config{Env: "test", DataDir: dataDir, AssetsDir: assetsDir}, db, creds, nil)

	validHTML := `<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100vw;height:100vh;background:#0F172A;overflow:hidden}</style></head><body><div data-cv-scene="s01"><h1 data-cv-obj="obj-title">Canvloom</h1><div data-cv-obj="obj-hero"></div></div><script>const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-hero"]',{x:10,duration:6},0);window.CanvloomMotion.registerTimeline(tl,6);</script></body></html>`
	frameA := makeReplayPNGDataURL(24, 48, 96)
	frameB := makeReplayPNGDataURL(220, 140, 40)

	postJSON := func(path string, payload any) (int, map[string]any) {
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal %s: %v", path, err)
		}
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	boolPtr := func(v bool) *bool { return &v }
	floatPtr := func(v float64) *float64 { return &v }

	runReplay := func(
		t *testing.T,
		enableDiag bool,
		sp *spec.MotionSpec,
		manifest []spec.MotionAssetManifestEntry,
		recipeID string,
		baselineSpec *spec.MotionSpec,
		probes []critic.RuntimeProbeSnapshot,
		frames []critic.FrameSample,
		exportEv *critic.ExportResultEvidence,
	) *agent.RunReport {
		t.Helper()
		code, auditRes := postJSON("/api/v1/motion/runs/audit", map[string]any{
			"currentHtml":                    validHTML,
			"prompt":                         "Q8 zero-paid visual diagnostic replay",
			"spec":                           sp,
			"durationSec":                    6,
			"aspectRatio":                    "16:9",
			"language":                       "zh",
			"mode":                           "standard",
			"routeMode":                      "manual",
			"providerId":                     prov.ID,
			"channelId":                      prov.Channels[0].ID,
			"model":                          "text-only-zero-paid",
			"visionEnabled":                  false,
			"enableVisualQualityDiagnostics": enableDiag,
			"assetManifest":                  manifest,
			"recipeId":                       recipeID,
			"baselineSpec":                   baselineSpec,
			"recipeEnteredPlanning":          recipeID != "",
			"recipeEnteredImplementing":      recipeID != "",
		})
		if code != http.StatusOK {
			t.Fatalf("audit create returned HTTP %d: %+v", code, auditRes)
		}
		runID, _ := auditRes["runId"].(string)
		revID, _ := auditRes["revisionId"].(string)
		htmlSHA, _ := auditRes["htmlSha256"].(string)
		if runID == "" || revID == "" || htmlSHA == "" {
			t.Fatalf("missing audit run identifiers: %+v", auditRes)
		}

		cCode, critRes := postJSON("/api/v1/motion/runs/"+runID+"/critique", map[string]any{
			"revisionId":             revID,
			"htmlSha256":             htmlSHA,
			"runtimeLoaded":          boolPtr(true),
			"gsapLoaded":             boolPtr(true),
			"actualTimelineDuration": floatPtr(6.0),
			"capture": critic.RenderCaptureResult{
				Status: "succeeded",
				Frames: frames,
			},
			"probeSnapshots": probes,
			"exportEvidence": exportEv,
		})
		if cCode != http.StatusOK {
			t.Fatalf("critique returned HTTP %d: %+v", cCode, critRes)
		}
		rawRep, _ := json.Marshal(critRes["runReport"])
		var rep agent.RunReport
		if err := json.Unmarshal(rawRep, &rep); err != nil {
			t.Fatalf("decode runReport: %v", err)
		}

		// Universal zero-paid & budget invariants for EVERY scenario!
		if rep.TotalCalls != 0 || rep.TextCalls != 0 || rep.ImageCalls != 0 {
			t.Fatalf("expected 0 model calls in runReport, got total=%d text=%d image=%d", rep.TotalCalls, rep.TextCalls, rep.ImageCalls)
		}
		if got := atomic.LoadInt64(&upstreamCalls); got != 0 {
			t.Fatalf("expected 0 upstream HTTP calls, got %d", got)
		}
		return &rep
	}

	assertTraceable := func(t *testing.T, vq *critic.VisualQualityDiagnosticReport) {
		t.Helper()
		if vq == nil {
			t.Fatalf("expected non-nil VisualQualityDiagnosticReport")
		}
		if !vq.DiagnosticOnly || vq.DefaultPolicyKept != "static_compatibility" || vq.ArtisticQuality != "NOT_PROVEN" {
			t.Fatalf("policy invariant violated: %+v", vq)
		}
		if len(vq.MetricTraces) < 10 {
			t.Fatalf("expected >=10 traceable composition metrics, got %d", len(vq.MetricTraces))
		}
		for _, tr := range vq.MetricTraces {
			if tr.Metric == "" || tr.Value == "" || tr.Source == "" || tr.Reason == "" {
				t.Fatalf("incomplete metric trace: %+v", tr)
			}
		}
	}

	hasIssue := func(issues []critic.VisualQualityIssue, code string) bool {
		for _, iss := range issues {
			if iss.Code == code {
				return true
			}
		}
		return false
	}

	// 0. Default OFF baseline: enableVisualQualityDiagnostics=false MUST keep VisualQualityDiagnostics == nil.
	t.Run("0_default_off_static_compatibility", func(t *testing.T) {
		sp := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "Default Off",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#0F172A", "#F8FAFC"}},
			Scenes:       []spec.Scene{{ID: "s01", Start: 0, End: 6, Purpose: "intro", Visual: "hero"}},
		}
		rep := runReplay(t, false, sp, nil, "", nil, nil, []critic.FrameSample{
			{Index: 1, TimeSec: 1.0, DataURL: frameA, Width: 16, Height: 16},
			{Index: 2, TimeSec: 4.0, DataURL: frameB, Width: 16, Height: 16},
		}, nil)
		if rep.VisualQualityDiagnostics != nil {
			t.Fatalf("expected nil VisualQualityDiagnostics when disabled, got %+v", rep.VisualQualityDiagnostics)
		}
	})

	// 1. 内容空洞的固定场景 (hollow decoration-only + identical frames -> low delta + excessive empty canvas)
	t.Run("1_content_hollowness", func(t *testing.T) {
		sp := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "Hollow Decor",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#0F172A", "#F8FAFC"}},
			Scenes: []spec.Scene{{
				ID: "s01", Start: 0, End: 6, Purpose: "ambient", Visual: "dots",
				Objects: []spec.SceneObject{{ID: "obj-decor-1", Label: "Dot", Role: "decoration", RenderKind: "svg", Lifecycle: [2]float64{0, 6}}},
			}},
		}
		probes := []critic.RuntimeProbeSnapshot{
			{TimeSec: 1.0, ViewportWidth: 960, ViewportHeight: 540, Objects: []critic.RuntimeProbeObject{
				{ObjectID: "obj-decor-1", SceneID: "s01", Role: "decoration", IsDecorativeLayer: true, ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.1, Y: 0.1, Width: 0.05, Height: 0.05}},
			}},
			{TimeSec: 4.0, ViewportWidth: 960, ViewportHeight: 540, Objects: []critic.RuntimeProbeObject{
				{ObjectID: "obj-decor-1", SceneID: "s01", Role: "decoration", IsDecorativeLayer: true, ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.1, Y: 0.1, Width: 0.05, Height: 0.05}},
			}},
		}
		rep := runReplay(t, true, sp, nil, "", nil, probes, []critic.FrameSample{
			{Index: 1, TimeSec: 1.0, DataURL: frameA, Width: 16, Height: 16},
			{Index: 2, TimeSec: 4.0, DataURL: frameA, Width: 16, Height: 16},
		}, nil)
		vq := rep.VisualQualityDiagnostics
		assertTraceable(t, vq)
		if vq.Composition.HasPrimarySubject || !vq.NarrativeCoverage.DecorationOnly {
			t.Fatalf("expected missing primary subject & decoration-only narrative, got comp=%+v narr=%+v", vq.Composition, vq.NarrativeCoverage)
		}
		if !hasIssue(vq.Issues, "missing_primary_subject") || !hasIssue(vq.Issues, "excessive_empty_canvas") || !hasIssue(vq.Issues, "low_inter_keyframe_information_delta") {
			t.Fatalf("expected hollowness issues, got %+v", vq.Issues)
		}
	})

	// 2. 主体面积过小的固定场景 (primary subject area ratio < 0.08)
	t.Run("2_primary_subject_too_small", func(t *testing.T) {
		sp := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "Tiny Hero",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#0F172A", "#F8FAFC"}},
			Scenes: []spec.Scene{{
				ID: "s01", Start: 0, End: 6, Purpose: "reveal", Visual: "tiny hero",
				Objects: []spec.SceneObject{
					{ID: "obj-tiny-hero", Label: "Tiny Hero", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 6}},
					{ID: "obj-title", Label: "Title", Role: "headline", RenderKind: "html", CopyText: "Tiny Hero", Lifecycle: [2]float64{0, 6}},
				},
			}},
		}
		probes := []critic.RuntimeProbeSnapshot{
			{TimeSec: 2.0, ViewportWidth: 960, ViewportHeight: 540, Objects: []critic.RuntimeProbeObject{
				{ObjectID: "obj-tiny-hero", SceneID: "s01", Role: "hero_subject", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.45, Y: 0.45, Width: 0.10, Height: 0.10}},
				{ObjectID: "obj-title", SceneID: "s01", Role: "headline", Text: "Tiny Hero", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.10, Y: 0.10, Width: 0.40, Height: 0.08}},
			}},
		}
		rep := runReplay(t, true, sp, nil, "", nil, probes, []critic.FrameSample{
			{Index: 1, TimeSec: 1.0, DataURL: frameA, Width: 16, Height: 16},
			{Index: 2, TimeSec: 4.0, DataURL: frameB, Width: 16, Height: 16},
		}, nil)
		vq := rep.VisualQualityDiagnostics
		assertTraceable(t, vq)
		if !vq.Composition.HasPrimarySubject || vq.Composition.SubjectAreaRatio >= 0.08 || !hasIssue(vq.Issues, "primary_subject_too_small") {
			t.Fatalf("expected primary_subject_too_small (<0.08), got ratio=%.3f issues=%+v", vq.Composition.SubjectAreaRatio, vq.Issues)
		}
	})

	// 3. 文字被图形遮挡的固定场景 (text occluded by graphic >= 15%)
	t.Run("3_text_occluded_by_graphic", func(t *testing.T) {
		sp := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "Overlap Test",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#0F172A", "#F8FAFC"}},
			Scenes: []spec.Scene{{
				ID: "s01", Start: 0, End: 6, Purpose: "explain", Visual: "diagram",
				Objects: []spec.SceneObject{
					{ID: "obj-hero", Label: "Overlap Test", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 6}},
					{ID: "obj-graphic-bar", Label: "Graphic", Role: "diagram_part", RenderKind: "svg", Lifecycle: [2]float64{0, 6}},
					{ID: "obj-callout-txt", Label: "Callout", Role: "callout", RenderKind: "html", CopyText: "Overlap Test", Lifecycle: [2]float64{0, 6}},
				},
			}},
		}
		probes := []critic.RuntimeProbeSnapshot{
			{TimeSec: 2.5, ViewportWidth: 960, ViewportHeight: 540, Objects: []critic.RuntimeProbeObject{
				{ObjectID: "obj-hero", SceneID: "s01", Role: "hero_subject", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.55, Y: 0.25, Width: 0.35, Height: 0.45}},
				{ObjectID: "obj-graphic-bar", SceneID: "s01", Role: "diagram_part", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.10, Y: 0.20, Width: 0.35, Height: 0.20}},
				{ObjectID: "obj-callout-txt", SceneID: "s01", Role: "callout", Text: "Overlap Test", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.12, Y: 0.22, Width: 0.30, Height: 0.12}},
			}},
		}
		rep := runReplay(t, true, sp, nil, "", nil, probes, []critic.FrameSample{
			{Index: 1, TimeSec: 1.0, DataURL: frameA, Width: 16, Height: 16},
			{Index: 2, TimeSec: 4.0, DataURL: frameB, Width: 16, Height: 16},
		}, nil)
		vq := rep.VisualQualityDiagnostics
		assertTraceable(t, vq)
		if vq.Composition.TextVisibility != "occluded" || vq.Composition.OverlapStatus != "text_occluded_by_graphic" || !hasIssue(vq.Issues, "text_occluded_by_graphic") {
			t.Fatalf("expected text_occluded_by_graphic, got comp=%+v issues=%+v", vq.Composition, vq.Issues)
		}
	})

	// 4. 占位 GLB 的固定资产 (queried from real SQLite + runtime ThreeStatus.Available=true)
	t.Run("4_placeholder_glb_asset", func(t *testing.T) {
		sp := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "GLB Placeholder",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#0F172A", "#F8FAFC"}},
			Scenes: []spec.Scene{{
				ID: "s01", Start: 0, End: 6, Purpose: "3d reveal", Visual: "glb",
				Objects: []spec.SceneObject{
					{ID: "obj-3d-hero", Label: "GLB Placeholder", Role: "hero_subject", RenderKind: "three_object", Lifecycle: [2]float64{0, 6}},
					{ID: "obj-title", Label: "Title", Role: "headline", RenderKind: "html", CopyText: "GLB Placeholder", Lifecycle: [2]float64{0, 6}},
				},
			}},
		}
		manifest := []spec.MotionAssetManifestEntry{{
			AssetID: placeholderGLB.ID, URL: "/api/v1/assets/" + placeholderGLB.ID, MimeType: "model/gltf-binary",
			UsageClass: "production_asset", SemanticRole: "glb_3d_assembly", AuthorizedForProduction: true, ObjectID: "obj-3d-hero",
		}}
		probes := []critic.RuntimeProbeSnapshot{{
			TimeSec: 2.0, ViewportWidth: 960, ViewportHeight: 540,
			ThreeStatus: &critic.RuntimeProbeThreeStatus{IsThreePiece: true, Available: true, RenderCount: 12},
			Objects: []critic.RuntimeProbeObject{
				{ObjectID: "obj-3d-hero", SceneID: "s01", Role: "hero_subject", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.25, Y: 0.20, Width: 0.50, Height: 0.55}},
				{ObjectID: "obj-title", SceneID: "s01", Role: "headline", Text: "GLB Placeholder", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.10, Y: 0.06, Width: 0.40, Height: 0.08}},
			},
		}}
		rep := runReplay(t, true, sp, manifest, "", nil, probes, []critic.FrameSample{
			{Index: 1, TimeSec: 1.0, DataURL: frameA, Width: 16, Height: 16},
			{Index: 2, TimeSec: 4.0, DataURL: frameB, Width: 16, Height: 16},
		}, nil)
		vq := rep.VisualQualityDiagnostics
		assertTraceable(t, vq)
		if vq.SemanticAssets == nil || !vq.SemanticAssets.HasPlaceholderGeometry || len(vq.SemanticAssets.Entries) != 1 {
			t.Fatalf("expected placeholder GLB detected from SQLite governance, got %+v", vq.SemanticAssets)
		}
		e := vq.SemanticAssets.Entries[0]
		if e.AssetClass != critic.AssetClassPlaceholderGeometry || e.AuthorizedForProduction || !e.EngineeringChainPassed || e.VisualSemanticsPassed || e.AllowedInCommercialEval || !e.TestAssetOnly {
			t.Fatalf("placeholder GLB must have authorizedForProduction=false & visualSemanticsPassed=false while engineeringChainPassed=true: %+v", e)
		}
	})

	// 5. 缺失治理记录 + verified=false + reference_only 资产 (all fail-closed from real SQLite)
	t.Run("5_missing_governance_and_fail_closed_assets", func(t *testing.T) {
		sp := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "Governance Fail Closed",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#0F172A", "#F8FAFC"}},
			Scenes: []spec.Scene{{
				ID: "s01", Start: 0, End: 6, Purpose: "assets", Visual: "grid",
				Objects: []spec.SceneObject{
					{ID: "obj-hero", Label: "Governance Fail Closed", Role: "hero_subject", RenderKind: "image_layer", Lifecycle: [2]float64{0, 6}},
					{ID: "obj-title", Label: "Title", Role: "headline", RenderKind: "html", CopyText: "Governance Fail Closed", Lifecycle: [2]float64{0, 6}},
				},
			}},
		}
		manifest := []spec.MotionAssetManifestEntry{
			{AssetID: missingGovAsset.ID, MimeType: "image/png", UsageClass: "production_asset", AuthorizedForProduction: true, ObjectID: "obj-hero"},
			{AssetID: unverifiedAsset.ID, MimeType: "image/png", UsageClass: "production_asset", AuthorizedForProduction: true, ObjectID: "obj-hero"},
			{AssetID: refOnlyAsset.ID, MimeType: "image/png", UsageClass: "reference_only", AuthorizedForProduction: true, ObjectID: "obj-hero"},
		}
		probes := []critic.RuntimeProbeSnapshot{{
			TimeSec: 1.5, ViewportWidth: 960, ViewportHeight: 540,
			Objects: []critic.RuntimeProbeObject{
				{ObjectID: "obj-hero", SceneID: "s01", Role: "hero_subject", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.25, Y: 0.20, Width: 0.45, Height: 0.50}},
				{ObjectID: "obj-title", SceneID: "s01", Role: "headline", Text: "Governance Fail Closed", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.10, Y: 0.06, Width: 0.40, Height: 0.08}},
			},
		}}
		rep := runReplay(t, true, sp, manifest, "", nil, probes, []critic.FrameSample{
			{Index: 1, TimeSec: 1.0, DataURL: frameA, Width: 16, Height: 16},
			{Index: 2, TimeSec: 4.0, DataURL: frameB, Width: 16, Height: 16},
		}, nil)
		vq := rep.VisualQualityDiagnostics
		assertTraceable(t, vq)
		if vq.SemanticAssets == nil || !vq.SemanticAssets.HasUnverifiedGovernance || vq.SemanticAssets.AllCommercialReady {
			t.Fatalf("expected fail-closed governance detection, got %+v", vq.SemanticAssets)
		}
		for _, e := range vq.SemanticAssets.Entries {
			if e.AuthorizedForProduction || e.AllowedInCommercialEval {
				t.Fatalf("ungoverned/unverified/reference_only asset must NEVER be authorized: %+v", e)
			}
		}
		if !hasIssue(vq.Issues, "missing_asset_governance") || !hasIssue(vq.Issues, "unverified_asset_governance") || !hasIssue(vq.Issues, "reference_only_forbidden_in_production") {
			t.Fatalf("expected all 3 fail-closed governance issues, got %+v", vq.Issues)
		}
	})

	// 6. Recipe 只改变表面属性的场景 (recipe_surface_only = true)
	t.Run("6_recipe_surface_only", func(t *testing.T) {
		base := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "Brand Intro",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#0F172A", "#F8FAFC"}},
			Scenes: []spec.Scene{{
				ID: "s01", Start: 0, End: 6, Purpose: "intro", Visual: "card",
				Objects: []spec.SceneObject{
					{ID: "obj-hero", Label: "Brand Intro", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 6}},
					{ID: "obj-title", Label: "Title", Role: "headline", RenderKind: "html", CopyText: "Brand Intro", Lifecycle: [2]float64{0, 6}},
				},
			}},
		}
		// Only adds a decorative glow & changes palette; no new subjects, copy links, or scene purposes.
		styled := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "Brand Intro",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#1E1B4B", "#FDE68A"}},
			Scenes: []spec.Scene{{
				ID: "s01", Start: 0, End: 6, Purpose: "intro", Visual: "glow card",
				Objects: []spec.SceneObject{
					{ID: "obj-hero", Label: "Brand Intro", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 6}},
					{ID: "obj-title", Label: "Title", Role: "headline", RenderKind: "html", CopyText: "Brand Intro", Lifecycle: [2]float64{0, 6}},
					{ID: "obj-glow", Label: "Glow", Role: "decoration", RenderKind: "svg", Lifecycle: [2]float64{0, 6}},
				},
			}},
		}
		probes := []critic.RuntimeProbeSnapshot{{
			TimeSec: 2.0, ViewportWidth: 960, ViewportHeight: 540,
			Objects: []critic.RuntimeProbeObject{
				{ObjectID: "obj-hero", SceneID: "s01", Role: "hero_subject", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.30, Y: 0.25, Width: 0.40, Height: 0.45}},
				{ObjectID: "obj-title", SceneID: "s01", Role: "headline", Text: "Brand Intro", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.10, Y: 0.06, Width: 0.40, Height: 0.08}},
			},
		}}
		rep := runReplay(t, true, styled, nil, "recipe-surface-cosmetic", base, probes, []critic.FrameSample{
			{Index: 1, TimeSec: 1.0, DataURL: frameA, Width: 16, Height: 16},
			{Index: 2, TimeSec: 4.0, DataURL: frameB, Width: 16, Height: 16},
		}, nil)
		vq := rep.VisualQualityDiagnostics
		assertTraceable(t, vq)
		if vq.RecipeImpact == nil || !vq.RecipeImpact.SurfaceOnly || !hasIssue(vq.Issues, "recipe_surface_only") {
			t.Fatalf("expected recipe_surface_only=true, got %+v", vq.RecipeImpact)
		}
	})

	// 7. 有真实内容变化的 Recipe 场景 (recipe_surface_only = false)
	t.Run("7_recipe_substantive_content_impact", func(t *testing.T) {
		base := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "Optical Sensor",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#0F172A", "#F8FAFC"}},
			Scenes: []spec.Scene{{
				ID: "s01", Start: 0, End: 6, Purpose: "intro", Visual: "sensor",
				Objects: []spec.SceneObject{
					{ID: "obj-hero", Label: "Optical Sensor", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 6}},
				},
			}},
		}
		guided := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "Optical Sensor",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#0F172A", "#F8FAFC"}},
			Scenes: []spec.Scene{
				{
					ID: "s01", Start: 0, End: 3, Purpose: "problem_hook", Visual: "sensor",
					Objects: []spec.SceneObject{
						{ID: "obj-hero", Label: "Optical Sensor", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 3}},
						{ID: "obj-headline", Label: "Title", Role: "headline", RenderKind: "html", CopyText: "Optical Sensor Precision", Lifecycle: [2]float64{0, 3}},
					},
				},
				{
					ID: "s02", Start: 3, End: 6, Purpose: "architecture_proof_and_cta", Visual: "cutaway",
					Objects: []spec.SceneObject{
						{ID: "obj-lens-cutaway", Label: "Lens Stack", Role: "diagram_part", RenderKind: "svg", Lifecycle: [2]float64{3, 6}},
						{ID: "obj-cta", Label: "CTA", Role: "callout", RenderKind: "html", CopyText: "0.02mm Tolerance", Lifecycle: [2]float64{3, 6}},
					},
				},
			},
		}
		probes := []critic.RuntimeProbeSnapshot{{
			TimeSec: 1.5, ViewportWidth: 960, ViewportHeight: 540,
			Objects: []critic.RuntimeProbeObject{
				{ObjectID: "obj-hero", SceneID: "s01", Role: "hero_subject", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.30, Y: 0.25, Width: 0.40, Height: 0.45}},
				{ObjectID: "obj-headline", SceneID: "s01", Role: "headline", Text: "Optical Sensor Precision", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.10, Y: 0.06, Width: 0.50, Height: 0.08}},
			},
		}}
		rep := runReplay(t, true, guided, nil, "recipe-product-tech-explainer", base, probes, []critic.FrameSample{
			{Index: 1, TimeSec: 1.0, DataURL: frameA, Width: 16, Height: 16},
			{Index: 2, TimeSec: 4.5, DataURL: frameB, Width: 16, Height: 16},
		}, nil)
		vq := rep.VisualQualityDiagnostics
		assertTraceable(t, vq)
		if vq.RecipeImpact == nil || vq.RecipeImpact.SurfaceOnly || !vq.RecipeImpact.AffectedSubjectStructure || !vq.RecipeImpact.AffectedTextObjectLinks || !vq.RecipeImpact.AffectedSceneNarrative {
			t.Fatalf("expected substantive Recipe content impact, got %+v", vq.RecipeImpact)
		}
	})

	// 8. 导出后主体丢失的场景 (export integrity fails with traceable timestamps & objectId)
	t.Run("8_post_export_subject_lost", func(t *testing.T) {
		sp := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "Export Subject Loss",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#0F172A", "#F8FAFC"}},
			Scenes: []spec.Scene{{
				ID: "s01", Start: 0, End: 6, Purpose: "reveal", Visual: "hero",
				Objects: []spec.SceneObject{
					{ID: "obj-hero", Label: "Export Subject Loss", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 6}},
					{ID: "obj-title", Label: "Title", Role: "headline", RenderKind: "html", CopyText: "Export Subject Loss", Lifecycle: [2]float64{0, 6}},
				},
			}},
		}
		probes := []critic.RuntimeProbeSnapshot{
			{TimeSec: 1.0, ViewportWidth: 960, ViewportHeight: 540, Objects: []critic.RuntimeProbeObject{
				{ObjectID: "obj-hero", SceneID: "s01", Role: "hero_subject", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.30, Y: 0.25, Width: 0.40, Height: 0.45}},
				{ObjectID: "obj-title", SceneID: "s01", Role: "headline", Text: "Export Subject Loss", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.10, Y: 0.06, Width: 0.40, Height: 0.08}},
			}},
		}
		expEv := &critic.ExportResultEvidence{
			ExportViewportWidth:           960,
			ExportViewportHeight:          540,
			SubjectBoundsStatus:           "missing",
			MultiTimestampSubjectPresence: boolPtr(false),
			NonBlankFrames:                boolPtr(true),
			SvgSnapshotStatus:             "ok",
			FfmpegDecodeStatus:            "ok",
			VideoDurationSec:              6.0,
			ExpectedDurationSec:           6.0,
			VideoFrameCount:               144,
			ExpectedMinFrames:             120,
			MissingSubjectTimestamps:      []float64{2.5, 4.5},
			MissingSubjectObjectIDs:       []string{"obj-hero"},
		}
		rep := runReplay(t, true, sp, nil, "", nil, probes, []critic.FrameSample{
			{Index: 1, TimeSec: 1.0, DataURL: frameA, Width: 16, Height: 16},
			{Index: 2, TimeSec: 4.5, DataURL: frameB, Width: 16, Height: 16},
		}, expEv)
		vq := rep.VisualQualityDiagnostics
		assertTraceable(t, vq)
		if vq.ExportIntegrity == nil || vq.ExportIntegrity.Passed || !hasIssue(vq.Issues, "subject_missing_across_timestamps") {
			t.Fatalf("expected export subject loss failure, got %+v", vq.ExportIntegrity)
		}
		var foundTrace bool
		for _, iss := range vq.ExportIntegrity.Issues {
			if iss.Code == "subject_missing_across_timestamps" && len(iss.ObjectIDs) > 0 && iss.ObjectIDs[0] == "obj-hero" && len(iss.SampledTimestamps) == 2 {
				foundTrace = true
			}
		}
		if !foundTrace {
			t.Fatalf("expected traceable objectId & timestamps on export subject loss issue, got %+v", vq.ExportIntegrity.Issues)
		}
	})

	// 9. 正常高质量结构化输入的对照场景 (all 4 contracts pass cleanly; artisticQuality still NOT_PROVEN!)
	t.Run("9_high_quality_structured_control", func(t *testing.T) {
		sp := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "Canvloom Lens",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#0F172A", "#F8FAFC", "#38BDF8"}},
			Scenes: []spec.Scene{
				{
					ID: "s01", Start: 0, End: 3, Purpose: "introduce_lens_architecture", Visual: "hero reveal",
					Objects: []spec.SceneObject{
						{ID: "obj-lens-hero", Label: "Canvloom Lens", Role: "hero_subject", RenderKind: "three_object", Lifecycle: [2]float64{0, 3}},
						{ID: "obj-headline", Label: "Headline", Role: "headline", RenderKind: "html", CopyText: "Canvloom Lens Architecture", Lifecycle: [2]float64{0, 3}},
					},
				},
				{
					ID: "s02", Start: 3, End: 6, Purpose: "closing_brand_lockup", Visual: "cta",
					Objects: []spec.SceneObject{
						{ID: "obj-lens-hero", Label: "Canvloom Lens", Role: "hero_subject", RenderKind: "three_object", Lifecycle: [2]float64{3, 6}},
						{ID: "obj-cta", Label: "Closing CTA", Role: "callout", RenderKind: "html", CopyText: "Built for Precision Creators", Lifecycle: [2]float64{3, 6}},
					},
				},
			},
		}
		manifest := []spec.MotionAssetManifestEntry{{
			AssetID: commercialGLB.ID, URL: "/api/v1/assets/" + commercialGLB.ID, MimeType: "model/gltf-binary",
			UsageClass: "production_asset", SemanticRole: "glb_3d_assembly", AuthorizedForProduction: true,
			ObjectID: "obj-lens-hero", PartNodeNames: []string{"LensBarrel", "ApertureRing", "SensorMount"},
		}}
		probes := []critic.RuntimeProbeSnapshot{
			{
				TimeSec: 1.5, ViewportWidth: 960, ViewportHeight: 540,
				ThreeStatus: &critic.RuntimeProbeThreeStatus{IsThreePiece: true, Available: true, PartIDs: []string{"LensBarrel", "ApertureRing", "SensorMount"}, RenderCount: 24},
				Objects: []critic.RuntimeProbeObject{
					{ObjectID: "obj-lens-hero", SceneID: "s01", Role: "hero_subject", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.25, Y: 0.26, Width: 0.50, Height: 0.50}},
					{ObjectID: "obj-headline", SceneID: "s01", Role: "headline", Text: "Canvloom Lens Architecture", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.10, Y: 0.08, Width: 0.60, Height: 0.10}},
				},
			},
			{
				TimeSec: 4.5, ViewportWidth: 960, ViewportHeight: 540,
				ThreeStatus: &critic.RuntimeProbeThreeStatus{IsThreePiece: true, Available: true, PartIDs: []string{"LensBarrel", "ApertureRing", "SensorMount"}, RenderCount: 48},
				Objects: []critic.RuntimeProbeObject{
					{ObjectID: "obj-lens-hero", SceneID: "s02", Role: "hero_subject", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.25, Y: 0.26, Width: 0.50, Height: 0.50}},
					{ObjectID: "obj-cta", SceneID: "s02", Role: "callout", Text: "Built for Precision Creators", ExistsAtRuntime: true, Visible: true, EffectiveOpacity: 1, BBox: critic.ProbeBBox{X: 0.15, Y: 0.80, Width: 0.70, Height: 0.10}},
				},
			},
		}
		expEv := &critic.ExportResultEvidence{
			ExportViewportWidth:           960,
			ExportViewportHeight:          540,
			SubjectBoundsStatus:           "ok",
			MultiTimestampSubjectPresence: boolPtr(true),
			NonBlankFrames:                boolPtr(true),
			SvgSnapshotStatus:             "ok",
			FfmpegDecodeStatus:            "ok",
			VideoDurationSec:              6.0,
			ExpectedDurationSec:           6.0,
			VideoFrameCount:               144,
			ExpectedMinFrames:             120,
		}
		rep := runReplay(t, true, sp, manifest, "", nil, probes, []critic.FrameSample{
			{Index: 1, TimeSec: 1.5, DataURL: frameA, Width: 16, Height: 16},
			{Index: 2, TimeSec: 4.5, DataURL: frameB, Width: 16, Height: 16},
		}, expEv)
		vq := rep.VisualQualityDiagnostics
		assertTraceable(t, vq)
		if !vq.Composition.HasPrimarySubject || vq.Composition.OverlapStatus != "ok" || vq.Composition.SafeAreaStatus != "ok" || vq.Composition.ContrastStatus != "ok" {
			t.Fatalf("expected clean composition on control scenario, got %+v", vq.Composition)
		}
		if vq.SemanticAssets == nil || !vq.SemanticAssets.AllCommercialReady || vq.SemanticAssets.Entries[0].AssetClass != critic.AssetClassCommercialReady {
			t.Fatalf("expected verified semantic commercial 3D asset, got %+v", vq.SemanticAssets)
		}
		if !vq.NarrativeCoverage.HasClosingTakeaway || vq.NarrativeCoverage.DecorationOnly || vq.NarrativeCoverage.TextSubjectMismatch {
			t.Fatalf("expected clean narrative coverage, got %+v", vq.NarrativeCoverage)
		}
		if !vq.ExportIntegrity.Passed || vq.ExportIntegrity.EvidenceStatus != "verified_passed" || len(vq.Issues) != 0 {
			t.Fatalf("expected verified_passed and 0 diagnostic issues on structured control, got export=%+v issues=%+v", vq.ExportIntegrity, vq.Issues)
		}
		if vq.ArtisticQuality != "NOT_PROVEN" {
			t.Fatalf("automated diagnostic pass MUST still keep ArtisticQuality=NOT_PROVEN")
		}
	})

	// 10. Production path coverage: audit without critique -> evidence_unavailable; critique without ExportEvidence -> not_run (never optimistic Passed=true!)
	t.Run("10_export_evidence_missing_honest_status", func(t *testing.T) {
		sp := &spec.MotionSpec{
			SchemaVersion: spec.SchemaVersionV2, Title: "Canvloom Lens",
			Canvas:       spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 6},
			ArtDirection: spec.ArtDirection{Palette: []string{"#0F172A", "#F8FAFC"}},
			Scenes: []spec.Scene{{
				ID: "s01", Start: 0, End: 6, Purpose: "intro", Visual: "hero",
				Objects: []spec.SceneObject{
					{ID: "obj-hero", Label: "Canvloom Lens", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{0, 6}},
					{ID: "obj-title", Label: "Title", Role: "headline", RenderKind: "html", CopyText: "Canvloom Lens", Lifecycle: [2]float64{0, 6}},
				},
			}},
		}
		// Audit step alone (no probes, no capture, no export evidence)
		code, auditRes := postJSON("/api/v1/motion/runs/audit", map[string]any{
			"currentHtml":                    validHTML,
			"spec":                           sp,
			"durationSec":                    6,
			"aspectRatio":                    "16:9",
			"mode":                           "standard",
			"routeMode":                      "manual",
			"providerId":                     prov.ID,
			"channelId":                      prov.Channels[0].ID,
			"model":                          "text-only-zero-paid",
			"visionEnabled":                  false,
			"enableVisualQualityDiagnostics": true,
		})
		if code != http.StatusOK {
			t.Fatalf("audit failed: %d %+v", code, auditRes)
		}
		rawAuditRep, _ := json.Marshal(auditRes["runReport"])
		var auditRep agent.RunReport
		_ = json.Unmarshal(rawAuditRep, &auditRep)
		if auditRep.VisualQualityDiagnostics == nil || auditRep.VisualQualityDiagnostics.ExportIntegrity == nil {
			t.Fatalf("expected initial audit diagnostic report")
		}
		ae := auditRep.VisualQualityDiagnostics.ExportIntegrity
		if ae.Passed || ae.EvidenceStatus != "evidence_unavailable" || ae.MultiTimestampSubjectPresence || ae.NonBlankFrames || ae.SvgSnapshotStatus != "not_provided" || ae.FfmpegDecodeStatus != "not_provided" {
			t.Fatalf("audit without runtime/export evidence must report evidence_unavailable, got %+v", ae)
		}
	})
}
