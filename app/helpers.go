package main

import (
	"fmt"
	"os"
	"strings"
)

type File struct {
	info os.FileInfo
	fullpath string
}

func ParseCommand(command string) (string, []string) {
	trimmed := strings.TrimSpace(command)
	splitted := strings.Split(trimmed, " ")

	return splitted[0], splitted[1:]
}

func GetExecutableFromPath(name string) (*File, bool) {
	libs := strings.SplitSeq(os.Getenv("PATH"), string(os.PathListSeparator))

	for path := range libs {
		filepath := fmt.Sprintf("%s%c%s", path, os.PathSeparator, name)
		file, err := os.Stat(filepath)

		if err == nil && !file.IsDir() && file.Mode().Perm() & 0111 != 0 {
			return &File{ file, filepath }, true
		}
	}

	return nil, false
}