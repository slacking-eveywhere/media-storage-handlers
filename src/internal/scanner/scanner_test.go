package scanner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
)

// buildFixture materialises a realistic media tree in a temporary directory.
// It mirrors the layout produced by gen_folder_structure.sh so the scanner is
// exercised against the same shapes used by the live demo.
func buildFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	files := []string{
		// Documents.
		"documents/Invoice 2023.pdf",
		"documents/notes.txt",
		"documents/budget.csv",
		"documents/archive/backup.zip",

		// Movies: Title (Year)/Title (Year).ext (+ optional subtitle).
		"movies/The Matrix (1999)/The Matrix (1999).mkv",
		"movies/The Matrix (1999)/The Matrix (1999).srt",
		"movies/Blade Runner (1982)/Blade Runner (1982).mp4",
		"movies/Spirited Away (2001)/Spirited Away (2001).mkv",

		// Series: Title (Year)/SxxEyy Episode.ext.
		"series/Breaking Bad (2008)/S01E01 Pilot.mkv",
		"series/Breaking Bad (2008)/S01E02 Cat's in the Bag.mkv",
		"series/Breaking Bad (2008)/S01E03 And the Bag's in the River.mkv",
		"series/Firefly (2002)/S01E01 Serenity.mkv",
		"series/Firefly (2002)/S01E02 The Train Job.mkv",

		// Music: Artist/Album/NN - Track.ext (+ cover).
		"music/Pink Floyd/The Dark Side of the Moon/01 - Speak to Me.flac",
		"music/Pink Floyd/The Dark Side of the Moon/02 - Breathe.flac",
		"music/Pink Floyd/The Dark Side of the Moon/cover.jpg",
		"music/Daft Punk/Discovery/01 - One More Time.mp3",
		"music/Daft Punk/Discovery/02 - Aerodynamic.mp3",

		// Ebooks: Author/Book.ext and Collection/Author/Book.ext.
		"ebooks/George Orwell/1984.epub",
		"ebooks/Frank Herbert/Dune.mobi",
		"ebooks/The Sandman/Neil Gaiman/Preludes and Nocturnes.cbz",
	}

	for _, f := range files {
		full := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, []byte("fixture-"+f), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
	return root
}

func titles(items []media.Item) map[string]media.Item {
	m := make(map[string]media.Item, len(items))
	for _, it := range items {
		m[it.Title] = it
	}
	return m
}

func TestScanDocuments(t *testing.T) {
	root := filepath.Join(buildFixture(t), "documents")
	items, err := Scan(root, media.Document)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(items) != 4 {
		t.Fatalf("got %d documents, want 4: %v", len(items), items)
	}
	for _, it := range items {
		if it.Type != media.Document {
			t.Errorf("item %q has type %s, want document", it.Title, it.Type)
		}
		if it.Size == 0 {
			t.Errorf("item %q reported zero size", it.Title)
		}
	}
}

func TestScanMovies(t *testing.T) {
	root := filepath.Join(buildFixture(t), "movies")
	items, err := Scan(root, media.Movie)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("got %d movies, want 3: %v", len(items), items)
	}
	byTitle := titles(items)
	matrix, ok := byTitle["The Matrix"]
	if !ok {
		t.Fatalf("The Matrix not found: %v", items)
	}
	if matrix.Meta["year"] != "1999" {
		t.Errorf("The Matrix year = %q, want 1999", matrix.Meta["year"])
	}
	if matrix.Meta["subtitle"] != "The Matrix (1999).srt" {
		t.Errorf("The Matrix subtitle = %q", matrix.Meta["subtitle"])
	}
	if filepath.Ext(matrix.Path) != ".mkv" {
		t.Errorf("The Matrix path = %q, want a .mkv file", matrix.Path)
	}
}

func TestScanSeries(t *testing.T) {
	root := filepath.Join(buildFixture(t), "series")
	items, err := Scan(root, media.Serie)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d series, want 2: %v", len(items), items)
	}
	byTitle := titles(items)
	bb, ok := byTitle["Breaking Bad"]
	if !ok {
		t.Fatalf("Breaking Bad not found: %v", items)
	}
	if len(bb.Children) != 3 {
		t.Fatalf("Breaking Bad has %d episodes, want 3", len(bb.Children))
	}
	if bb.Children[0].Title != "S01E01" {
		t.Errorf("first episode = %q, want S01E01", bb.Children[0].Title)
	}
	if bb.Meta["year"] != "2008" {
		t.Errorf("Breaking Bad year = %q, want 2008", bb.Meta["year"])
	}
}

func TestScanMusic(t *testing.T) {
	root := filepath.Join(buildFixture(t), "music")
	items, err := Scan(root, media.Music)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(items) != 4 {
		t.Fatalf("got %d tracks, want 4: %v", len(items), items)
	}
	byTitle := titles(items)
	speak, ok := byTitle["Speak to Me"]
	if !ok {
		t.Fatalf("Speak to Me not found: %v", items)
	}
	if speak.Meta["artist"] != "Pink Floyd" || speak.Meta["album"] != "The Dark Side of the Moon" {
		t.Errorf("Speak to Me meta = %v", speak.Meta)
	}
	if speak.Meta["track"] != "1" {
		t.Errorf("Speak to Me track = %q, want 1", speak.Meta["track"])
	}
	if speak.Meta["cover"] != "cover.jpg" {
		t.Errorf("Speak to Me cover = %q, want cover.jpg", speak.Meta["cover"])
	}
}

func TestScanEbooks(t *testing.T) {
	root := filepath.Join(buildFixture(t), "ebooks")
	items, err := Scan(root, media.Ebook)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("got %d ebooks, want 3: %v", len(items), items)
	}
	byTitle := titles(items)
	dune, ok := byTitle["Dune"]
	if !ok {
		t.Fatalf("Dune not found: %v", items)
	}
	if dune.Meta["author"] != "Frank Herbert" || dune.Meta["format"] != "mobi" {
		t.Errorf("Dune meta = %v", dune.Meta)
	}
	sandman, ok := byTitle["Preludes and Nocturnes"]
	if !ok {
		t.Fatalf("Sandman collection entry not found: %v", items)
	}
	if sandman.Meta["collection"] != "The Sandman" || sandman.Meta["author"] != "Neil Gaiman" {
		t.Errorf("Sandman meta = %v", sandman.Meta)
	}
}

func TestScanMissingRoot(t *testing.T) {
	if _, err := Scan(filepath.Join(t.TempDir(), "nope"), media.Movie); err == nil {
		t.Fatal("expected error for missing root")
	}
}
