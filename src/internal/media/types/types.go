// Package types holds the per-type media behaviour. Each supported media TYPE
// has its own file (movie.go, serie.go, music.go, ebook.go, document.go) that
// implements a Handler: the scan-time per-file enrichment (Meta) and the
// projection of stored database rows into the items pane (Nodes).
//
// The separation is deliberate. Storage is exhaustive and generic: the scanner
// records every file under a watched folder. Display is type-specific: a movie
// folder shows one row per film, music drills artist → album → track, a document
// tree mirrors the directory structure. All of those rules live here, behind the
// Handler interface, so the scanner and the UI stay free of type switches.
//
// This package imports only internal/media (the generic domain model). It must
// not import the scanner or the ui, which depend on it.
package types

import (
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
)

// Node is one row rendered in the items pane. It is a pure projection of the
// database rows for the selected folder, produced by a Handler.
type Node struct {
	// Label is the text shown in the items pane.
	Label string
	// Segment is the path component pushed onto the navigation stack when the
	// node is descended into. Only meaningful when Container is true.
	Segment string
	// Container reports whether the node can be opened to reveal its children.
	Container bool
	// Item backs the details pane. It is nil for pure containers.
	Item *media.Item
}

// Handler encapsulates the behaviour of one media TYPE: per-file metadata at
// scan time and the projection of stored rows into displayable nodes.
type Handler interface {
	// Type returns the media TYPE this handler serves.
	Type() media.Type
	// Label returns the human label used in the type selector.
	Label() string
	// Meta returns the type-specific attributes for the file at path, derived
	// purely from the path relative to root. It performs no filesystem access.
	Meta(path, root string) map[string]string
	// Nodes projects the stored items of a folder into the rows shown for the
	// directory addressed by nav (the navigation breadcrumb). It is pure.
	Nodes(root string, items []media.Item, nav []string) []Node
}

var registry = map[media.Type]Handler{
	media.Movie:    movie{},
	media.Serie:    serie{},
	media.Music:    music{},
	media.Ebook:    ebook{},
	media.Document: document{},
}

// For returns the Handler for t, falling back to the document handler for
// unknown types.
func For(t media.Type) Handler {
	if h, ok := registry[t]; ok {
		return h
	}
	return document{}
}

// All returns every Handler in the canonical type order.
func All() []Handler {
	ts := media.Types()
	out := make([]Handler, 0, len(ts))
	for _, t := range ts {
		out = append(out, For(t))
	}
	return out
}

// relParts returns the path of it relative to root, split into slash
// components, including the file name as the final element.
func relParts(path, root string) []string {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." {
		rel = filepath.Base(path)
	}
	return strings.Split(filepath.ToSlash(rel), "/")
}

// hasPrefix reports whether parts begins with prefix.
func hasPrefix(parts, prefix []string) bool {
	if len(parts) < len(prefix) {
		return false
	}
	for i := range prefix {
		if parts[i] != prefix[i] {
			return false
		}
	}
	return true
}

// dirNodes lists the immediate entries of the directory addressed by nav within
// items, using each item's path relative to root. Subdirectories become
// container nodes; files are offered to leaf, which decides whether (and how) to
// surface them. Directories come first, both groups sorted by label.
func dirNodes(root string, items []media.Item, nav []string, leaf func(media.Item) (Node, bool)) []Node {
	seen := map[string]bool{}
	var dirs, files []Node
	for i := range items {
		parts := relParts(items[i].Path, root)
		if !hasPrefix(parts, nav) {
			continue
		}
		rest := parts[len(nav):]
		switch {
		case len(rest) == 1:
			if n, ok := leaf(items[i]); ok {
				files = append(files, n)
			}
		case len(rest) > 1:
			d := rest[0]
			if !seen[d] {
				seen[d] = true
				dirs = append(dirs, Node{Label: d, Segment: d, Container: true})
			}
		}
	}
	sort.Slice(dirs, func(i, j int) bool { return dirs[i].Label < dirs[j].Label })
	sort.Slice(files, func(i, j int) bool { return files[i].Label < files[j].Label })
	return append(dirs, files...)
}

// groupByTop groups items by their top-level subdirectory under root. Files
// sitting directly in root are grouped under the empty string.
func groupByTop(root string, items []media.Item) map[string][]media.Item {
	groups := map[string][]media.Item{}
	for i := range items {
		parts := relParts(items[i].Path, root)
		top := ""
		if len(parts) > 1 {
			top = parts[0]
		}
		groups[top] = append(groups[top], items[i])
	}
	return groups
}

// sortedTops returns the non-empty group keys in lexical order.
func sortedTops(groups map[string][]media.Item) []string {
	keys := make([]string, 0, len(groups))
	for k := range groups {
		if k == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// labelWithYear renders "Title (Year)" when a year is present, else "Title".
func labelWithYear(title, year string) string {
	if year == "" {
		return title
	}
	return title + " (" + year + ")"
}

// ext returns the lowercase extension of path without the leading dot.
func ext(path string) string {
	return strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
}

// representativeVideo returns the first video file in items, or the first item
// when none carries a video extension, or nil for an empty group.
func representativeVideo(items []media.Item) *media.Item {
	for i := range items {
		if media.IsVideo(items[i].Path) {
			return &items[i]
		}
	}
	if len(items) > 0 {
		return &items[0]
	}
	return nil
}

// firstSubtitle returns the base name of the first subtitle file in items.
func firstSubtitle(items []media.Item) string {
	for i := range items {
		if media.IsSubtitle(items[i].Path) {
			return filepath.Base(items[i].Path)
		}
	}
	return ""
}

// padNum renders n with a leading zero so numeric labels sort lexically.
func padNum(n int) string {
	s := strconv.Itoa(n)
	if len(s) < 2 {
		return "0" + s
	}
	return s
}

// cloneMeta returns a shallow copy of m, never nil, so projections can enrich a
// representative item without mutating the stored row.
func cloneMeta(m map[string]string) map[string]string {
	out := make(map[string]string, len(m)+2)
	for k, v := range m {
		out[k] = v
	}
	return out
}
