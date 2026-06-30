package types

import (
	"testing"

	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
)

// items builds a media.Item slice from a list of paths, the only field the
// projections rely on.
func items(paths ...string) []media.Item {
	out := make([]media.Item, 0, len(paths))
	for _, p := range paths {
		out = append(out, media.Item{Path: p})
	}
	return out
}

func labels(nodes []Node) []string {
	out := make([]string, len(nodes))
	for i, n := range nodes {
		out[i] = n.Label
	}
	return out
}

func TestRegistryCoversEveryType(t *testing.T) {
	for _, ty := range media.Types() {
		if For(ty).Type() != ty {
			t.Errorf("For(%s).Type() = %s", ty, For(ty).Type())
		}
	}
	if got := len(All()); got != len(media.Types()) {
		t.Errorf("All() returned %d handlers, want %d", got, len(media.Types()))
	}
}

func TestMovieProjection(t *testing.T) {
	root := "/m"
	it := items(
		"/m/The Matrix (1999)/The Matrix (1999).mkv",
		"/m/The Matrix (1999)/The Matrix (1999).srt",
		"/m/Blade Runner (1982)/Blade Runner (1982).mp4",
	)
	nodes := For(media.Movie).Nodes(root, it, nil)
	if got := labels(nodes); len(got) != 2 || got[0] != "Blade Runner (1982)" || got[1] != "The Matrix (1999)" {
		t.Fatalf("movie labels = %v", got)
	}
	matrix := nodes[1]
	if matrix.Container {
		t.Error("movie node must not be a container")
	}
	if matrix.Item == nil || matrix.Item.Meta["year"] != "1999" {
		t.Errorf("matrix item meta = %+v", matrix.Item)
	}
	if matrix.Item.Meta["subtitle"] != "The Matrix (1999).srt" {
		t.Errorf("matrix subtitle = %q", matrix.Item.Meta["subtitle"])
	}
}

func TestSerieProjection(t *testing.T) {
	root := "/s"
	it := items(
		"/s/Firefly (2002)/S01E01 Serenity.mkv",
		"/s/Firefly (2002)/S01E02 The Train Job.mkv",
	)
	nodes := For(media.Serie).Nodes(root, it, nil)
	if len(nodes) != 1 || nodes[0].Label != "Firefly (2002)" {
		t.Fatalf("serie labels = %v", labels(nodes))
	}
	show := nodes[0]
	if show.Container {
		t.Error("serie node must not be a container")
	}
	if show.Item == nil || len(show.Item.Children) != 2 {
		t.Fatalf("serie children = %+v", show.Item)
	}
	if show.Item.Meta["episodes"] != "2" || show.Item.Meta["year"] != "2002" {
		t.Errorf("serie meta = %v", show.Item.Meta)
	}
	if show.Item.Children[0].Title != "S01E01" {
		t.Errorf("first episode = %q", show.Item.Children[0].Title)
	}
}

func TestMusicDrillDown(t *testing.T) {
	root := "/u"
	it := items(
		"/u/Daft Punk/Discovery/01 - One More Time.mp3",
		"/u/Daft Punk/Discovery/02 - Aerodynamic.mp3",
		"/u/Pink Floyd/Dark Side/01 - Speak to Me.flac",
		"/u/Pink Floyd/Dark Side/cover.jpg",
	)
	h := For(media.Music)

	artists := h.Nodes(root, it, nil)
	if got := labels(artists); len(got) != 2 || got[0] != "Daft Punk" || got[1] != "Pink Floyd" {
		t.Fatalf("artists = %v", got)
	}
	if !artists[0].Container {
		t.Error("artist node must be a container")
	}

	albums := h.Nodes(root, it, []string{"Daft Punk"})
	if got := labels(albums); len(got) != 1 || got[0] != "Discovery" {
		t.Fatalf("albums = %v", got)
	}

	tracks := h.Nodes(root, it, []string{"Daft Punk", "Discovery"})
	if got := labels(tracks); len(got) != 2 || got[0] != "01 · One More Time" || got[1] != "02 · Aerodynamic" {
		t.Fatalf("tracks = %v", got)
	}
	if tracks[0].Container || tracks[0].Item == nil {
		t.Error("track node must be a non-container leaf with an item")
	}
}

func TestDocumentTree(t *testing.T) {
	root := "/d"
	it := items(
		"/d/notes.txt",
		"/d/budget.csv",
		"/d/archive/backup.zip",
	)
	nodes := For(media.Document).Nodes(root, it, nil)
	// archive (container) sorts before the files.
	if got := labels(nodes); len(got) != 3 || got[0] != "archive" || !nodes[0].Container {
		t.Fatalf("document root = %v", got)
	}

	inside := For(media.Document).Nodes(root, it, []string{"archive"})
	if got := labels(inside); len(got) != 1 || got[0] != "backup.zip" {
		t.Fatalf("archive contents = %v", got)
	}
}

func TestEbookTreeAndMeta(t *testing.T) {
	root := "/e"
	it := items(
		"/e/Frank Herbert/Dune.mobi",
		"/e/The Sandman/Neil Gaiman/Preludes.cbz",
	)
	h := For(media.Ebook)

	roots := h.Nodes(root, it, nil)
	if got := labels(roots); len(got) != 2 || got[0] != "Frank Herbert" || got[1] != "The Sandman" {
		t.Fatalf("ebook roots = %v", got)
	}

	authorBooks := h.Nodes(root, it, []string{"Frank Herbert"})
	if got := labels(authorBooks); len(got) != 1 || got[0] != "Dune" {
		t.Fatalf("author books = %v", got)
	}

	meta := h.Meta("/e/The Sandman/Neil Gaiman/Preludes.cbz", root)
	if meta["collection"] != "The Sandman" || meta["author"] != "Neil Gaiman" || meta["format"] != "cbz" {
		t.Errorf("ebook meta = %v", meta)
	}
}
