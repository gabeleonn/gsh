package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	Initialize()

	for {
		fmt.Fprint(os.Stdout, "$ ")
	
		rawCommand, err := bufio.NewReader(os.Stdin).ReadString('\n')
	
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}

		Execute(rawCommand)
	}
}
