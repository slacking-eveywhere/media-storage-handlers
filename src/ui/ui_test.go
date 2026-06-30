package ui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
	"github.com/slacking-eveywhere/media-storage-handler/internal/scanner"
)

// memRepo is an in-memory ui.Repo used to drive the TUI without a database. It
// mirrors the production adapter's contract: reads return stored state, while
// AddFolder validates the path on disk and Scan reads the filesystem before
// updating the stored items.
type memRepo struct {
	folders []Folder
	items   map[int][]media.Item
	nextID  int
}

func newMemRepo() *memRepo {
	return &memRepo{items: map[int][]media.Item{}, nextID: 1}
}

func (r *memRepo) Folders(context.Context) ([]Folder, error) {
	out := make([]Folder, len(r.folders))
	copy(out, r.folders)
	return out, nil
}

func (r *memRepo) Items(_ context.Context, folderID int) ([]media.Item, error) {
	return r.items[folderID], nil
}

func (r *memRepo) AddFolder(_ context.Context, name, rootPath string, t media.Type) (Folder, error) {
	if info, err := os.Stat(rootPath); err != nil || !info.IsDir() {
		return Folder{}, os.ErrNotExist
	}
	f := Folder{ID: r.nextID, Name: name, RootPath: rootPath, Type: t}
	r.nextID++
	r.folders = append(r.folders, f)
	return f, nil
}

func (r *memRepo) SetFolderType(_ context.Context, folderID int, t media.Type) error {
	for i := range r.folders {
		if r.folders[i].ID == folderID {
			r.folders[i].Type = t
		}
	}
	return nil
}

func (r *memRepo) DeleteFolder(_ context.Context, folderID int) error {
	for i := range r.folders {
		if r.folders[i].ID == folderID {
			r.folders = append(r.folders[:i], r.folders[i+1:]...)
			break
		}
	}
	delete(r.items, folderID)
	return nil
}

func (r *memRepo) Scan(_ context.Context, f Folder) (int, error) {
	items, err := scanner.Scan(f.RootPath, f.Type)
	if err != nil {
		return 0, err
	}
	r.items[f.ID] = items
	return len(items), nil
}

