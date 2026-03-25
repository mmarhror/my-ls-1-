package repo

import (
	"errors"
	"fmt"
	"my-ls-1/options"
	"my-ls-1/utils"
	"os"
	"strings"
)

func joinPath(src, name string) string {
	if strings.HasSuffix(src, "/") {
		return src + name
	}
	return src + "/" + name
}

func getFiles(src string) ([]utils.File, error) {
	files := []utils.File{}

	currFile, err := os.Stat(joinPath(src, "."))
	if err != nil {
		return nil, err
	}
	files = append(files, utils.File{
		Path:  joinPath(src, "."),
		Infos: currFile,
	})

	parentFile, err := os.Stat(joinPath(src, ".."))
	if err != nil {
		return nil, err
	}

	files = append(files, utils.File{
		Path:  joinPath(src, ".."),
		Infos: parentFile,
	})

	ents, err := os.ReadDir(src)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("my-ls: %s: No such file or directory", src))
	}

	for _, ent := range ents {
		file := utils.File{
			Path: ent.Name(),
		}

		file.Path = joinPath(src, file.Path)

		var err error
		file.Infos, err = ent.Info()
		if err != nil {
			return nil, err
		}

		files = append(files, file)
	}
	return files, nil
}

func Router(src string, flags utils.Flags, depth int) error {
	files, err := getFiles(src)
	if err != nil {
		return err
	}

	if depth > 0 {
		fmt.Println()
		fmt.Println(src + ":")
	}

	if !flags.All {
		files = options.NotAll(files)
	}

	options.Sort(files, flags.TimeSort)

	if flags.Reverse {
		files = options.Reverse(files)
	}

	if flags.Long {
		lists, total, err := options.LongList(files)
		if err != nil {
			return err
		}
		options.List(total, lists)
	} else {
		options.DefaultList(files)
	}

	if flags.Recursive {
		for _, file := range files {
			if file.Infos.IsDir() && file.Infos.Name() != "." && file.Infos.Name() != ".." {
				err := Router(file.Path, flags, depth+1)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}
