// Package scanner walks a watched folder and records every file it contains as
// a media.Item, so the database holds the complete tree.
//
// Scanning is exhaustive and type-agnostic at the storage level: it recurses the
// whole folder and stores one row per regular file. The only type-specific step
// is per-file enrichment, delegated to the folder's media TYPE handler
// (internal/media/types), which adds attributes such as year, season/episode,
// artist/album/track or author/collection. The items pane later projects a
// type-specific view of these rows; that projection also lives in the types
// package, not here.
//
// Scanning only reads the filesystem; persistence is handled by the store
// package. The traversal is deterministic for a given tree, which keeps the
// package straightforward to test against a fixture directory.
package scanner

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/slacking-eveywhere/media-storage-handler/internal/logging"
	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
	"github.com/slacking-eveywhere/media-storage-handler/internal/media/types"
)

// Scan walks root recursively and returns one media.Item per regular file,
// each enriched with the TYPE handler's per-file metadata and sorted by path.
// A missing or unreadable root is reported as an error; unreadable entries
// deeper in the tree are skipped with a warning.
func Scan(root string, t media.Type) ([]media.Item, error) {
	logging.Debug("scanning %s as %s", root, t)
	if _, err := os.Stat(root); err != nil {
		logging.Warn("scan: root %s: %v", root, err)
		return nil, err
	}

	handler := types.For(t)
	var items []media.Item
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			logging.Warn("scan: walk %s: %v", path, err)
			return nil
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			logging.Warn("scan: stat %s: %v", path, err)
			return nil
		}

		meta := map[string]string{
			"extension": strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), "."),
		}
		for k, v := range handler.Meta(path, root) {
			meta[k] = v
		}

		items = append(items, media.Item{
			Type:    t,
			Title:   d.Name(),
			Path:    path,
			Size:    info.Size(),
			ModTime: info.ModTime(),
			Meta:    meta,
		})
		return nil
	})
	if err != nil {
		logging.Error("scan %s: %v", root, err)
		return nil, err
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Path < items[j].Path })
	logging.Info("scanned %s: %d files", root, len(items))
	return items, nil
}
