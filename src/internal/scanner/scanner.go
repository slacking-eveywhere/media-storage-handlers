// Package scanner walks a watched folder and turns its contents into typed
// media items according to the rules described in SPECS.md.
//
// Scanning only reads the filesystem; persistence is handled by the store
// package. Every exported function is deterministic for a given tree, which
// keeps the package straightforward to test against a fixture directory.
package scanner

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/slacking-eveywhere/media-storage-handler/internal/logging"
	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
)

// Scan dispatches to the appropriate traversal strategy for the given type and
// returns the discovered items sorted by title.
func Scan(root string, t media.Type) ([]media.Item, error) {
	logging.Debug("scanning %s as %s", root, t)
	var (
		items []media.Item
		err   error
	)
	switch t {
	case media.Movie:
		items, err = scanMovies(root)
	case media.Serie:
		items, err = scanSeries(root)
	case media.Music:
		items, err = scanMusic(root)
	case media.Ebook:
		items, err = scanEbooks(root)
	default:
		items, err = scanDocuments(root)
	}
	if err != nil {
		logging.Error("scan %s: %v", root, err)
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Title < items[j].Title })
	logging.Debug("scanned %s: %d items", root, len(items))
	return items, nil
}

// readDir returns the directory entries of path, or an error when it cannot be
// read. Missing roots are reported so callers can surface the problem.
func readDir(path string) ([]os.DirEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		logging.Warn("read directory %s: %v", path, err)
		return nil, err
	}
	return entries, nil
}

// scanMovies expects each direct child of root to be a "Title (Year)" folder
// holding one main video file plus an optional subtitle.
func scanMovies(root string) ([]media.Item, error) {
	entries, err := readDir(root)
	if err != nil {
		return nil, err
	}

	var items []media.Item
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		title, year, _ := media.ParseNameYear(entry.Name())

		video, sub := mainVideo(dir)
		if video == "" {
			logging.Warn("movie folder %s has no video file; skipping", dir)
			continue
		}
		stat, err := os.Stat(video)
		if err != nil {
			continue
		}

		m := map[string]string{}
		if year != "" {
			m["year"] = year
		}
		if sub != "" {
			m["subtitle"] = filepath.Base(sub)
		}
		m["container"] = strings.TrimPrefix(filepath.Ext(video), ".")

		items = append(items, media.Item{
			Type:    media.Movie,
			Title:   title,
			Path:    video,
			Size:    stat.Size(),
			ModTime: stat.ModTime(),
			Meta:    m,
		})
	}
	return items, nil
}

// mainVideo returns the first video file found in a movie folder together with
// a matching subtitle when one exists.
func mainVideo(dir string) (video, subtitle string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", ""
	}
	for _, e := range entries {
		if e.IsDir() {
			// Disc structures such as BDMV are represented by their folder.
			if e.Name() == "BDMV" && video == "" {
				video = filepath.Join(dir, e.Name())
			}
			continue
		}
		name := e.Name()
		if media.IsVideo(name) && video == "" {
			video = filepath.Join(dir, name)
		}
		if media.IsSubtitle(name) && subtitle == "" {
			subtitle = filepath.Join(dir, name)
		}
	}
	return video, subtitle
}

// scanSeries expects each direct child of root to be a "Title (Year)" folder
// holding episode files named with an SxxEyy marker.
func scanSeries(root string) ([]media.Item, error) {
	entries, err := readDir(root)
	if err != nil {
		return nil, err
	}

	var items []media.Item
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		title, year, _ := media.ParseNameYear(entry.Name())

		episodes := scanEpisodes(dir)
		if len(episodes) == 0 {
			continue
		}

		m := map[string]string{"episodes": itoa(len(episodes))}
		if year != "" {
			m["year"] = year
		}
		items = append(items, media.Item{
			Type:     media.Serie,
			Title:    title,
			Path:     dir,
			Meta:     m,
			Children: episodes,
		})
	}
	return items, nil
}

