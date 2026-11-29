package filesystem

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type Item interface {
	// File extension.
	//
	Ext() string

	// OS-specific file identifier.
	//
	// On Unix this is a concatenation of the device id and inode number in hex.
	Id() string

	// OS-specific path.
	//
	// This includes OS path separators such as forward slash for Unix and
	// backward slash for Windows.
	Path() string

	String() string
}

type item struct {
	path string
	flag string
}

func (i item) Ext() string {
	return filepath.Ext(i.path)
}

func (i item) Path() string {
	return i.path
}

// func (i item) str(kind string, extra string) string {
// 	s := i.path
// 	s += ": " + kind
// 	if extra != "" {
// 		s += ": " + extra
// 	}
// 	return s

// }

type Invalid struct {
	item
	err error
}

func (i Invalid) Error() error {
	return i.err
}

func (i Invalid) Id() string {
	return ""
}

func (i Invalid) String() string {
	return fmt.Sprintf("%s %s: %s", i.flag, i.path, i.err)
}

type Valid struct {
	item
	fs.FileInfo
}

func (v Valid) String() string {
	return fmt.Sprintf("%s %s", v.flag, v.path)
}

type BlockDevice struct {
	Valid
}

type CharDevice struct {
	Valid
}

type Dir struct {
	Valid
}

func (d Dir) Entries(doSort bool) []Item {
	dirEntries, err := os.ReadDir(d.path)
	if err != nil {
		return []Item{itemFromError(d.path, err)}
	}

	if doSort {
		// sort.Slice(dirEntries, func(i, j int) bool {
		// 	return dirEntries[i].Name() < dirEntries[j].Name()
		// })
		slices.SortFunc(dirEntries, func(a, b fs.DirEntry) int {
			return strings.Compare(a.Name(), b.Name())
		})
	}

	items := []Item{}
	for _, dirEntry := range dirEntries {
		fileInfo, err := dirEntry.Info()
		path := filepath.Join(d.path, fileInfo.Name())
		var item Item
		if err != nil {
			item = itemFromError(path, err)
		} else {
			item = itemFromFileInfo(path, fileInfo)
		}
		items = append(items, item)
	}
	return items
}

type NamedPipe struct {
	Valid
}

type Regular struct {
	Valid
}

func (r Regular) IsText() bool {
	file, err := os.Open(r.path)
	if err != nil {
		return false
	}
	defer file.Close()

	data := make([]byte, 4096)
	read, err := file.Read(data)
	if err != nil {
		return false
	}
	for i := range read {
		if data[i] == 0 {
			return false
		}
	}
	return true
}

func (r Regular) String() string {
	return fmt.Sprintf("%s %s (%d bytes)", r.flag, r.path, r.Size())
}

type Socket struct {
	Valid
}

type Symlink struct {
	Valid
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

func itemCreate(path, flag string) item {
	return item{
		flag: flag,
		path: path,
	}
}

func itemFromError(path string, err error) Item {
	return Invalid{itemCreate(path, "x"), err}
}

func itemFromFileInfo(path string, fileInfo fs.FileInfo) Item {
	valid := func(flag string) Valid {
		return Valid{
			item:     itemCreate(path, flag),
			FileInfo: fileInfo,
		}
	}
	mode := fileInfo.Mode() & fs.ModeType
	switch mode {
	case 0:
		return Regular{valid("-")}
	case fs.ModeCharDevice:
		return CharDevice{valid("c")}
	case fs.ModeDevice:
		return BlockDevice{valid("b")}
	case fs.ModeDir:
		return Dir{valid("d")}
	case fs.ModeNamedPipe:
		return NamedPipe{valid("p")}
	case fs.ModeSocket:
		return Socket{valid("s")}
	case fs.ModeSymlink:
		return Symlink{valid("l")}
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
