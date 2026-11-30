//go:build unix

package filesystem

import (
	"fmt"
	"syscall"
)

func (v Valid) Id() string {
	stat, ok := v.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%08x:%016x", stat.Dev, stat.Ino)
}
