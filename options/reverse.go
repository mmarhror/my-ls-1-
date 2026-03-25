package options

import "my-ls-1/utils"

func Reverse(files []utils.File) []utils.File {
	reversed := make([]utils.File, 0, len(files))

	for i := len(files) - 1; i >= 0; i-- {
		reversed = append(reversed, files[i])
	}

	return reversed
}
