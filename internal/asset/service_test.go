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
