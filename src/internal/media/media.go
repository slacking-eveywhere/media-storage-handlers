// Package media defines the media domain model and the pure parsing rules used
// to classify files and folders into typed media items.
//
// Everything in this package is side-effect free so it can be exercised in
// isolation by unit tests. Filesystem traversal lives in the scanner package.
package media

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Type enumerates the kinds of media a watched folder can hold. By default a
// folder is treated as a collection of generic documents.
type Type string

const (
	Document Type = "document"
	Movie    Type = "movie"
	Serie    Type = "serie"
	Music    Type = "music"
	Ebook    Type = "ebook"
)

// Types returns every supported media type.
func Types() []Type {
	return []Type{Document, Movie, Serie, Music, Ebook}
}

// ParseType converts a string into a Type, falling back to Document for unknown
// values. The boolean reports whether the input matched a known type.
func ParseType(s string) (Type, bool) {
	switch Type(strings.ToLower(strings.TrimSpace(s))) {
	case Movie:
		return Movie, true
	case Serie:
		return Serie, true
	case Music:
		return Music, true
	case Ebook:
		return Ebook, true
	case Document:
		return Document, true
	default:
		return Document, false
	}
}

// Item is the unified record produced by scanning a watched folder. Type
// specific attributes live in Meta so the same structure can be persisted and
// rendered regardless of media type.
type Item struct {
	Type     Type
	Title    string
	Path     string
	Size     int64
	ModTime  time.Time
	Meta     map[string]string
	Children []Item // Episodes for a serie, tracks for an album.
}

// Extension sets used to recognise the nature of a leaf file.
var (
	videoExt = set(".mkv", ".mp4", ".avi", ".mov", ".m4v", ".webm", ".ts", ".wmv")
	audioExt = set(".flac", ".mp3", ".m4a", ".ogg", ".opus", ".wav", ".aac")
	ebookExt = set(".epub", ".mobi", ".azw3", ".pdf", ".cbz", ".cbr", ".djvu")
	subExt   = set(".srt", ".sub", ".ass", ".vtt")
	coverExt = set(".jpg", ".jpeg", ".png", ".webp")
)

func set(items ...string) map[string]struct{} {
	m := make(map[string]struct{}, len(items))
	for _, it := range items {
		m[it] = struct{}{}
	}
	return m
}

func ext(name string) string { return strings.ToLower(filepath.Ext(name)) }

// IsVideo reports whether the file name carries a known video extension.
func IsVideo(name string) bool { _, ok := videoExt[ext(name)]; return ok }

// IsAudio reports whether the file name carries a known audio extension.
func IsAudio(name string) bool { _, ok := audioExt[ext(name)]; return ok }

// IsEbook reports whether the file name carries a known ebook extension.
func IsEbook(name string) bool { _, ok := ebookExt[ext(name)]; return ok }

// IsSubtitle reports whether the file name carries a known subtitle extension.
func IsSubtitle(name string) bool { _, ok := subExt[ext(name)]; return ok }

// IsCover reports whether the file name carries a known cover-image extension.
func IsCover(name string) bool { _, ok := coverExt[ext(name)]; return ok }

var nameYearRe = regexp.MustCompile(`^(.*?)\s*\((\d{4})\)\s*$`)

// ParseNameYear splits a "Title (YYYY)" string into its title and year. When the
// year is absent the whole input is returned as the title and ok is false.
func ParseNameYear(name string) (title, year string, ok bool) {
	m := nameYearRe.FindStringSubmatch(name)
	if m == nil {
		return strings.TrimSpace(name), "", false
	}
	return strings.TrimSpace(m[1]), m[2], true
}

var episodeRe = regexp.MustCompile(`(?i)s(\d{1,2})\s*e(\d{1,3})`)

// ParseEpisode extracts the season and episode numbers from a file name such as
// "S01E03 Title.mkv". ok is false when no marker is present.
func ParseEpisode(name string) (season, episode int, ok bool) {
	m := episodeRe.FindStringSubmatch(name)
	if m == nil {
		return 0, 0, false
	}
	season, _ = strconv.Atoi(m[1])
	episode, _ = strconv.Atoi(m[2])
	return season, episode, true
}

var trackRe = regexp.MustCompile(`^(\d{1,3})\s*[-.]\s*(.+)$`)

// ParseTrack extracts the track number and title from a music file name such as
// "01 - Speak to Me.flac". ok is false when the file lacks a leading number.
func ParseTrack(name string) (track int, title string, ok bool) {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	m := trackRe.FindStringSubmatch(base)
	if m == nil {
		return 0, strings.TrimSpace(base), false
	}
	track, _ = strconv.Atoi(m[1])
	return track, strings.TrimSpace(m[2]), true
}

// EpisodeLabel renders a season/episode pair using the canonical SxxEyy form.
func EpisodeLabel(season, episode int) string {
	return "S" + pad(season) + "E" + pad(episode)
}

func pad(n int) string {
	s := strconv.Itoa(n)
	if len(s) < 2 {
		return "0" + s
	}
	return s
}
