package options

import (
	"my-ls-1/utils"
	"strings"
)

func NotAll(files []utils.File) []utils.File {
	filtered := make([]utils.File, 0, len(files))

	for _, file := range files {
		if !strings.HasPrefix(file.Infos.Name(), ".") {
			filtered = append(filtered, file)
		}
	}

	return filtered
}