// SuggestPaths mirrors the production adapter: it lists matching subdirectories
// on disk, the only filesystem read the modal relies on.
func (r *memRepo) SuggestPaths(_ context.Context, prefix string) ([]string, error) {
	dir, partial := prefix, ""
	if prefix == "" {
		dir = "."
	} else if !strings.HasSuffix(prefix, string(os.PathSeparator)) {
		dir, partial = filepath.Dir(prefix), filepath.Base(prefix)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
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

// seededRepo returns a repo whose demo folders are already registered and
// scanned, simulating a database that has been populated by `msh seed`.
func seededRepo(t *testing.T, root string) *memRepo {
	t.Helper()
	r := newMemRepo()
	ctx := context.Background()
	defs := []struct {
		dir, name string
		typ       media.Type
	}{
		{"movies", "Movies", media.Movie},
		{"series", "Series", media.Serie},
		{"music", "Music", media.Music},
		{"documents", "Documents", media.Document},
	}
	for _, d := range defs {
		f, err := r.AddFolder(ctx, d.name, filepath.Join(root, d.dir), d.typ)
		if err != nil {
			t.Fatalf("seed AddFolder %s: %v", d.name, err)
		}
		if _, err := r.Scan(ctx, f); err != nil {
			t.Fatalf("seed Scan %s: %v", d.name, err)
		}
	}
	return r
}

// buildTUIFixture creates a minimal multi-type tree the TUI can browse.
func buildTUIFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := []string{
		"movies/The Matrix (1999)/The Matrix (1999).mkv",
		"movies/Blade Runner (1982)/Blade Runner (1982).mp4",
		"series/Firefly (2002)/S01E01 Serenity.mkv",
		"music/Daft Punk/Discovery/01 - One More Time.mp3",
		"documents/notes.txt",
	}
	for _, f := range files {
		full := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// send drives the model through Update with a key string, mirroring how Bubble
// Tea delivers keystrokes, and returns the updated concrete model.
func send(t *testing.T, m Model, key string) Model {
	t.Helper()
	var msg tea.Msg
	switch key {
	case "down":
		msg = tea.KeyMsg{Type: tea.KeyDown}
	case "up":
		msg = tea.KeyMsg{Type: tea.KeyUp}
	case "tab":
		msg = tea.KeyMsg{Type: tea.KeyTab}
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	}
	updated, _ := m.Update(msg)
	return updated.(Model)
}

func sized(t *testing.T, m Model) Model {
	t.Helper()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 140, Height: 45})
	return updated.(Model)
}

func init() {
	// Force a deterministic color profile so View output is stable in CI.
	lipgloss.SetColorProfile(0)
}

// TestTUIListsMediaFromDB is a technical (not unit) test: it boots the whole
// model against a populated repository (the database stand-in), sizes it, and
// exercises navigation across panes, asserting that the stored media titles
// surface in the rendered views. This is the behaviour invoked by
// `make test-gui` through tests/gui_smoke.sh.
func TestTUIListsMediaFromDB(t *testing.T) {
	root := buildTUIFixture(t)
	m := sized(t, New(seededRepo(t, root)))

	view := m.View()
	for _, want := range []string{"FOLDERS", "ITEMS", "DETAILS", "Movies", "The Matrix", "Blade Runner"} {
		if !strings.Contains(view, want) {
			t.Fatalf("movies view missing %q\n%s", want, view)
		}
	}

	m = send(t, m, "down")
	if !strings.Contains(m.View(), "Firefly") {
		t.Fatalf("series view missing Firefly\n%s", m.View())
	}

	// Music drills artist -> album -> track from the database rows.
	m = send(t, m, "down") // select the Music folder
	m = send(t, m, "tab")  // focus the items pane
	if !strings.Contains(m.View(), "Daft Punk") {
		t.Fatalf("music view missing artist\n%s", m.View())
	}
	m = send(t, m, "enter") // descend into the artist
	if !strings.Contains(m.View(), "Discovery") {
		t.Fatalf("music view missing album\n%s", m.View())
	}
	m = send(t, m, "enter") // descend into the album
	if !strings.Contains(m.View(), "One More Time") {
		t.Fatalf("music view missing track title\n%s", m.View())
	}

	// Documents render as a tree; the root file surfaces directly.
	m = send(t, m, "tab") // items -> details
	m = send(t, m, "tab") // details -> folders
	m = send(t, m, "down")
	if !strings.Contains(m.View(), "notes.txt") {
		t.Fatalf("documents view missing notes.txt\n%s", m.View())
	}
}

// TestTUIEmptyWithoutData asserts that with an empty database the model shows no
// items and prompts the user to scan, rather than reading the filesystem.
func TestTUIEmptyWithoutData(t *testing.T) {
	root := buildTUIFixture(t)
	r := newMemRepo()
	ctx := context.Background()
	// A registered but unscanned folder: the DB has the folder, no items.
	if _, err := r.AddFolder(ctx, "Movies", filepath.Join(root, "movies"), media.Movie); err != nil {
		t.Fatal(err)
	}
	m := sized(t, New(r))

	if strings.Contains(m.View(), "The Matrix") {
		t.Fatalf("model rendered filesystem data without a scan\n%s", m.View())
	}
	if !strings.Contains(m.View(), "Press 's' to scan") {
		t.Fatalf("expected scan prompt for empty folder\n%s", m.View())
	}

	// Pressing 's' scans the folder into the repo; items then appear.
	m = send(t, m, "s")
	if !strings.Contains(m.View(), "The Matrix") {
		t.Fatalf("items not loaded after scan\n%s", m.View())
	}
}

// TestTUIDetailsPane focuses the items pane, selects an item and asserts that
// the details pane renders the parsed metadata pulled from the repository.
func TestTUIDetailsPane(t *testing.T) {
	root := buildTUIFixture(t)
	m := sized(t, New(seededRepo(t, root)))

	m = send(t, m, "tab") // focus items pane
	view := m.View()
	if !strings.Contains(view, "Year") || !strings.Contains(view, "1982") {
		t.Fatalf("details pane missing movie metadata\n%s", view)
	}
}

// TestTUITypeCycle verifies pressing 't' re-types a folder via the repository.
func TestTUITypeCycle(t *testing.T) {
	root := buildTUIFixture(t)
	r := newMemRepo()
	if _, err := r.AddFolder(context.Background(), "Mixed", filepath.Join(root, "documents"), media.Document); err != nil {
		t.Fatal(err)
	}
	m := sized(t, New(r))

	if !strings.Contains(m.View(), "[document]") {
		t.Fatalf("expected document type label\n%s", m.View())
	}
	m = send(t, m, "t")
	if !strings.Contains(m.View(), "[movie]") {
		t.Fatalf("expected type to cycle to movie\n%s", m.View())
	}
}

// typeRunes feeds each rune of s into the model one keystroke at a time.
func typeRunes(t *testing.T, m Model, s string) Model {
	t.Helper()
	for _, r := range s {
		m = send(t, m, string(r))
	}
	return m
}

// TestModalAcceptsLetterL guards against navigation keys swallowing printable
// characters in the text fields: 'l' (and 'h') must reach the inputs.
func TestModalAcceptsLetterL(t *testing.T) {
	m := sized(t, New(newMemRepo()))
	m = send(t, m, "enter") // open the Add Folder modal on the name field

	m = typeRunes(t, m, "hello world")
	if m.modal.NameInput != "hello world" {
		t.Fatalf("name input = %q, want %q (navigation keys swallowed l/h?)", m.modal.NameInput, "hello world")
	}
}

// TestModalPathSuggestions drives the add-folder modal to the path field, types
// a directory prefix and asserts the repository-backed suggestions surface,
// capped at modal.MaxSuggestions.
func TestModalPathSuggestions(t *testing.T) {
	root := t.TempDir()
	for _, sub := range []string{"alpha", "alpine", "beta", "gamma", "delta", "epsilon"} {
		if err := os.MkdirAll(filepath.Join(root, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	m := sized(t, New(newMemRepo()))
	m = send(t, m, "enter") // open modal (name field)
	m = send(t, m, "tab")   // focus the path field
	m = typeRunes(t, m, root+string(os.PathSeparator))

	if len(m.modal.Suggestions) == 0 {
		t.Fatalf("expected path suggestions for %q, got none", root)
	}
	if len(m.modal.Suggestions) > 5 {
		t.Fatalf("suggestions not capped: got %d", len(m.modal.Suggestions))
	}
	var hasAlpha bool
	for _, s := range m.modal.Suggestions {
		if filepath.Base(s) == "alpha" {
			hasAlpha = true
		}
	}
	if !hasAlpha {
		t.Fatalf("suggestions %v missing alpha", m.modal.Suggestions)
	}

	// Narrowing the prefix filters the list to matching directories.
	m = typeRunes(t, m, "alp")
	for _, s := range m.modal.Suggestions {
		if !strings.HasPrefix(filepath.Base(s), "alp") {
			t.Fatalf("suggestion %q does not match prefix alp", s)
		}
	}

	// Selecting a suggestion fills the path input.
	m = send(t, m, "down")
	m = send(t, m, "enter")
	if m.modal.PathInput == "" || !strings.HasPrefix(filepath.Base(m.modal.PathInput), "alp") {
		t.Fatalf("accepting a suggestion did not fill the path: %q", m.modal.PathInput)
	}
}

// TestModalTypeSelection drives the redesigned modal to its right-hand type
// selector, picks a non-default TYPE, and asserts the created folder is stored
// with that TYPE.
func TestModalTypeSelection(t *testing.T) {
	root := t.TempDir()
	r := newMemRepo()
	m := sized(t, New(r))

	m = send(t, m, "enter") // open Add Folder (name field)
	m = typeRunes(t, m, "My Movies")
	m = send(t, m, "tab") // -> path field
	m = typeRunes(t, m, root)
	m = send(t, m, "tab")  // -> type selector
	m = send(t, m, "down") // document -> movie
	if m.modal.SelectedType() != media.Movie {
		t.Fatalf("selected type = %s, want movie", m.modal.SelectedType())
	}

	m = send(t, m, "tab")   // -> buttons (Create focused)
	m = send(t, m, "enter") // activate Create

	folders, _ := r.Folders(context.Background())
	if len(folders) != 1 || folders[0].Type != media.Movie {
		t.Fatalf("created folder = %+v, want one movie folder", folders)
	}
}
