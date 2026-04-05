//go:build linux

package honeytoken

import (
	"fmt"
	"os"
	"syscall"
	"time"
)

func readAccessTime(info os.FileInfo) (*time.Time, error) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return nil, fmt.Errorf("unexpected file stat type")
	}

	atime := time.Unix(int64(stat.Atim.Sec), int64(stat.Atim.Nsec)).UTC()
	return &atime, nil
}
