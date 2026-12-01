//go:build unix

package filesystem

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"syscall"
)

func (v Valid) Id() string {
	stat, ok := v.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	// return fmt.Sprintf("%08x:%016x", stat.Dev, stat.Ino)
	return EncodeId(stat.Dev, stat.Ino)
}

func DecodeId(id string) (int32, uint64, error) {
	bytes, err := base64.StdEncoding.DecodeString(id)
	if err != nil {
		return 0, 0, fmt.Errorf("can't decode file id %q: %w", id, err)
	}
	dev := int32(binary.BigEndian.Uint32(bytes))
	inode := binary.BigEndian.Uint64(bytes[4:])
	return dev, inode, nil
}

func EncodeId(dev int32, inode uint64) string {
	bytes := make([]byte, 12)
	binary.BigEndian.PutUint32(bytes, uint32(dev))
	binary.BigEndian.PutUint64(bytes[4:], inode)
	return base64.StdEncoding.EncodeToString(bytes)
}
