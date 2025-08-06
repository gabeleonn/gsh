package main

import (
	"bufio"
	"fmt"
	"os"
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

		execute(command)
	}
}

func execute(command string) {
	parsedCommand := command[:len(command)-1]
	switch parsedCommand {
		case "exit 0":
			os.Exit(0)
		default:
			fmt.Println(parsedCommand + ": command not found")
	}
}
