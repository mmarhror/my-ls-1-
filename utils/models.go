package utils

import "os"

type File struct {
	Path  string
	Infos os.FileInfo
}

type Flags struct {
	Long      bool // -l
	Recursive bool // -R
	All       bool // -a
	Reverse   bool // -r
	TimeSort  bool // -t
}

type List struct {
	Perms string
	Nlink string
	Uid   string
	Gid   string
	Size  string
	Day   string
	Month string
	Time  string
	Name  string
}

type ColsWidths struct {
	Perms int
	Nlink int
	Uid   int
	Gid   int
	Size  int
	Day   int
	Month int
	Time  int
	Name  int
}
