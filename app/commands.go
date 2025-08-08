package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Command struct {
	Name string
	Aliases []string
	Usage string
	Execute func(args []string)
}

var builtins = map[string]*Command{}

func Initialize() {
	register(buildExit())
	register(buildEcho())
	register(buildType())
	register(buildPwd())
	register(buildCd())
}

func Execute(rawCommand string) {
	name, args := ParseCommand(rawCommand)

	if command, ok := builtins[name]; ok {
		command.Execute(args)
	} else {
		if file, ok := GetExecutableFromPath(name); ok {
			executable := exec.Command(file.info.Name(), args...)
			executable.Stdin, executable.Stdout, executable.Stderr = os.Stdin, os.Stdout, os.Stderr

			if err := executable.Run(); err != nil {
				os.Exit(1)
			}
		} else {
			fmt.Println(name + ": command not found")
		}
	}
}

func register(cmd *Command) {
	builtins[cmd.Name] = cmd
}

func buildEcho() *Command {
	return &Command{
		"echo",
		[]string{},
		"echo $",
		func(args []string) {
			output := strings.Join(args, " ")
    	fmt.Println(output)
		},
	}
}

func buildExit() *Command {
	return &Command{
		"exit",
		[]string{},
		"exit $",
		func(args []string) {
			code := 0
      if len(args) > 0 {
        fmt.Sscanf(args[0], "%d", &code)
      }
      os.Exit(code)
		},
	}
}

func buildType() *Command {
	return &Command{
		"type",
		[]string{},
		"type $",
		func(args []string) {
			if command, ok := builtins[args[0]]; ok {
				fmt.Printf("%s is a shell builtin\n", command.Name)
			} else {
				if file, ok := GetExecutableFromPath(args[0]); ok {
					fmt.Printf("%s is %s\n", args[0], file.fullpath)
				} else {
					fmt.Printf("%s: not found\n", args[0])
				}
			}
		},
	}
}

func buildPwd() *Command {
	return &Command{
		"pwd",
		[]string{},
		"pwd",
		func(args []string) {
			if path, err := os.Getwd(); err == nil {
				fmt.Println(path)
			}
		},
	}
}

func buildCd() *Command {
	return &Command{
		"cd",
		[]string{},
		"cd $",
		func(args []string) {
			path := os.Getenv("HOME")

			if len(args) > 0 {
				switch args[0] {
					case "~":
						break
					case "-":
						path = os.Getenv("OLDPWD")
					default:
						path = args[0]
				}
			}

			old, _ := os.Getwd()
			err := os.Chdir(path)

			if err != nil {
				fmt.Printf("cd: %s: No such file or directory\n", path)
			} else {
				os.Setenv("OLDPWD", old)
			}
		},
	}
}
