package credential

import (
	"context"
	"testing"

	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func TestStoreRoundTrip(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	store, err := NewStore(db, "", "test-master-secret")
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	rawKey := "sk-proj-1234567890abcdef"
	id, hint, err := store.Put(ctx, "", rawKey)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	if hint != "sk-p...cdef" {
		t.Fatalf("unexpected hint: %q", hint)
	}

	got, err := store.Get(ctx, id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != rawKey {
		t.Fatalf("expected %q, got %q", rawKey, got)
	}

	// Different master key must fail decryption.
	otherStore, err := NewStore(db, "", "wrong-master-secret")
	if err != nil {
		t.Fatalf("new other store: %v", err)
	}
	if _, err := otherStore.Get(ctx, id); err == nil {
		t.Fatal("expected decryption failure with wrong master key")
	}
}
