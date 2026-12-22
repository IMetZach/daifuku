//go:build !windows

package widgets

import (
	"os"
	"strings"
)

func fileHidden(name string, _ os.FileInfo) bool {
	return strings.HasPrefix(name, ".")
}
