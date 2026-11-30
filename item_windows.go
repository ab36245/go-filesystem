//go:build windows

package filesystem

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

func (v Valid) Id() string {
	file, err := os.Open(v.path)
	if err != nil {
		return ""
	}
	defer file.Close()
	handle := windows.Handle(file.Fd())
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return ""
	}
	return fmt.Sprintf("%08x:%08x", info.FileIndexHigh, info.FileIndexLow)
}
