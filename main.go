package main

import (
	"fmt"
	"my-ls-1/repo"
	"os"
)

func main() {
	args := os.Args[1:]

	flags, srcs := repo.ParseArgs(args)

	if len(srcs) == 0 {
		srcs = append(srcs, ".")
	}

	usedFlags, err := repo.ParseFlags(flags)
	if err != nil {
		fmt.Println(err)
		return
	}

	for i, src := range srcs {
		if len(srcs) > 1 {
			fmt.Println(src + ":")
		}
		err = repo.Router(src, usedFlags, 0)
		if err != nil {
			fmt.Println(err)
		}

		if i < len(srcs)-1 {
			fmt.Println()
		}
	}
}