// scanEpisodes collects the episode files of a serie folder, walking nested
// season directories as well as flat layouts.
func scanEpisodes(dir string) []media.Item {
	var episodes []media.Item
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if !media.IsVideo(d.Name()) {
			return nil
		}
		season, episode, ok := media.ParseEpisode(d.Name())
		if !ok {
			return nil
		}
		stat, err := d.Info()
		if err != nil {
			return nil
		}
		episodes = append(episodes, media.Item{
			Type:    media.Serie,
			Title:   media.EpisodeLabel(season, episode),
			Path:    path,
			Size:    stat.Size(),
			ModTime: stat.ModTime(),
			Meta: map[string]string{
				"season":  itoa(season),
				"episode": itoa(episode),
			},
		})
		return nil
	})
	sort.Slice(episodes, func(i, j int) bool { return episodes[i].Title < episodes[j].Title })
	return episodes
}

// scanMusic expects an artist/album/NN - track.ext hierarchy and emits one item
// per track carrying its artist and album in metadata.
func scanMusic(root string) ([]media.Item, error) {
	artists, err := readDir(root)
	if err != nil {
		return nil, err
	}

	var items []media.Item
	for _, artist := range artists {
		if !artist.IsDir() {
			continue
		}
		artistDir := filepath.Join(root, artist.Name())
		albums, err := os.ReadDir(artistDir)
		if err != nil {
			continue
		}
		for _, album := range albums {
			if !album.IsDir() {
				continue
			}
			albumDir := filepath.Join(artistDir, album.Name())
			tracks, err := os.ReadDir(albumDir)
			if err != nil {
				continue
			}
			cover := ""
			for _, tr := range tracks {
				if !tr.IsDir() && media.IsCover(tr.Name()) {
					cover = filepath.Join(albumDir, tr.Name())
				}
			}
			for _, tr := range tracks {
				if tr.IsDir() || !media.IsAudio(tr.Name()) {
					continue
				}
				path := filepath.Join(albumDir, tr.Name())
				stat, err := tr.Info()
				if err != nil {
					continue
				}
				number, title, _ := media.ParseTrack(tr.Name())
				m := map[string]string{
					"artist": artist.Name(),
					"album":  album.Name(),
					"track":  itoa(number),
				}
				if cover != "" {
					m["cover"] = filepath.Base(cover)
				}
				items = append(items, media.Item{
					Type:    media.Music,
					Title:   title,
					Path:    path,
					Size:    stat.Size(),
					ModTime: stat.ModTime(),
					Meta:    m,
				})
			}
		}
	}
	return items, nil
}

// scanEbooks walks the tree and emits an item for every ebook file, recording
// the author (parent folder) and an optional collection (grandparent folder).
func scanEbooks(root string) ([]media.Item, error) {
	if _, err := readDir(root); err != nil {
		return nil, err
	}

	var items []media.Item
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !media.IsEbook(d.Name()) {
			return nil
		}
		stat, err := d.Info()
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		parts := strings.Split(rel, string(filepath.Separator))

		m := map[string]string{
			"format": strings.TrimPrefix(filepath.Ext(d.Name()), "."),
		}
		switch len(parts) {
		case 2: // author/book.ext
			m["author"] = parts[0]
		case 3: // collection/author/book.ext
			m["collection"] = parts[0]
			m["author"] = parts[1]
		}

		title := strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))
		items = append(items, media.Item{
			Type:    media.Ebook,
			Title:   title,
			Path:    path,
			Size:    stat.Size(),
			ModTime: stat.ModTime(),
			Meta:    m,
		})
		return nil
	})
	return items, nil
}

// scanDocuments treats every file under root as a generic document with only
// posix metadata, which is the default behaviour for an untyped folder.
func scanDocuments(root string) ([]media.Item, error) {
	if _, err := readDir(root); err != nil {
		return nil, err
	}

	var items []media.Item
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		stat, err := d.Info()
		if err != nil {
			return nil
		}
		items = append(items, media.Item{
			Type:    media.Document,
			Title:   d.Name(),
			Path:    path,
			Size:    stat.Size(),
			ModTime: stat.ModTime(),
			Meta: map[string]string{
				"extension": strings.TrimPrefix(filepath.Ext(d.Name()), "."),
			},
		})
		return nil
	})
	return items, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
