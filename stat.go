package fs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func Stat(path string) StatInfo {
	info := StatInfo{
		path: path,
		skip: false,
	}
	stat, err := os.Lstat(path)
	if err != nil {
		info.err = err
	} else {
		info.FileInfo = stat
		info.kind = stat.Mode() & fs.ModeType
	}
	return info
}

type StatInfo struct {
	fs.FileInfo
	err  error
	kind fs.FileMode
	path string
	skip bool
}

func (i StatInfo) Err() error {
	return i.err
}

func (i StatInfo) IsBlockDevice() bool {
	return i.kind == fs.ModeDevice
}

func (i StatInfo) IsCharDevice() bool {
	return i.kind == fs.ModeCharDevice
}

func (i StatInfo) IsDir() bool {
	return i.kind == fs.ModeDir
}

func (i StatInfo) IsError() bool {
	return i.err != nil
}

func (i StatInfo) IsIrregular() bool {
	return i.kind == fs.ModeIrregular
}

func (i StatInfo) IsNamedPipe() bool {
	return i.kind == fs.ModeNamedPipe
}

func (i StatInfo) IsNotFound() bool {
	return errors.Is(i.err, fs.ErrNotExist)
}

func (i StatInfo) IsRegular() bool {
	return i.kind == 0
}

func (i StatInfo) IsSocket() bool {
	return i.kind == fs.ModeSocket
}

func (i StatInfo) IsSymlink() bool {
	return i.kind == fs.ModeSymlink
}

func (i StatInfo) String() string {
	s := fmt.Sprintf("%T{\n", i)
	s += fmt.Sprintf("  path: %q\n", i.path)
	k := ""
	if i.IsNotFound() {
		k = "IsNotFound"
	} else if i.IsError() {
		k = fmt.Sprintf("IsError: %q", i.Err().Error())
	} else if i.IsBlockDevice() {
		k = "IsBlockDevice"
	} else if i.IsCharDevice() {
		k = "IsCharDevice"
	} else if i.IsDir() {
		k = "IsDir"
	} else if i.IsIrregular() {
		k = "IsIrregular"
	} else if i.IsNamedPipe() {
		k = "IsNamedPipe"
	} else if i.IsRegular() {
		k = "IsRegular"
	} else if i.IsSocket() {
		k = "IsSocket"
	} else if i.IsSymlink() {
		k = "IsSymlink"
	} else {
		k = fmt.Sprintf("unknown (0x%08x)??", i.kind)
	}
	s += fmt.Sprintf("  kind: %s\n", k)
	s += "}"
	return s
}
