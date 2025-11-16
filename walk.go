package fs

import "fmt"

func Walk(path string) error {
	stat := Stat(path)
	fmt.Printf("stat %v\n", stat)
	return nil
}

type WalkInfo struct {
	StatInfo
	skip bool
}

func (i *WalkInfo) Skip() {
	i.skip = true
}
