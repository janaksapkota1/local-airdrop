//go:build !windows

package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
)

// systemClipboard reads and writes the desktop clipboard with the usual
// command-line tools. X11 tools are preferred when an X display is available
// (including Xwayland): on GNOME Wayland, wl-paste has to briefly take focus
// to read, which would flicker once a second while polling.
type systemClipboard struct{}

type clipTool struct {
	env         string // display variable the tool needs
	read, write []string
}

var clipTools = []clipTool{
	{"DISPLAY", []string{"xclip", "-selection", "clipboard", "-o", "-t", "UTF8_STRING"}, []string{"xclip", "-selection", "clipboard", "-i"}},
	{"DISPLAY", []string{"xsel", "--clipboard", "--output"}, []string{"xsel", "--clipboard", "--input"}},
	{"WAYLAND_DISPLAY", []string{"wl-paste", "--no-newline", "--type", "text"}, []string{"wl-copy"}},
}

var errNoClipTool = errors.New("install xclip (or wl-clipboard) to use the clipboard")

func (systemClipboard) tool() (clipTool, error) {
	for _, t := range clipTools {
		if os.Getenv(t.env) == "" {
			continue
		}
		if _, err := exec.LookPath(t.read[0]); err == nil {
			return t, nil
		}
	}
	return clipTool{}, errNoClipTool
}

func (c systemClipboard) Read() (string, error) {
	t, err := c.tool()
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	cmd := exec.Command(t.read[0], t.read[1:]...)
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err // empty clipboard, or no text in it
	}
	return out.String(), nil
}

func (c systemClipboard) Write(text string) error {
	t, err := c.tool()
	if err != nil {
		return err
	}
	cmd := exec.Command(t.write[0], t.write[1:]...)
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
