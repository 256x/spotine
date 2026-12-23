package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
)

// trackShortcode renders the blog directive line that embeds a track.
func trackShortcode(id string) string {
	return "@spotify track " + id
}

// trackIDFromURI returns the ID of a "spotify:track:<id>" URI, or "" for
// anything else, such as a local file.
func trackIDFromURI(uri string) string {
	id, ok := strings.CutPrefix(uri, "spotify:track:")
	if !ok {
		return ""
	}
	return id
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

func copyShortcodeCmd(id, name string) tea.Cmd {
	return func() tea.Msg {
		if id == "" {
			return statusMsg{Text: "no track ID to copy"}
		}
		if err := writeClipboard(trackShortcode(id)); err != nil {
			return apiErrorMsg{Err: err}
		}
		return statusMsg{Text: "copied: " + name}
	}
}
