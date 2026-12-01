//go:build windows

package filesystem

import (
	"encoding/base64"
	"encoding/binary"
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
	// return fmt.Sprintf("%08x:%08x", info.FileIndexHigh, info.FileIndexLow)
	return EncodeId(info.FileIndexHigh, info.FileIndexLow)
}

func DecodeId(id string) (uint32, uint32, error) {
	bytes, err := base64.StdEncoding.DecodeString(id)
	if err != nil {
		return 0, 0, fmt.Errorf("can't decode file id %q: %w", id, err)
	}
	high := binary.BigEndian.Uint32(bytes)
	low := binary.BigEndian.Uint32(bytes[4:])
	return high, low, nil
}

func EncodeId(high uint32, low uint32) string {
	bytes := make([]byte, 8)
	binary.BigEndian.PutUint32(bytes, high)
	binary.BigEndian.PutUint32(bytes[4:], low)
	return base64.StdEncoding.EncodeToString(bytes)
}
