package filesystem

import (
	"iter"
)

func Walk(path string) iter.Seq[*WalkItem] {
	return WalkWithOptions(path, WalkOptions{})
}

func WalkWithOptions(path string, options WalkOptions) iter.Seq[*WalkItem] {
	return func(yield func(*WalkItem) bool) {
		walkPath(path, options, yield)
	}
}

type WalkOptions struct {
	Sort bool
}

type WalkItem struct {
	Item
	skip bool
}

func (i *WalkItem) Skip() {
	i.skip = true
}

func walkPath(path string, options WalkOptions, yield func(*WalkItem) bool) bool {
	item := Lstat(path)
	walk := WalkItem{
		Item: item,
		skip: false,
	}
	if !yield(&walk) {
		return false
	}
	if walk.skip {
		return true
	}

	switch item := item.(type) {
	case Dir:
		entries := item.Entries(options.Sort)
		for _, entry := range entries {
			if !walkPath(entry.Path(), options, yield) {
				return false
			}
		}
	case Symlink:
		// TODO
	default:
	}
	return true
}
