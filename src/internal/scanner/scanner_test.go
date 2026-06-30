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

// byBase indexes scanned items by the base name of their path.
func byBase(items []media.Item) map[string]media.Item {
	m := make(map[string]media.Item, len(items))
	for _, it := range items {
		m[filepath.Base(it.Path)] = it
	}
	return m
}

// TestScanStoresEveryFile asserts the scanner is exhaustive: it records one row
// per regular file, recursively, regardless of TYPE. Storage is the whole tree;
// the type-specific projection happens later (internal/media/types).
func TestScanStoresEveryFile(t *testing.T) {
	cases := []struct {
		dir   string
		typ   media.Type
		count int
	}{
		{"documents", media.Document, 4},
		{"movies", media.Movie, 4},
		{"series", media.Serie, 5},
		{"music", media.Music, 5},
		{"ebooks", media.Ebook, 3},
	}
	root := buildFixture(t)
	for _, c := range cases {
		items, err := Scan(filepath.Join(root, c.dir), c.typ)
		if err != nil {
			t.Fatalf("scan %s: %v", c.dir, err)
		}
		if len(items) != c.count {
			t.Errorf("scan %s: got %d files, want %d", c.dir, len(items), c.count)
		}
		for _, it := range items {
			if it.Type != c.typ {
				t.Errorf("scan %s: %q has type %s, want %s", c.dir, it.Title, it.Type, c.typ)
			}
			if it.Size == 0 {
				t.Errorf("scan %s: %q reported zero size", c.dir, it.Title)
			}
			if it.Meta["extension"] == "" {
				t.Errorf("scan %s: %q missing extension meta", c.dir, it.Title)
			}
		}
	}
}

// TestScanMovieMeta checks the movie handler enriches each file: the video gets
// the year and a video role, the subtitle gets a subtitle role.
func TestScanMovieMeta(t *testing.T) {
	items, err := Scan(filepath.Join(buildFixture(t), "movies"), media.Movie)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	files := byBase(items)
	video := files["The Matrix (1999).mkv"]
	if video.Meta["year"] != "1999" || video.Meta["role"] != "video" || video.Meta["container"] != "mkv" {
		t.Errorf("matrix video meta = %v", video.Meta)
	}
	sub := files["The Matrix (1999).srt"]
	if sub.Meta["role"] != "subtitle" || sub.Meta["year"] != "1999" {
		t.Errorf("matrix subtitle meta = %v", sub.Meta)
	}
}

// TestScanSeriesMeta checks an episode file carries its season and episode.
func TestScanSeriesMeta(t *testing.T) {
	items, err := Scan(filepath.Join(buildFixture(t), "series"), media.Serie)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	ep := byBase(items)["S01E02 Cat's in the Bag.mkv"]
	if ep.Meta["season"] != "1" || ep.Meta["episode"] != "2" || ep.Meta["year"] != "2008" {
		t.Errorf("episode meta = %v", ep.Meta)
	}
}

// TestScanMusicMeta checks a track carries artist, album and track number.
func TestScanMusicMeta(t *testing.T) {
	items, err := Scan(filepath.Join(buildFixture(t), "music"), media.Music)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	track := byBase(items)["01 - Speak to Me.flac"]
	if track.Meta["artist"] != "Pink Floyd" || track.Meta["album"] != "The Dark Side of the Moon" {
		t.Errorf("track meta = %v", track.Meta)
	}
	if track.Meta["track"] != "01" || track.Meta["track_title"] != "Speak to Me" {
		t.Errorf("track number/title meta = %v", track.Meta)
	}
}

// TestScanEbookMeta checks author, format and the optional collection.
func TestScanEbookMeta(t *testing.T) {
	items, err := Scan(filepath.Join(buildFixture(t), "ebooks"), media.Ebook)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	files := byBase(items)
	dune := files["Dune.mobi"]
	if dune.Meta["author"] != "Frank Herbert" || dune.Meta["format"] != "mobi" {
		t.Errorf("dune meta = %v", dune.Meta)
	}
	sandman := files["Preludes and Nocturnes.cbz"]
	if sandman.Meta["collection"] != "The Sandman" || sandman.Meta["author"] != "Neil Gaiman" {
		t.Errorf("sandman meta = %v", sandman.Meta)
	}
}

func TestScanMissingRoot(t *testing.T) {
	if _, err := Scan(filepath.Join(t.TempDir(), "nope"), media.Movie); err == nil {
		t.Fatal("expected error for missing root")
	}
}
