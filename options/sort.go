package options

import (
	"my-ls-1/utils"
)

func alphaCompare(s1, s2 string, i int) int {
	if i >= len(s1) && i >= len(s2) {
		return 0
	}
	if i >= len(s1) {
		return -1
	}
	if i >= len(s2) {
		return 1
	}
	if s1[i] < s2[i] {
		return -1
	}
	if s1[i] > s2[i] {
		return 1
	}
	return alphaCompare(s1, s2, i+1)
}

func alphaSort(files []utils.File) {
	length := len(files)
	for i := 0; i < length-1; i++ {
		for j := 0; j < length-i-1; j++ {
			a, b := files[j].Path, files[j+1].Path
			if alphaCompare(a, b, 0) > 0 {
				files[j], files[j+1] = files[j+1], files[j]
			}
		}
	}
}

func timeSort(files []utils.File) {
	length := len(files)
	for i := 0; i < length-1; i++ {
		for j := 0; j < length-i-1; j++ {

			a := files[j].Infos
			b := files[j+1].Infos

			if a.ModTime().Before(b.ModTime()) {
				files[j], files[j+1] = files[j+1], files[j]
			}

			if a.ModTime().Equal(b.ModTime()) && alphaCompare(files[j].Path, files[j+1].Path, 0) > 0 {
				files[j], files[j+1] = files[j+1], files[j]
			}
		}
	}

}

func Sort(files []utils.File, isByTime bool) {
	if isByTime {
		timeSort(files)
	} else {
		alphaSort(files)
	}

}
