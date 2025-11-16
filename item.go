package filesystem

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

type Item interface {
	IsBlockDevice() bool
	IsCharDevice() bool
	IsDevice() bool
	IsDir() bool
	IsInvalid() bool
	IsNamedPipe() bool
	IsRegular() bool
	IsSocket() bool
	IsSymlink() bool
	IsValid() bool
	Path() string
	String() string
}

type item struct {
	path string
}

func (_ item) IsBlockDevice() bool {
	return false
}

func (_ item) IsCharDevice() bool {
	return false
}

func (_ item) IsDevice() bool {
	return false
}

func (_ item) IsDir() bool {
	return false
}

func (_ item) IsInvalid() bool {
	return false
}

func (_ item) IsNamedPipe() bool {
	return false
}

func (_ item) IsRegular() bool {
	return false
}

func (_ item) IsSocket() bool {
	return false
}

func (_ item) IsSymlink() bool {
	return false
}

func (_ item) IsValid() bool {
	return false
}

func (i item) Path() string {
	return i.path
}

func (i item) str(kind string, extra string) string {
	s := i.path
	s += ": " + kind
	if extra != "" {
		s += ": " + extra
	}
	return s

}

type Invalid struct {
	item
	err error
}

func (_ Invalid) IsInvalid() bool {
	return true
}

func (i Invalid) Error() error {
	return i.err
}

func (i Invalid) String() string {
	return i.str("Invalid", fmt.Sprintf("%q", i.err))
}

type Valid struct {
	item
	fs.FileInfo
}

func (v Valid) IsDir() bool {
	return v.IsDir()
}

func (_ Valid) IsValid() bool {
	return true
}

type BlockDevice struct {
	Valid
}

func (_ BlockDevice) IsBlockDevice() bool {
	return true
}

func (_ BlockDevice) IsDevice() bool {
	return true
}

func (i BlockDevice) String() string {
	return i.str("BlockDevice", "")
}

type CharDevice struct {
	Valid
}

func (_ CharDevice) IsCharDevice() bool {
	return true
}

func (_ CharDevice) IsDevice() bool {
	return true
}

func (i CharDevice) String() string {
	return i.str("CharDevice", "")
}

type Dir struct {
	Valid
}

func (d Dir) String() string {
	return d.str("Dir", "")
}

func (d Dir) Entries(doSort bool) []Item {
	dirEntries, err := os.ReadDir(d.path)
	if err != nil {
		return []Item{itemFromError(d.path, err)}
	}

	if doSort {
		sort.Slice(dirEntries, func(i, j int) bool {
			return dirEntries[i].Name() < dirEntries[j].Name()
		})
	}

	items := []Item{}
	for _, dirEntry := range dirEntries {
		fileInfo, err := dirEntry.Info()
		path := filepath.Join(d.path, fileInfo.Name())
		if err != nil {
			items = append(items, itemFromError(path, err))

		} else {
			items = append(items, itemFromFileInfo(path, fileInfo))
		}
	}
	return items
}

type NamedPipe struct {
	Valid
}

func (_ NamedPipe) IsNamedPipe() bool {
	return true
}

func (s NamedPipe) String() string {
	return s.str("NamedPipe", "")
}

type Regular struct {
	Valid
}

func (_ Regular) IsRegular() bool {
	return true
}

func (r Regular) String() string {
	return r.str("Regular", fmt.Sprintf("%d bytes", r.Size()))
}

type Socket struct {
	Valid
}

func (_ Socket) IsSocket() bool {
	return true
}

func (s Socket) String() string {
	return s.str("Socket", "")
}

type Symlink struct {
	Valid
}

func (_ Symlink) IsSymlink() bool {
	return true
}

func (s Symlink) String() string {
	return s.str("Symlink", "")
}

func (s Symlink) Read() Item {
	path, err := os.Readlink(s.path)
	if err != nil {
		return itemFromError(s.path, err)
	}
	return itemFromLstat(path)
}

func (s Symlink) Resolve() Item {
	path, err := filepath.EvalSymlinks(s.path)
	if err != nil {
		return itemFromError(s.path, err)
	}
	return itemFromLstat(path)
}

func itemFromError(path string, err error) Item {
	return Invalid{
		item: item{path},
		err:  err,
	}
}

func itemFromFileInfo(path string, fileInfo fs.FileInfo) Item {
	valid := Valid{
		item:     item{path},
		FileInfo: fileInfo,
	}
	mode := fileInfo.Mode() & fs.ModeType
	switch mode {
	case 0:
		return Regular{valid}
	case fs.ModeCharDevice:
		return CharDevice{valid}
	case fs.ModeDevice:
		return BlockDevice{valid}
	case fs.ModeDir:
		return Dir{valid}
	case fs.ModeNamedPipe:
		return NamedPipe{valid}
	case fs.ModeSocket:
		return Socket{valid}
	case fs.ModeSymlink:
		return Symlink{valid}
	}
	return itemFromError(path, fmt.Errorf("unknown mode: %08x", mode))
}

func itemFromLstat(path string) Item {
	return itemFromStatFunc(path, os.Lstat)
}

func itemFromStat(path string) Item {
	return itemFromStatFunc(path, os.Stat)
}

func itemFromStatFunc(path string, fn func(string) (os.FileInfo, error)) Item {
	fileInfo, err := fn(path)
	if err != nil {
		return itemFromError(path, err)
	}
	return itemFromFileInfo(path, fileInfo)
}
