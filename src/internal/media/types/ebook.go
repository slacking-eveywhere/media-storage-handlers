package types

import (
	"path/filepath"
	"strings"

	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
)

// ebook stores the author, an optional collection and the format for every book
// file, derived from its position in the tree:
//
//	author/book.ext               → author
//	collection/author/book.ext    → collection + author
//
// Its items pane is a drill-down directory tree, like a document folder, but
// only ebook files surface as leaves so covers and sidecar files stay hidden.
type ebook struct{}

func (ebook) Type() media.Type { return media.Ebook }

func (ebook) Label() string { return "Ebook" }

func (ebook) Meta(path, root string) map[string]string {
	m := map[string]string{"format": ext(path)}
	parts := relParts(path, root)
	switch len(parts) {
	case 2: // author/book.ext
		m["author"] = parts[0]
	case 3: // collection/author/book.ext
		m["collection"] = parts[0]
		m["author"] = parts[1]
	}
	return m
}

func (ebook) Nodes(root string, items []media.Item, nav []string) []Node {
	return dirNodes(root, items, nav, func(it media.Item) (Node, bool) {
		if !media.IsEbook(it.Path) {
			return Node{}, false
		}
		item := it
		label := strings.TrimSuffix(filepath.Base(item.Path), filepath.Ext(item.Path))
		return Node{Label: label, Item: &item}, true
	})
}
