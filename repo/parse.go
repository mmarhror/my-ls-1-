package repo

import (
	"errors"
	"fmt"
	"my-ls-1/utils"
	"strings"
)

func ParseFlags(fs []string) (utils.Flags, error) {
	splited := []string{}
	for _, flag := range fs {
		splited = append(splited, strings.Split(flag, "")...)
	}

	flags := utils.Flags{}

	filtered := FilterFlags(splited)
	for _, flag := range filtered {
		switch flag {
		case "l":
			flags.Long = true
		case "R":
			flags.Recursive = true
		case "a":
			flags.All = true
		case "r":
			flags.Reverse = true
		case "t":
			flags.TimeSort = true
		default:
			return flags, errors.New(fmt.Sprintf("my-ls: invalid option -- %s", flag))
		}
	}

	return flags, nil
}

func FilterFlags(flags []string) []string {
	filtered := []string{}

	seen := make(map[string]bool)
	for _, flag := range flags {
		if !seen[flag] {
			filtered = append(filtered, flag)
			seen[flag] = true
		}
	}

	return filtered
}

func ParseArgs(args []string) ([]string, []string) {
	flags := []string{}
	srcs := []string{}

	i := 0
	for i < len(args) {
		if strings.HasPrefix(args[i], "-") && args[i] != "-" {
			flags = append(flags, strings.TrimPrefix(args[i], "-"))
		} else {
			srcs = args[i:]
			break
		}
		i++
	}

	return flags, srcs
}
