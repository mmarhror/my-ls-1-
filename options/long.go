package options

import (
	"fmt"
	"my-ls-1/utils"
	"os"
	"os/user"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func getUidName(uid uint64) (string, error) {
	strUid := strconv.FormatUint(uid, 10)

	usr, err := user.LookupId(strUid)
	if err != nil {
		return "", err
	}
	return usr.Username, nil
}

func getGidName(gid uint64) (string, error) {
	strGid := strconv.FormatUint(gid, 10)

	grp, err := user.LookupGroupId(strGid)
	if err != nil {
		return "", err
	}
	return grp.Name, nil
}

func getTime(t time.Time) (string, string, string) {
	now := time.Now()
	sixMonths := time.Hour * 24 * 30 * 6
	timePassed := now.Sub(t)

	date := ""

	if timePassed <= sixMonths {
		date = t.Format("2 Jan 15:04")
	} else {
		date = t.Format("2 Jan 2006")
	}

	splited := strings.Split(date, " ")

	return splited[1], splited[0], splited[2]
}

func getTypePerms(infos os.FileInfo) string {
	Type := infos.Mode().Type().String()
	perms := infos.Mode().Perm().String()
	return string(Type[0]) + perms[1:]
}

func LongList(files []utils.File) ([]utils.List, int, error) {
	lists := []utils.List{}
	total := 0

	for _, file := range files {
		infos := file.Infos
		list := utils.List{}

		list.Perms = getTypePerms(infos)

		deepInfo := infos.Sys().(*syscall.Stat_t)

		total += int(deepInfo.Blocks)

		list.Nlink = strconv.Itoa(int(deepInfo.Nlink))

		var err error
		list.Uid, err = getUidName(uint64(deepInfo.Uid))
		if err != nil {
			return nil, 0, err
		}

		list.Gid, err = getGidName(uint64(deepInfo.Gid))
		if err != nil {
			return nil, 0, err
		}

		list.Size = strconv.Itoa(int(deepInfo.Size))

		t := infos.ModTime()

		list.Day, list.Month, list.Time = getTime(t)

		list.Name = infos.Name()

		lists = append(lists, list)
	}

	return lists, total, nil
}

func getColsWidths(lists []utils.List) utils.ColsWidths {
	colsWidths := utils.ColsWidths{}

	for _, list := range lists {
		if len(list.Perms) > colsWidths.Perms {
			colsWidths.Perms = len(list.Perms)
		}
		if len(list.Nlink) > colsWidths.Nlink {
			colsWidths.Nlink = len(list.Nlink)
		}
		if len(list.Uid) > colsWidths.Uid {
			colsWidths.Uid = len(list.Uid)
		}
		if len(list.Gid) > colsWidths.Gid {
			colsWidths.Gid = len(list.Gid)
		}
		if len(list.Size) > colsWidths.Size {
			colsWidths.Size = len(list.Size)
		}
		if len(list.Day) > colsWidths.Day {
			colsWidths.Day = len(list.Day)
		}
		if len(list.Month) > colsWidths.Month {
			colsWidths.Month = len(list.Month)
		}
		if len(list.Time) > colsWidths.Time {
			colsWidths.Time = len(list.Time)
		}
		if len(list.Name) > colsWidths.Name {
			colsWidths.Name = len(list.Name)
		}

	}
	return colsWidths
}

func List(total int, lists []utils.List) {
	widths := getColsWidths(lists)
	fmt.Println("total", total)

	for _, list := range lists {
		fmt.Printf("%-*s %-*s %-*s %-*s %-*s %-*s %-*s %-*s ",
			widths.Perms, list.Perms,
			widths.Nlink, list.Nlink,
			widths.Uid, list.Uid,
			widths.Gid, list.Gid,
			widths.Size, list.Size,
			widths.Month, list.Month,
			widths.Day, list.Day,
			widths.Time, list.Time,
		)
		if list.Perms[0] == 'd' {
			fmt.Printf("\033[1;34m%-*s\033[0m\n", widths.Name, list.Name)
		} else {
			fmt.Printf("%-*s\n", widths.Name, list.Name)
		}
	}
}
