// Package app wires the database (source of truth) and the filesystem scanner
// behind the ui.Repo interface consumed by the TUI.
//
// Reads (Folders, Items) hit PostgreSQL only. Writes that originate from disk
// (AddFolder validation, Scan population) read the filesystem and immediately
// persist their result so that the TUI always renders from the database.
package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/slacking-eveywhere/media-storage-handler/internal/logging"
	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
	"github.com/slacking-eveywhere/media-storage-handler/internal/scanner"
	"github.com/slacking-eveywhere/media-storage-handler/internal/store"
	"github.com/slacking-eveywhere/media-storage-handler/ui"
)

// Repo adapts a *store.Store to the ui.Repo interface.
type Repo struct {
	store *store.Store
}

// NewRepo returns a ui.Repo backed by the given store.
func NewRepo(st *store.Store) *Repo { return &Repo{store: st} }

// Folders reads the watched folders from the database.
func (r *Repo) Folders(ctx context.Context) ([]ui.Folder, error) {
	logging.Debug("reading folders from the database")
	rows, err := r.store.Folders(ctx)
	if err != nil {
		logging.Error("read folders: %v", err)
		return nil, err
	}
	folders := make([]ui.Folder, 0, len(rows))
	for _, f := range rows {
		folders = append(folders, ui.Folder{ID: f.ID, Name: f.Name, RootPath: f.RootPath, Type: f.Type})
	}
	return folders, nil
}

// Items reads the stored items of a folder from the database.
func (r *Repo) Items(ctx context.Context, folderID int) ([]media.Item, error) {
	logging.Debug("reading items of folder #%d", folderID)
	return r.store.ItemsByFolder(ctx, folderID)
}

// AddFolder validates that rootPath is an existing directory before registering
// it. This is the only place, besides Scan, where the filesystem is read.
func (r *Repo) AddFolder(ctx context.Context, name, rootPath string, t media.Type) (ui.Folder, error) {
	logging.Info("add folder %q path=%q type=%s", name, rootPath, t)
	info, err := os.Stat(rootPath)
	if err != nil {
		logging.Warn("add folder: path %q not accessible: %v", rootPath, err)
		return ui.Folder{}, fmt.Errorf("path not accessible: %w", err)
	}
	if !info.IsDir() {
		logging.Warn("add folder: %q is not a directory", rootPath)
		return ui.Folder{}, fmt.Errorf("%s is not a directory", rootPath)
	}
	id, err := r.store.UpsertFolder(ctx, name, rootPath, t)
	if err != nil {
		logging.Error("add folder %q: %v", rootPath, err)
		return ui.Folder{}, err
	}
	return ui.Folder{ID: id, Name: name, RootPath: rootPath, Type: t}, nil
}

// SetFolderType updates a folder's TYPE in the database.
func (r *Repo) SetFolderType(ctx context.Context, folderID int, t media.Type) error {
	logging.Info("set folder #%d type=%s", folderID, t)
	return r.store.SetFolderType(ctx, folderID, t)
}

// DeleteFolder removes a folder and its items from the database.
func (r *Repo) DeleteFolder(ctx context.Context, folderID int) error {
	logging.Info("delete folder #%d", folderID)
	return r.store.DeleteFolder(ctx, folderID)
}

// Scan reads the folder from disk and replaces its stored items, returning the
// number of items persisted.
func (r *Repo) Scan(ctx context.Context, f ui.Folder) (int, error) {
	logging.Info("scan folder #%d %q (%s) at %s", f.ID, f.Name, f.Type, f.RootPath)
	items, err := scanner.Scan(f.RootPath, f.Type)
	if err != nil {
		logging.Error("scan %s: %v", f.RootPath, err)
		return 0, err
	}
	n, err := r.store.ReplaceItems(ctx, f.ID, items)
	if err != nil {
		return 0, err
	}
	logging.Info("scan folder #%d: persisted %d items", f.ID, n)
	return n, nil
}

// SuggestPaths returns up to five directory paths matching prefix, to assist
// path entry in the add-folder modal. When prefix ends with a separator (or is
// empty) it lists that directory's subdirectories; otherwise it completes the
// last path component. Filesystem access here is deliberate and bounded, mirror
// of AddFolder and Scan; an unreadable directory yields no suggestions rather
// than an error.
func (r *Repo) SuggestPaths(_ context.Context, prefix string) ([]string, error) {
	dir, partial := prefix, ""
	if prefix == "" {
		dir = "."
	} else if !strings.HasSuffix(prefix, string(os.PathSeparator)) {
		dir, partial = filepath.Dir(prefix), filepath.Base(prefix)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		logging.Debug("suggest paths: read %s: %v", dir, err)
		return nil, nil
	}

	partial = strings.ToLower(partial)
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if partial != "" && !strings.HasPrefix(strings.ToLower(e.Name()), partial) {
			continue
		}
		out = append(out, filepath.Join(dir, e.Name()))
		if len(out) == 5 {
			break
		}
	}
	return out, nil
}
