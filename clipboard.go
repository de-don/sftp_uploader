package main

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func wayland() bool { return os.Getenv("WAYLAND_DISPLAY") != "" }

// getImageFromClipboard reads a PNG from the clipboard with wl-paste or xclip.
func getImageFromClipboard() ([]byte, error) {
	switch {
	case runtime.GOOS == "darwin":
		return nil, errors.New("reading the clipboard is not supported on macOS, use -r")
	case wayland():
		return exec.Command("wl-paste", "--type", "image/png").Output()
	default:
		return exec.Command("xclip", "-selection", "clipboard", "-t", "image/png", "-out").Output()
	}
}

func putTextToClipboard(text string) error {
	var cmd *exec.Cmd
	switch {
	case runtime.GOOS == "darwin":
		cmd = exec.Command("pbcopy")
	case wayland():
		cmd = exec.Command("wl-copy")
	default:
		cmd = exec.Command("xclip", "-selection", "clipboard", "-in")
	}
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
