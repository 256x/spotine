package main

import "testing"

func TestShortcode(t *testing.T) {
	for uri, want := range map[string]string{
		"spotify:track:abc123":   "@spotify track abc123",
		"spotify:album:abc123":   "@spotify album abc123",
		"spotify:artist:abc123":  "@spotify artist abc123",
		"spotify:playlist:abc12": "@spotify playlist abc12",
		"spotify:local:a:b:c:1":  "",
		"spotify:track:":         "",
		"":                       "",
	} {
		if got := shortcode(uri); got != want {
			t.Errorf("%q: got %q, want %q", uri, got, want)
		}
	}
}

func TestModeCycle(t *testing.T) {
	m := modePlaylist
	for _, want := range []browseMode{modeAlbum, modeTrack, modePlaylist} {
		if m = m.toggled(); m != want {
			t.Fatalf("got %v, want %v", m, want)
		}
		if parsed, ok := parseMode(m.String()); !ok || parsed != m {
			t.Errorf("%v does not round-trip", m)
		}
	}
}
