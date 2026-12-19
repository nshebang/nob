package main

import (
	"fmt"
)

var cmdHelp = &Command{
	Run:   runHelp,
	Usage: "help [<command>]",
	Desc:  "Show help about nob or about a specific command",
}

func init() {
	NobRunner.AppendCmd("help", cmdHelp)
}

func runHelp(params *[]string) int {
	if len(*params) == 0 {
		PrintHelp()
		return 0
	}
	cmdname := (*params)[0]
	cmd := NobRunner.commands[cmdname]
	if cmd != nil {
		cmd.PrintUsageAndDesc()
	} else {
		fmt.Println("Command not found.")
		return 1
	}
	return 0
}

var helpMsg = `nob is a simple static site generator for blogs.
Usage: nob <command> [<params>]

Commands:
 create		Create a new blog
 new		Create a new entry in content/
 build		Generate the static site in the output directory
 help		Show help about a command or about nob
 version	Show version and exit

Repo: https://github.com/nshebang/nob
Issues: https://github.com/nshebang/nob/issues
`

func PrintHelp() {
	fmt.Print(helpMsg)
}
