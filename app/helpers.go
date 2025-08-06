package main

import "strings"

func ParseCommand(command string) (string, []string) {
	trimmed := strings.TrimSpace(command)
	splitted := strings.Split(trimmed, " ")

	return splitted[0], splitted[1:]
}