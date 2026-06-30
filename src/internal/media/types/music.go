package types

import (
	"path/filepath"

	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
)

// music follows an artist/album/NN - track.ext hierarchy with an optional
// cover.jpg per album. Storage keeps every file; the items pane drills down:
//
//	nav []              → artists
//	nav [artist]        → albums
//	nav [artist, album] → tracks (audio leaves, labelled "NN · Title")
type music struct{}

func (music) Type() media.Type { return media.Music }

func (music) Label() string { return "Music" }

func (music) Meta(path, root string) map[string]string {
	m := map[string]string{}
	parts := relParts(path, root)
	if len(parts) >= 3 {
		m["artist"] = parts[0]
		m["album"] = parts[1]
	} else if len(parts) == 2 {
		m["artist"] = parts[0]
	}
	switch {
	case media.IsAudio(path):
		m["role"] = "track"
		if n, title, ok := media.ParseTrack(filepath.Base(path)); ok {
			m["track"] = padNum(n)
			m["track_title"] = title
		}
	case media.IsCover(path):
		m["role"] = "cover"
	}
	return m
}

func (music) Nodes(root string, items []media.Item, nav []string) []Node {
	return dirNodes(root, items, nav, func(it media.Item) (Node, bool) {
		if !media.IsAudio(it.Path) {
			return Node{}, false
		}
		item := it
		label := filepath.Base(item.Path)
		if n, title, ok := media.ParseTrack(filepath.Base(item.Path)); ok {
			label = padNum(n) + " · " + title
		}
		return Node{Label: label, Item: &item}, true
	})
}
