//go:build !windows

package ui

import (
	"errors"
	"os"
	"os/exec"
	"strings"
)

// copyText puts text on the system clipboard through the desktop's own tool.
func copyText(s string) error {
	var cands [][]string
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		cands = append(cands, []string{"wl-copy"})
	}
	cands = append(cands, []string{"xclip", "-selection", "clipboard"}, []string{"xsel", "--clipboard", "--input"},
		[]string{"pbcopy"})
	for _, c := range cands {
		if _, err := exec.LookPath(c[0]); err != nil {
			continue
		}
		cmd := exec.Command(c[0], c[1:]...)
		cmd.Stdin = strings.NewReader(s)
		return cmd.Run()
	}
	return errors.New("no encontré cómo copiar: instala wl-clipboard o xclip")
}

// pasteImageData returns an image from the clipboard as encoded bytes, or a
// file path if the clipboard holds one.
func pasteImageData() (data []byte, path string, err error) {
	var cands [][]string
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		cands = append(cands, []string{"wl-paste", "--no-newline", "--type", "image/png"})
	}
	cands = append(cands, []string{"xclip", "-selection", "clipboard", "-t", "image/png", "-o"})
	for _, c := range cands {
		if _, err := exec.LookPath(c[0]); err != nil {
			continue
		}
		if out, err := exec.Command(c[0], c[1:]...).Output(); err == nil && len(out) > 8 {
			return out, "", nil
		}
	}
	// A copied file arrives as text: a path or a file:// URI.
	for _, c := range [][]string{{"wl-paste", "--no-newline"}, {"xclip", "-selection", "clipboard", "-o"}} {
		if _, err := exec.LookPath(c[0]); err != nil {
			continue
		}
		if out, err := exec.Command(c[0], c[1:]...).Output(); err == nil {
			line := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
			line = strings.TrimPrefix(line, "file://")
			if st, err := os.Stat(line); err == nil && !st.IsDir() {
				return nil, line, nil
			}
		}
	}
	return nil, "", errors.New("el portapapeles no contiene una imagen")
}
