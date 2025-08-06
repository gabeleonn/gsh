package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Fprint

func main() {

	for {
		fmt.Fprint(os.Stdout, "$ ")
	
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
	
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}

		execute(strings.TrimSpace(command))
	}
}

func execute(command string) {
	parsedCommand := strings.SplitN(command, " ", 2)
	switch parsedCommand[0] {
		case "exit":
			os.Exit(0)
		case "echo":
			fmt.Println(parsedCommand[1])
		default:
			fmt.Println(command + ": command not found")
	}
}
