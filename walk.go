package filesystem

import (
	"iter"
)

func Walk(path string) iter.Seq[*WalkItem] {
	return WalkWithOptions(path, WalkOptions{})
}

func WalkWithOptions(path string, options WalkOptions) iter.Seq[*WalkItem] {
	return func(yield func(*WalkItem) bool) {
		w := &walker{
			options: options,
			yield:   yield,
		}
		w.walk(path)
	}
}

type WalkOptions struct {
	FollowSymlinks bool
	IncludeIds     bool
	Sort           bool
}

type WalkItem struct {
	Item
	skip bool
}

func (i *WalkItem) Skip() {
	i.skip = true
}

type walker struct {
	options WalkOptions
	yield   func(*WalkItem) bool
	visited map[string]struct{}
}

func (w *walker) walk(path string) bool {
	var item Item
	if w.options.FollowSymlinks {
		item = Stat(path)
	} else {
		item = Lstat(path)
	}
	walk := WalkItem{
		Item: item,
		skip: false,
	}
	if !w.yield(&walk) {
		return false
	}
	if walk.skip {
		return true
	}
	if item, ok := item.(Dir); ok {
		entries := item.Entries(w.options.Sort)
		for _, entry := range entries {
			if !w.walk(entry.Path()) {
				return false
			}
		}
	}
	return true
}
