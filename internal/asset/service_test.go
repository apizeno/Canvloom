package asset

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func makeTestPNG(t *testing.T, w, h int, c color.Color) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode test png: %v", err)
	}
	return buf.Bytes()
}

func TestAssetSaveDeduplicateAndDelete(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	dir := t.TempDir()
	svc := NewService(db, dir)

	payload := makeTestPNG(t, 16, 12, color.NRGBA{R: 32, G: 120, B: 220, A: 255})
	a1, err := svc.SaveFromBytes(ctx, payload, "sample.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("save a1: %v", err)
	}
	if a1.Width != 16 || a1.Height != 12 {
		t.Fatalf("expected 16x12 dimensions, got %dx%d", a1.Width, a1.Height)
	}
	a2, err := svc.SaveFromBytes(ctx, payload, "copy.png", "image/png", "generated")
	if err != nil {
		t.Fatalf("save a2: %v", err)
	}
	if a1.StoragePath != a2.StoragePath {
		t.Fatalf("expected deduplicated storage path, got %q vs %q", a1.StoragePath, a2.StoragePath)
	}

	path, err := svc.FilePath(a1)
	if err != nil {
		t.Fatalf("file path: %v", err)
	}

	// Deleting a1 must NOT delete physical file while a2 still references it.
	if err := svc.Delete(ctx, a1.ID); err != nil {
		t.Fatalf("delete a1: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected physical file to remain while a2 exists: %v", err)
	}

	// Deleting a2 removes the last reference and cleans up the physical file.
	if err := svc.Delete(ctx, a2.ID); err != nil {
		t.Fatalf("delete a2: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected physical file to be removed after last reference deleted")
	}
}

func TestQ7M1ImageValidationAndNonRasterCompatibility(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}
	svc := NewService(db, t.TempDir())

	// 1. Solid color & transparent background PNGs are valid visual assets (must NOT be rejected).
	transparentPNG := makeTestPNG(t, 8, 8, color.NRGBA{R: 0, G: 0, B: 0, A: 0})
	aTrans, err := svc.SaveFromBytes(ctx, transparentPNG, "transparent.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("expected transparent PNG to be allowed, got: %v", err)
	}
	if !aTrans.HasAlpha || aTrans.Width != 8 || aTrans.Height != 8 {
		t.Fatalf("expected hasAlpha=true 8x8, got hasAlpha=%v %dx%d", aTrans.HasAlpha, aTrans.Width, aTrans.Height)
	}

	// 2. Corrupted/truncated PNG must be rejected.
	if _, err := svc.SaveFromBytes(ctx, []byte("\x89PNG\r\n\x1a\nfake-png-content"), "bad.png", "image/png", "upload"); !errors.Is(err, ErrInvalidImage) {
		t.Fatalf("expected ErrInvalidImage for corrupted PNG, got: %v", err)
	}

	// 3. HTML masquerading as image/png must be rejected.
	if _, err := svc.SaveFromBytes(ctx, []byte("<html><script>alert(1)</script></html>"), "xss.png", "image/png", "upload"); !errors.Is(err, ErrInvalidImage) {
		t.Fatalf("expected ErrInvalidImage for HTML masquerading as PNG, got: %v", err)
	}

	// 4. Non-raster audio/video assets must continue working without regression.
	mp3Fake := []byte("ID3\x03\x00\x00\x00\x00\x00\x10test-audio-bytes")
	if _, err := svc.SaveFromBytes(ctx, mp3Fake, "narration.mp3", "audio/mpeg", "generated"); err != nil {
		t.Fatalf("expected audio/mpeg asset to be saved cleanly, got: %v", err)
	}
}

