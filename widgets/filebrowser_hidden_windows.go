//go:build windows

package widgets

import (
	"os"
	"syscall"
)

func fileHidden(name string, info os.FileInfo) bool {
	if len(name) > 0 && name[0] == '.' {
		return true
	}
	if info == nil {
		return false
	}
	d, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && d.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0
}
