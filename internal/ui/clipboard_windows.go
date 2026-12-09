package ui

import (
	"errors"
	"os/exec"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	openClipboard    = user32.NewProc("OpenClipboard")
	closeClipboard   = user32.NewProc("CloseClipboard")
	emptyClipboard   = user32.NewProc("EmptyClipboard")
	setClipboardData = user32.NewProc("SetClipboardData")
	globalAlloc      = kernel32.NewProc("GlobalAlloc")
	globalLock       = kernel32.NewProc("GlobalLock")
	globalUnlock     = kernel32.NewProc("GlobalUnlock")
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

// copyText puts text on the Windows clipboard as UTF-16.
func copyText(s string) error {
	if r, _, _ := openClipboard.Call(0); r == 0 {
		return errors.New("no pude abrir el portapapeles")
	}
	defer closeClipboard.Call()
	emptyClipboard.Call()
	u := utf16.Encode([]rune(s + "\x00"))
	h, _, _ := globalAlloc.Call(gmemMoveable, uintptr(len(u)*2))
	if h == 0 {
		return errors.New("sin memoria para el portapapeles")
	}
	p, _, _ := globalLock.Call(h)
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u)), u)
	globalUnlock.Call(h)
	if r, _, _ := setClipboardData.Call(cfUnicodeText, h); r == 0 {
		return errors.New("no pude copiar")
	}
	return nil
}

// pasteImageData returns an image from the clipboard as PNG bytes, or the
// first copied file's path. It asks PowerShell, which reads both formats.
func pasteImageData() (data []byte, path string, err error) {
	script := `Add-Type -AssemblyName System.Windows.Forms;` +
		`$f=[Windows.Forms.Clipboard]::GetFileDropList(); if($f.Count -gt 0){[Console]::Out.Write('FILE:'+$f[0]); exit};` +
		`$i=[Windows.Forms.Clipboard]::GetImage(); if($i){$m=New-Object IO.MemoryStream;` +
		`$i.Save($m,[Drawing.Imaging.ImageFormat]::Png); $o=[Console]::OpenStandardOutput(); $o.Write($m.ToArray(),0,$m.Length)}`
	cmd := exec.Command("powershell", "-NoProfile", "-STA", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return nil, "", err
	}
	if p, ok := strings.CutPrefix(string(out), "FILE:"); ok {
		return nil, strings.TrimSpace(p), nil
	}
	if len(out) < 8 {
		return nil, "", errors.New("el portapapeles no contiene una imagen")
	}
	return out, "", nil
}
