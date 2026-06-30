package media

import "testing"

func TestParseNameYear(t *testing.T) {
	cases := []struct {
		in        string
		wantTitle string
		wantYear  string
		wantOK    bool
	}{
		{"The Matrix (1999)", "The Matrix", "1999", true},
		{"Blade Runner (1982)", "Blade Runner", "1982", true},
		{"Akira", "Akira", "", false},
		{"Spirited Away (2001) ", "Spirited Away", "2001", true},
	}
	for _, c := range cases {
		title, year, ok := ParseNameYear(c.in)
		if title != c.wantTitle || year != c.wantYear || ok != c.wantOK {
			t.Errorf("ParseNameYear(%q) = (%q,%q,%v), want (%q,%q,%v)",
				c.in, title, year, ok, c.wantTitle, c.wantYear, c.wantOK)
		}
	}
}

func TestParseEpisode(t *testing.T) {
	cases := []struct {
		in     string
		wantS  int
		wantE  int
		wantOK bool
	}{
		{"S01E01 Pilot.mkv", 1, 1, true},
		{"breaking.bad.s02e10.mkv", 2, 10, true},
		{"S01E123.mkv", 1, 123, true},
		{"random.mkv", 0, 0, false},
	}
	for _, c := range cases {
		s, e, ok := ParseEpisode(c.in)
		if s != c.wantS || e != c.wantE || ok != c.wantOK {
			t.Errorf("ParseEpisode(%q) = (%d,%d,%v), want (%d,%d,%v)",
				c.in, s, e, ok, c.wantS, c.wantE, c.wantOK)
		}
	}
}

func TestParseTrack(t *testing.T) {
	cases := []struct {
		in        string
		wantTrack int
		wantTitle string
		wantOK    bool
	}{
		{"01 - Speak to Me.flac", 1, "Speak to Me", true},
		{"12 - Eclipse.mp3", 12, "Eclipse", true},
		{"untitled.mp3", 0, "untitled", false},
	}
	for _, c := range cases {
		tr, title, ok := ParseTrack(c.in)
		if tr != c.wantTrack || title != c.wantTitle || ok != c.wantOK {
			t.Errorf("ParseTrack(%q) = (%d,%q,%v), want (%d,%q,%v)",
				c.in, tr, title, ok, c.wantTrack, c.wantTitle, c.wantOK)
		}
	}
}

func TestExtensionClassifiers(t *testing.T) {
	if !IsVideo("a.mkv") || !IsVideo("b.MP4") {
		t.Error("expected video extensions to be recognised")
	}
	if !IsAudio("a.flac") || IsAudio("a.mkv") {
		t.Error("audio classifier mismatch")
	}
	if !IsEbook("a.epub") || !IsEbook("a.cbz") {
		t.Error("expected ebook extensions to be recognised")
	}
	if !IsSubtitle("a.srt") || !IsCover("cover.jpg") {
		t.Error("subtitle/cover classifier mismatch")
	}
}

func TestParseType(t *testing.T) {
	if tp, ok := ParseType("MOVIE"); tp != Movie || !ok {
		t.Errorf("ParseType(MOVIE) = (%v,%v)", tp, ok)
	}
	if tp, ok := ParseType("nonsense"); tp != Document || ok {
		t.Errorf("ParseType(nonsense) = (%v,%v), want (document,false)", tp, ok)
	}
}
