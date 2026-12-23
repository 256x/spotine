package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
)

// shortcode renders the blog directive line that embeds a Spotify URI
// ("spotify:<kind>:<id>"), or "" for anything else, such as a local file.
func shortcode(uri string) string {
	p := strings.Split(uri, ":")
	if len(p) != 3 || p[0] != "spotify" || p[2] == "" {
		return ""
	}
	switch p[1] {
	case "track", "album", "artist", "playlist":
		return "@spotify " + p[1] + " " + p[2]
	}
	return ""
}

func writeClipboard(text string) error {
	var cmd *exec.Cmd
	switch {
	case os.Getenv("WAYLAND_DISPLAY") != "":
		cmd = exec.Command("wl-copy")
	case os.Getenv("DISPLAY") != "":
		cmd = exec.Command("xclip", "-selection", "clipboard")
	default:
		return errors.New("no display for the clipboard")
	}
	cmd.Stdin = strings.NewReader(text)
	// The clipboard tool stays running to serve the selection; its own session
	// keeps it alive after a popup closes.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd.Run()
}

func copyShortcodeCmd(uri, name string) tea.Cmd {
	return func() tea.Msg {
		line := shortcode(uri)
		if line == "" {
			return statusMsg{Text: "nothing to copy"}
		}
		if err := writeClipboard(line); err != nil {
			return apiErrorMsg{Err: err}
		}
		return statusMsg{Text: "copied: " + name}
	}
}

// trackIDFromURI returns the ID of a "spotify:track:<id>" URI, or "" for
// anything else.
func trackIDFromURI(uri string) string {
	id, ok := strings.CutPrefix(uri, "spotify:track:")
	if !ok {
		return ""
	}
	return id
}
