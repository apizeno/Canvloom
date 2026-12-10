package asset

import (
	"context"
	"os"
	"testing"

	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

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

	payload := []byte("\x89PNG\r\n\x1a\nfake-png-content")
	a1, err := svc.SaveFromBytes(ctx, payload, "sample.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("save a1: %v", err)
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
