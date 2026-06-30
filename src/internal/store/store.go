// Package store persists watched folders and the media items discovered within
// them in PostgreSQL.
//
// The database is the single source of truth for the application: the TUI reads
// folders and items exclusively from here. The filesystem is only consulted
// when a folder is added (path validation) or scanned (population), both of
// which write their results back through this package.
//
// Every SQL operation is implemented as a database-side routine (see
// procedures.sql). The Go methods below only invoke those routines; no ad-hoc
// SQL statements are issued against the tables directly.
package store

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	_ "github.com/lib/pq"

	"github.com/slacking-eveywhere/media-storage-handler/internal/logging"
	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
)

//go:embed schema.sql
var schema string

//go:embed procedures.sql
var procedures string

// Store wraps a database handle and the operations used by the application.
type Store struct {
	db *sql.DB
}

// Open establishes a connection pool against the given DSN. It does not create
// the schema; call Init for that.
func Open(dsn string) (*Store, error) {
	logging.Debug("opening connection pool")
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logging.Error("open database: %v", err)
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(time.Hour)
	return &Store{db: db}, nil
}

// Ping verifies that the database is reachable within the context deadline.
func (s *Store) Ping(ctx context.Context) error {
	if err := s.db.PingContext(ctx); err != nil {
		logging.Warn("ping failed: %v", err)
		return err
	}
	return nil
}

// Close releases the underlying connection pool.
func (s *Store) Close() error {
	logging.Debug("closing connection pool")
	return s.db.Close()
}

// Init ensures the schema (tables) and the stored routines (procedures.sql) are
// loaded. It is idempotent and must succeed before the application reads or
// writes any data.
func (s *Store) Init(ctx context.Context) error {
	logging.Debug("applying schema and stored routines")
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		logging.Error("apply schema: %v", err)
		return fmt.Errorf("apply schema: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, procedures); err != nil {
		logging.Error("load stored procedures: %v", err)
		return fmt.Errorf("load stored procedures: %w", err)
	}
	logging.Info("schema and stored routines loaded")
	return nil
}

// Folder mirrors a row of the watched_folders table.
type Folder struct {
	ID       int
	Name     string
	RootPath string
	Type     media.Type
}

// itemPayload is the JSON shape consumed by the msh_replace_items routine.
type itemPayload struct {
	Type    string            `json:"type"`
	Title   string            `json:"title"`
	Path    string            `json:"path"`
	Size    int64             `json:"size"`
	ModTime string            `json:"mod_time,omitempty"`
	Meta    map[string]string `json:"meta"`
}

func toPayload(items []media.Item) []itemPayload {
	out := make([]itemPayload, 0, len(items))
	for _, it := range items {
		p := itemPayload{
			Type:  string(it.Type),
			Title: it.Title,
			Path:  it.Path,
			Size:  it.Size,
			Meta:  it.Meta,
		}
		if p.Meta == nil {
			p.Meta = map[string]string{}
		}
		if !it.ModTime.IsZero() {
			p.ModTime = it.ModTime.Format(time.RFC3339Nano)
		}
		out = append(out, p)
	}
	return out
}

// UpsertFolder inserts or updates a watched folder by its root path and returns
// its identifier.
func (s *Store) UpsertFolder(ctx context.Context, name, rootPath string, t media.Type) (int, error) {
	logging.Debug("msh_upsert_folder name=%q path=%q type=%s", name, rootPath, t)
	var id int
	if err := s.db.QueryRowContext(ctx,
		`SELECT msh_upsert_folder($1, $2, $3)`, name, rootPath, string(t)).Scan(&id); err != nil {
		logging.Error("upsert folder %q: %v", rootPath, err)
		return 0, fmt.Errorf("upsert folder: %w", err)
	}
	return id, nil
}

