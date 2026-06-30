package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
)

// newTestStore connects to the database named by TEST_DATABASE_URL. The test is
// skipped when the variable is unset so the suite stays green without a running
// PostgreSQL instance. The Makefile's `test-integration` target wires it up.
func newTestStore(t *testing.T) *Store {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping store integration test")
	}
	st, err := Open(dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := st.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if err := st.Init(ctx); err != nil {
		t.Fatalf("init: %v", err)
	}
	return st
}

func TestSaveAndList(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()

	root := "/tmp/store-test-" + time.Now().Format("150405.000000")
	items := []media.Item{
		{
			Type:    media.Movie,
			Title:   "The Matrix",
			Path:    root + "/The Matrix (1999)/The Matrix (1999).mkv",
			Size:    1234,
			ModTime: time.Now().Truncate(time.Second),
			Meta:    map[string]string{"year": "1999", "container": "mkv"},
		},
	}

	folderID, n, err := st.SaveItems(ctx, "Movies", root, media.Movie, items)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if n != 1 || folderID == 0 {
		t.Fatalf("save returned folderID=%d n=%d", folderID, n)
	}
	t.Cleanup(func() { _ = st.DeleteFolder(context.Background(), folderID) })

	// Re-saving must be idempotent (upsert on path).
	if _, _, err := st.SaveItems(ctx, "Movies", root, media.Movie, items); err != nil {
		t.Fatalf("re-save: %v", err)
	}

	got, err := st.ListByType(ctx, media.Movie)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var found *media.Item
	for i := range got {
		if got[i].Path == items[0].Path {
			found = &got[i]
		}
	}
	if found == nil {
		t.Fatalf("saved item not returned by ListByType")
	}
	if found.Meta["year"] != "1999" {
		t.Errorf("year meta = %q, want 1999", found.Meta["year"])
	}
}
