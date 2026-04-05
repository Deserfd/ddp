//go:build !linux

package honeytoken

import (
	"os"
	"time"
)

func readAccessTime(info os.FileInfo) (*time.Time, error) {
	atime := info.ModTime().UTC()
	return &atime, nil
}