func TestQ7M1SSRFProtectionAndProviderSameOriginAllowance(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}
	svc := NewService(db, t.TempDir())

	validPNG := makeTestPNG(t, 4, 4, color.NRGBA{R: 255, G: 80, B: 40, A: 255})
	localSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/img.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(validPNG)
		case "/redirect-meta":
			http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer localSrv.Close()

	// 1. Untrusted SaveFromURL must block loopback 127.0.0.1.
	if _, err := svc.SaveFromURL(ctx, localSrv.URL+"/img.png", ".png", "import"); !errors.Is(err, protocol.ErrBlockedOutboundTarget) {
		t.Fatalf("expected SSRF block for untrusted loopback URL, got: %v", err)
	}

	// 2. Cloud metadata IP must ALWAYS be blocked even with providerBaseURL.
	if _, err := svc.SaveFromURLForProvider(ctx, "http://169.254.169.254/latest/meta-data/", "http://169.254.169.254", ".png", "generated", nil); !errors.Is(err, protocol.ErrBlockedOutboundTarget) {
		t.Fatalf("expected SSRF block for metadata IP, got: %v", err)
	}

	// 3. Same-origin local BYOK/mock provider URL is allowed.
	a, err := svc.SaveFromURLForProvider(ctx, localSrv.URL+"/img.png", localSrv.URL+"/v1", ".png", "generated", nil)
	if err != nil {
		t.Fatalf("expected same-origin local provider URL to succeed, got: %v", err)
	}
	if a.Width != 4 || a.Height != 4 {
		t.Fatalf("expected 4x4 image, got %dx%d", a.Width, a.Height)
	}

	// 4. Redirect from local provider to metadata IP must be blocked on redirect hop.
	if _, err := svc.SaveFromURLForProvider(ctx, localSrv.URL+"/redirect-meta", localSrv.URL+"/v1", ".png", "generated", nil); !errors.Is(err, protocol.ErrBlockedOutboundTarget) {
		t.Fatalf("expected redirect to metadata IP to be blocked, got: %v", err)
	}

	// 5. P0-01: Redirect from authorized local provider A to a DIFFERENT unauthorized local service B MUST be blocked.
	unauthSrvHit := false
	unauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		unauthSrvHit = true
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(validPNG)
	}))
	defer unauthSrv.Close()

	providerA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect-to-b":
			http.Redirect(w, r, unauthSrv.URL+"/secret.png", http.StatusFound)
		case "/redirect-same-origin":
			http.Redirect(w, r, "/final.png", http.StatusFound)
		case "/final.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(validPNG)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer providerA.Close()

	if _, err := svc.SaveFromURLForProvider(ctx, providerA.URL+"/redirect-to-b", providerA.URL, ".png", "generated", map[string]string{"Authorization": "Bearer secret"}); !errors.Is(err, protocol.ErrBlockedOutboundTarget) {
		t.Fatalf("P0-01: expected redirect from local provider A to unauthorized local service B to be blocked, got: %v", err)
	}
	if unauthSrvHit {
		t.Fatalf("P0-01: unauthorized local service B must NEVER be contacted via redirect")
	}

	// Same-origin redirect A -> A remains permitted.
	aSame, err := svc.SaveFromURLForProvider(ctx, providerA.URL+"/redirect-same-origin", providerA.URL, ".png", "generated", nil)
	if err != nil || aSame.Width != 4 {
		t.Fatalf("expected same-origin redirect on local provider A to succeed, got a=%+v err=%v", aSame, err)
	}

	// 6. P1-06: Same host & port with DIFFERENT scheme (http allowed -> https requested) MUST be blocked at URL & dial layers.
	httpsSameHostPort := "https://" + providerA.Listener.Addr().String() + "/final.png"
	if _, err := svc.SaveFromURLForProvider(ctx, httpsSameHostPort, providerA.URL, ".png", "generated", nil); !errors.Is(err, protocol.ErrBlockedOutboundTarget) {
		t.Fatalf("P1-06: expected scheme mismatch (http allowed vs https requested on same host:port) to be blocked, got: %v", err)
	}

	// 7. P1-06: Domain 'localhost' resolving to loopback MUST be blocked when untrusted.
	if _, err := svc.SaveFromURL(ctx, "http://localhost:8080/secret.png", ".png", "import"); !errors.Is(err, protocol.ErrBlockedOutboundTarget) {
		t.Fatalf("P1-06: expected untrusted localhost domain to be blocked, got: %v", err)
	}
}

