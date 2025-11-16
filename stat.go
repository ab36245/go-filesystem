package filesystem

func Lstat(path string) Item {
	return itemFromLstat(path)
}

func Stat(path string) Item {
	return itemFromStat(path)
}
