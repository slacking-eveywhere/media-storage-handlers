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
	rows, err := r.store.Folders(ctx)
	if err != nil {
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
	return r.store.ItemsByFolder(ctx, folderID)
}

// AddFolder validates that rootPath is an existing directory before registering
// it. This is the only place, besides Scan, where the filesystem is read.
func (r *Repo) AddFolder(ctx context.Context, name, rootPath string, t media.Type) (ui.Folder, error) {
	info, err := os.Stat(rootPath)
	if err != nil {
		return ui.Folder{}, fmt.Errorf("path not accessible: %w", err)
	}
	if !info.IsDir() {
		return ui.Folder{}, fmt.Errorf("%s is not a directory", rootPath)
	}
	id, err := r.store.UpsertFolder(ctx, name, rootPath, t)
	if err != nil {
		return ui.Folder{}, err
	}
	return ui.Folder{ID: id, Name: name, RootPath: rootPath, Type: t}, nil
}

// SetFolderType updates a folder's TYPE in the database.
func (r *Repo) SetFolderType(ctx context.Context, folderID int, t media.Type) error {
	return r.store.SetFolderType(ctx, folderID, t)
}

// DeleteFolder removes a folder and its items from the database.
func (r *Repo) DeleteFolder(ctx context.Context, folderID int) error {
	return r.store.DeleteFolder(ctx, folderID)
}

// Scan reads the folder from disk and replaces its stored items, returning the
// number of items persisted.
func (r *Repo) Scan(ctx context.Context, f ui.Folder) (int, error) {
	items, err := scanner.Scan(f.RootPath, f.Type)
	if err != nil {
		return 0, err
	}
	n, err := r.store.ReplaceItems(ctx, f.ID, items)
	if err != nil {
		return 0, err
	}
	return n, nil
}
