package critic

import (
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

func TestAuditHTMLAssetManifest_P031GLBPartAnchorsAndSecurityBoundaries(t *testing.T) {
	manifest := []spec.MotionAssetManifestEntry{
		{
			AssetID:                 "ast_glb_b01",
			URL:                     "/api/v1/assets/ast_glb_b01/content",
			MimeType:                "model/gltf-binary",
			UsageClass:              "production_asset",
			OriginKind:              "external_3d_glb",
			SemanticRole:            "glb_3d_assembly",
			PartNodeNames:           []string{"part-housing-shell", "part-optical-lens", "part-main-soc", "part-battery-pack"},
			AuthorizedForProduction: true,
		},
		{
			AssetID:                 "ast_img_ok",
			URL:                     "/api/v1/assets/ast_img_ok/content",
			MimeType:                "image/png",
			UsageClass:              "production_asset",
			AuthorizedForProduction: true,
		},
		{
			AssetID:                 "ast_ref_only",
			URL:                     "/api/v1/assets/ast_ref_only/content",
			MimeType:                "image/png",
			UsageClass:              "reference_only",
			AuthorizedForProduction: false,
		},
	}

	// 1. Positive: Authorized GLB bound on 4 declarative Three.js <span> part anchors + <script> loader MUST PASS.
	validGLBHTML := `<!doctype html><html><body>
		<div id="three-stage"></div>
		<span data-cv-obj="part-housing-shell" data-cv-asset-id="ast_glb_b01"></span>
		<span data-cv-obj="part-optical-lens" data-cv-asset-id="ast_glb_b01"></span>
		<span data-cv-obj="part-main-soc" data-cv-asset-id="ast_glb_b01"></span>
		<span data-cv-obj="part-battery-pack" data-cv-asset-id="ast_glb_b01"></span>
		<script>window.CanvloomThree.loadGLBFromDataUrl("/api/v1/assets/ast_glb_b01/content");</script>
	</body></html>`
	rep := AuditHTMLAssetManifest(validGLBHTML, manifest)
	if !rep.Passed || len(rep.Violations) != 0 {
		t.Fatalf("P0-31 positive GLB part anchors expected PASS, got passed=%v violations=%+v", rep.Passed, rep.Violations)
	}
	if len(rep.BoundProductionAssetIDs) != 1 || rep.BoundProductionAssetIDs[0] != "ast_glb_b01" {
		t.Fatalf("expected ast_glb_b01 bound via script loader, got %+v", rep.BoundProductionAssetIDs)
	}

	// 2. Negative: Forged / unauthorized asset ID on <span> MUST STILL FAIL fail-closed.
	forgedRep := AuditHTMLAssetManifest(`<span data-cv-obj="part-housing-shell" data-cv-asset-id="ast_forged_999"></span>`, manifest)
	if forgedRep.Passed || len(forgedRep.Violations) == 0 || forgedRep.Violations[0].Code != "unauthorized_asset_reference" {
		t.Fatalf("expected unauthorized_asset_reference for forged GLB span, got %+v", forgedRep)
	}

	// 3. Negative: reference_only asset on <span> MUST STILL FAIL fail-closed.
	refRep := AuditHTMLAssetManifest(`<span data-cv-obj="part-housing-shell" data-cv-asset-id="ast_ref_only"></span>`, manifest)
	if refRep.Passed || len(refRep.Violations) == 0 || refRep.Violations[0].Code != "reference_only_production_violation" {
		t.Fatalf("expected reference_only_production_violation for reference_only span, got %+v", refRep)
	}

	// 4. Negative: Raster image asset on <span>/<div data-cv-obj> MUST STILL FAIL (P1-1 preserved).
	rasterSpanRep := AuditHTMLAssetManifest(`<span data-cv-obj="obj-hero" data-cv-asset-id="ast_img_ok"></span>`, manifest)
	if rasterSpanRep.Passed || len(rasterSpanRep.Violations) == 0 || rasterSpanRep.Violations[0].Code != "non_image_asset_binding" {
		t.Fatalf("expected non_image_asset_binding for raster asset on span, got %+v", rasterSpanRep)
	}

	// 5. Negative: GLB asset bound on <img> MUST FAIL (GLB is not a raster image).
	glbImgRep := AuditHTMLAssetManifest(`<img data-cv-obj="part-housing-shell" data-cv-asset-id="ast_glb_b01" src="/api/v1/assets/ast_glb_b01/content" />`, manifest)
	if glbImgRep.Passed || len(glbImgRep.Violations) == 0 || glbImgRep.Violations[0].Code != "non_image_asset_binding" {
		t.Fatalf("expected non_image_asset_binding for GLB on <img>, got %+v", glbImgRep)
	}

	// 6. Negative: Plain <span> carrying GLB data-cv-asset-id WITHOUT data-cv-obj MUST FAIL.
	noObjRep := AuditHTMLAssetManifest(`<span data-cv-asset-id="ast_glb_b01"></span>`, manifest)
	if noObjRep.Passed || len(noObjRep.Violations) == 0 || noObjRep.Violations[0].Code != "non_image_asset_binding" {
		t.Fatalf("expected non_image_asset_binding for GLB span without data-cv-obj, got %+v", noObjRep)
	}
}