func TestQ7P02FailClosedGovernanceAndConcurrentSaveDelete(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}
	dir := t.TempDir()
	svc := NewService(db, dir)

	pngBytes := makeTestPNG(t, 12, 12, color.NRGBA{R: 50, G: 150, B: 200, A: 255})

	// 1. Fail-closed on bad project_id FK in refOverride: transaction rolls back and orphan file is cleaned up.
	_, err = svc.SaveWithGovernanceAndRef(
		ctx,
		pngBytes,
		"fail.png",
		"image/png",
		"motion_q7_generated",
		&AssetGovernance{OriginKind: OriginAIGenerated, UsageClass: UsageProductionAsset, Verified: true},
		&AssetRef{ProjectID: "nonexistent_project_fk", RefType: "project_node", OwnerID: "nonexistent_project_fk"},
		true,
	)
	if err == nil {
		t.Fatalf("expected fail-closed error when asset_refs insert fails")
	}
	items, _ := svc.List(ctx, 10)
	if len(items) != 0 {
		t.Fatalf("expected 0 persisted assets after fail-closed rollback, got %d", len(items))
	}

	// 2. Non-raster / SVG rejected when requireMotionRaster=true.
	if _, err := svc.SaveWithGovernanceAndRef(ctx, []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), "bad.svg", "image/svg+xml", "generated", nil, nil, true); err == nil {
		t.Fatalf("expected SVG to be rejected when requireMotionRaster=true")
	}

	// 3. P1-8: Concurrent save & delete on shared physical content-addressed file must not corrupt active copy.
	aKeep, err := svc.SaveFromBytes(ctx, pngBytes, "keep.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("save keep: %v", err)
	}
	errCh := make(chan error, 8)
	for i := 0; i < 8; i++ {
		go func() {
			dup, sErr := svc.SaveFromBytes(ctx, pngBytes, "dup.png", "image/png", "upload")
			if sErr != nil {
				errCh <- sErr
				return
			}
			errCh <- svc.Delete(ctx, dup.ID)
		}()
	}
	for i := 0; i < 8; i++ {
		if cErr := <-errCh; cErr != nil {
			t.Fatalf("concurrent save/delete error: %v", cErr)
		}
	}
	keepPath, err := svc.FilePath(aKeep)
	if err != nil {
		t.Fatalf("keep path: %v", err)
	}
	if _, err := os.Stat(keepPath); err != nil {
		t.Fatalf("expected shared physical file to remain intact for active asset aKeep: %v", err)
	}
}

func TestQ7M1TransactionalReferenceProtection(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}
	svc := NewService(db, t.TempDir())

	a, err := svc.SaveFromBytes(ctx, makeTestPNG(t, 10, 10, color.NRGBA{R: 10, G: 20, B: 30, A: 255}), "hero.png", "image/png", "motion_q7_generated")
	if err != nil {
		t.Fatalf("save asset: %v", err)
	}

	// Pin asset to a motion run via extended asset_refs (no project_id required).
	if _, err := svc.AddRef(ctx, AssetRef{
		AssetID:    a.ID,
		RefType:    "motion_run",
		OwnerID:    "mrun_test_001",
		UsageClass: UsageProductionAsset,
	}); err != nil {
		t.Fatalf("add ref: %v", err)
	}

	// Deleting actively referenced asset MUST fail with ErrAssetInUse (no force bypass).
	if err := svc.Delete(ctx, a.ID); !errors.Is(err, ErrAssetInUse) {
		t.Fatalf("expected ErrAssetInUse when deleting referenced asset, got: %v", err)
	}

	// After removing owner ref, deletion succeeds cleanly.
	if err := svc.RemoveRefsByOwner(ctx, "motion_run", "mrun_test_001"); err != nil {
		t.Fatalf("remove refs: %v", err)
	}
	if err := svc.Delete(ctx, a.ID); err != nil {
		t.Fatalf("expected delete to succeed after removing refs, got: %v", err)
	}
}
