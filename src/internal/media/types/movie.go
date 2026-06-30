package types

import (
	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
)

// movie treats each top-level subdirectory of the watched folder as one film:
//
//	Title (Year)/Title (Year).ext   (+ optional Title (Year).srt)
//
// Storage keeps every file, but the items pane shows one non-descendable row per
// film, backed by its main video file and enriched with the year and subtitle.
type movie struct{}

func (movie) Type() media.Type { return media.Movie }

func (movie) Label() string { return "Movie" }

func (movie) Meta(path, root string) map[string]string {
	m := map[string]string{}
	if parts := relParts(path, root); len(parts) > 0 {
		if _, year, ok := media.ParseNameYear(parts[0]); ok {
			m["year"] = year
		}
	}
	switch {
	case media.IsVideo(path):
		m["role"] = "video"
		m["container"] = ext(path)
	case media.IsSubtitle(path):
		m["role"] = "subtitle"
	}
	return m
}

func (movie) Nodes(root string, items []media.Item, _ []string) []Node {
	groups := groupByTop(root, items)
	var nodes []Node
	for _, top := range sortedTops(groups) {
		rep := representativeVideo(groups[top])
		if rep == nil {
			continue
		}
		title, year, _ := media.ParseNameYear(top)

		item := *rep
		item.Type = media.Movie
		item.Title = title
		item.Meta = cloneMeta(rep.Meta)
		if year != "" {
			item.Meta["year"] = year
		}
		if sub := firstSubtitle(groups[top]); sub != "" {
			item.Meta["subtitle"] = sub
		}

		nodes = append(nodes, Node{Label: labelWithYear(title, year), Item: &item})
	}
	return nodes
}
