package types

import (
	"path/filepath"

	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
)

// document is the default handler. A document folder carries no domain metadata
// beyond posix attributes, and its items pane mirrors the directory tree: the
// user drills into subfolders, every file is a leaf.
type document struct{}

func (document) Type() media.Type { return media.Document }

func (document) Label() string { return "Document" }

// Meta adds nothing type-specific; the scanner already records the extension.
func (document) Meta(string, string) map[string]string { return nil }

// Nodes renders the directory addressed by nav as a tree level: subdirectories
// are containers, files are leaves labelled by their base name.
func (document) Nodes(root string, items []media.Item, nav []string) []Node {
	return dirNodes(root, items, nav, func(it media.Item) (Node, bool) {
		item := it
		return Node{Label: filepath.Base(item.Path), Item: &item}, true
	})
}
