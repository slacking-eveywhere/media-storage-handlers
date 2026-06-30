package types

import (
	"path/filepath"
	"sort"
	"strconv"

	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
)

// serie mirrors movie at a coarser grain: each top-level subdirectory is one
// show, whose episode files carry an SxxEyy marker:
//
//	Title (Year)/S01E01 Episode.ext
//
// The items pane shows one non-descendable row per show; its episodes are
// gathered as the backing item's children for the details pane.
type serie struct{}

func (serie) Type() media.Type { return media.Serie }

func (serie) Label() string { return "Serie" }

func (serie) Meta(path, root string) map[string]string {
	m := map[string]string{}
	if parts := relParts(path, root); len(parts) > 0 {
		if _, year, ok := media.ParseNameYear(parts[0]); ok {
			m["year"] = year
		}
	}
	switch {
	case media.IsVideo(path):
		m["role"] = "video"
		if s, e, ok := media.ParseEpisode(filepath.Base(path)); ok {
			m["season"] = strconv.Itoa(s)
			m["episode"] = strconv.Itoa(e)
		}
	case media.IsSubtitle(path):
		m["role"] = "subtitle"
	}
	return m
}

func (serie) Nodes(root string, items []media.Item, _ []string) []Node {
	groups := groupByTop(root, items)
	var nodes []Node
	for _, top := range sortedTops(groups) {
		eps := episodes(groups[top])
		if len(eps) == 0 {
			continue
		}
		title, year, _ := media.ParseNameYear(top)

		meta := map[string]string{"episodes": strconv.Itoa(len(eps))}
		if year != "" {
			meta["year"] = year
		}
		item := media.Item{
			Type:     media.Serie,
			Title:    title,
			Path:     filepath.Join(root, top),
			Meta:     meta,
			Children: eps,
		}
		nodes = append(nodes, Node{Label: labelWithYear(title, year), Item: &item})
	}
	return nodes
}

// episodes returns the video files of a show, relabelled SxxEyy and sorted.
func episodes(items []media.Item) []media.Item {
	var eps []media.Item
	for i := range items {
		if !media.IsVideo(items[i].Path) {
			continue
		}
		s, e, ok := media.ParseEpisode(filepath.Base(items[i].Path))
		if !ok {
			continue
		}
		ep := items[i]
		ep.Title = media.EpisodeLabel(s, e)
		eps = append(eps, ep)
	}
	sort.Slice(eps, func(i, j int) bool { return eps[i].Title < eps[j].Title })
	return eps
}