// Folders returns every watched folder ordered by name.
func (s *Store) Folders(ctx context.Context) ([]Folder, error) {
	logging.Debug("msh_list_folders")
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, root_path, media_type FROM msh_list_folders()`)
	if err != nil {
		logging.Error("list folders: %v", err)
		return nil, fmt.Errorf("list folders: %w", err)
	}
	defer rows.Close()

	var folders []Folder
	for rows.Next() {
		var (
			f       Folder
			typeStr string
		)
		if err := rows.Scan(&f.ID, &f.Name, &f.RootPath, &typeStr); err != nil {
			logging.Error("scan folder: %v", err)
			return nil, fmt.Errorf("scan folder: %w", err)
		}
		f.Type = media.Type(typeStr)
		folders = append(folders, f)
	}
	if err := rows.Err(); err != nil {
		logging.Error("iterate folders: %v", err)
		return nil, err
	}
	logging.Debug("listed %d folders", len(folders))
	return folders, nil
}

// SetFolderType updates the media TYPE of a watched folder.
func (s *Store) SetFolderType(ctx context.Context, folderID int, t media.Type) error {
	logging.Debug("msh_set_folder_type id=%d type=%s", folderID, t)
	if _, err := s.db.ExecContext(ctx,
		`SELECT msh_set_folder_type($1, $2)`, folderID, string(t)); err != nil {
		logging.Error("set folder #%d type: %v", folderID, err)
		return fmt.Errorf("set folder type: %w", err)
	}
	return nil
}

// DeleteFolder removes a watched folder and, by cascade, its items.
func (s *Store) DeleteFolder(ctx context.Context, folderID int) error {
	logging.Debug("msh_delete_folder id=%d", folderID)
	if _, err := s.db.ExecContext(ctx,
		`SELECT msh_delete_folder($1)`, folderID); err != nil {
		logging.Error("delete folder #%d: %v", folderID, err)
		return fmt.Errorf("delete folder: %w", err)
	}
	logging.Info("deleted folder #%d", folderID)
	return nil
}

// SaveItems upserts a folder and replaces its items. It returns the folder
// identifier and the number of items written.
func (s *Store) SaveItems(ctx context.Context, name, rootPath string, t media.Type, items []media.Item) (int, int, error) {
	logging.Debug("save %d items for %q (%s)", len(items), name, t)
	folderID, err := s.UpsertFolder(ctx, name, rootPath, t)
	if err != nil {
		return 0, 0, err
	}
	n, err := s.ReplaceItems(ctx, folderID, items)
	if err != nil {
		return folderID, 0, err
	}
	logging.Info("saved %d items into folder #%d (%s)", n, folderID, name)
	return folderID, n, nil
}

// ReplaceItems atomically replaces all items of a folder with the supplied set,
// so that files removed on disk disappear from the database after a rescan. It
// returns the number of rows written.
func (s *Store) ReplaceItems(ctx context.Context, folderID int, items []media.Item) (int, error) {
	logging.Debug("msh_replace_items folder=%d count=%d", folderID, len(items))
	payload, err := json.Marshal(toPayload(items))
	if err != nil {
		logging.Error("encode items for folder #%d: %v", folderID, err)
		return 0, fmt.Errorf("encode items: %w", err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx,
		`SELECT msh_replace_items($1, $2::jsonb)`, folderID, payload).Scan(&n); err != nil {
		logging.Error("replace items for folder #%d: %v", folderID, err)
		return 0, fmt.Errorf("replace items: %w", err)
	}
	return n, nil
}

// ItemsByFolder returns the stored items belonging to a folder, ordered by title.
func (s *Store) ItemsByFolder(ctx context.Context, folderID int) ([]media.Item, error) {
	logging.Debug("msh_items_by_folder id=%d", folderID)
	rows, err := s.db.QueryContext(ctx,
		`SELECT media_type, title, path, size, mod_time, meta FROM msh_items_by_folder($1)`, folderID)
	if err != nil {
		logging.Error("list folder #%d items: %v", folderID, err)
		return nil, fmt.Errorf("list folder items: %w", err)
	}
	defer rows.Close()
	return scanItems(rows)
}

// ListByType returns every stored item of the given type ordered by title.
func (s *Store) ListByType(ctx context.Context, t media.Type) ([]media.Item, error) {
	logging.Debug("msh_items_by_type type=%s", t)
	rows, err := s.db.QueryContext(ctx,
		`SELECT media_type, title, path, size, mod_time, meta FROM msh_items_by_type($1)`, string(t))
	if err != nil {
		logging.Error("list %s items: %v", t, err)
		return nil, fmt.Errorf("list items: %w", err)
	}
	defer rows.Close()
	return scanItems(rows)
}

// scanItems decodes rows selecting (type, title, path, size, mod_time, meta).
func scanItems(rows *sql.Rows) ([]media.Item, error) {
	var items []media.Item
	for rows.Next() {
		var (
			it       media.Item
			typeStr  string
			metaJSON []byte
		)
		if err := rows.Scan(&typeStr, &it.Title, &it.Path, &it.Size, &it.ModTime, &metaJSON); err != nil {
			logging.Error("scan item: %v", err)
			return nil, fmt.Errorf("scan item: %w", err)
		}
		it.Type = media.Type(typeStr)
		if len(metaJSON) > 0 {
			if err := json.Unmarshal(metaJSON, &it.Meta); err != nil {
				logging.Error("decode item meta: %v", err)
				return nil, fmt.Errorf("decode meta: %w", err)
			}
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		logging.Error("iterate items: %v", err)
		return nil, err
	}
	return items, nil
}
