package project

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func TestExportImportRoundTripAndPathTraversalGuard(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	assetSvc := asset.NewService(db, t.TempDir())
	projSvc := NewService(db)

	savedAsset, err := assetSvc.SaveFromBytes(ctx, []byte("\x89PNG\r\n\x1a\npng-data"), "hero.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("save asset: %v", err)
	}

	canvas := json.RawMessage(`{
		"schemaVersion":"0.1",
		"nodes":[{
			"id":"n1",
			"type":"imageGen",
			"position":{"x":0,"y":0},
			"data":{"modality":"image","providerId":"prov_secret","apiKey":"sk-must-not-export","assetId":"` + savedAsset.ID + `","assetUrl":"` + savedAsset.URL + `"}
		}],
		"edges":[],
		"viewport":{"x":0,"y":0,"zoom":1}
	}`)
	proj, err := projSvc.Create(ctx, "Lantern Film", "test", canvas)
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	var buf bytes.Buffer
	if err := projSvc.ExportZip(ctx, proj.ID, assetSvc, &buf); err != nil {
		t.Fatalf("ExportZip: %v", err)
	}
	if strings.Contains(buf.String(), "sk-must-not-export") {
		t.Fatal("exported zip leaked apiKey!")
	}

	imported, err := projSvc.ImportZip(ctx, buf.Bytes(), assetSvc)
	if err != nil {
		t.Fatalf("ImportZip: %v", err)
	}
	if !strings.Contains(imported.Name, "Lantern Film") {
		t.Fatalf("unexpected imported name: %q", imported.Name)
	}
	if strings.Contains(string(imported.Canvas), "prov_secret") {
		t.Fatalf("imported canvas retained providerId binding: %s", string(imported.Canvas))
	}

	// Verify path traversal archive is rejected.
	var badBuf bytes.Buffer
	zw := zip.NewWriter(&badBuf)
	f, _ := zw.Create("../../evil.txt")
	_, _ = f.Write([]byte("pwned"))
	_ = zw.Close()

	if _, err := projSvc.ImportZip(ctx, badBuf.Bytes(), assetSvc); err == nil {
		t.Fatal("expected path-traversal zip to be rejected")
	}
}
