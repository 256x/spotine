package main

import "testing"

func TestTrackShortcode(t *testing.T) {
	want := "@spotify track abc123"
	if got := trackShortcode(trackIDFromURI("spotify:track:abc123")); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := trackIDFromURI("spotify:local:a:b:c:1"); got != "" {
		t.Errorf("local file gave ID %q", got)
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
