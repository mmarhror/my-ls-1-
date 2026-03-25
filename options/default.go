package options

import (
	"fmt"
	"my-ls-1/utils"
)

func DefaultList(files []utils.File) {
	if len(files) == 0 {
		return
	}
	for i, file := range files {

		if file.Infos.IsDir() {
			fmt.Print("\033[1;34m" + file.Infos.Name() + "\033[0m")

		} else {
			fmt.Print(file.Infos.Name())
		}
		if i < len(files)-1 {
			fmt.Print("  ")
		}
	}
	fmt.Println()
}
