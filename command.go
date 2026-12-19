package main

import (
	"fmt"
)

type Command struct {
	Run   func(params *[]string) int
	Usage string
	Desc  string
}

func (c *Command) PrintUsageAndDesc() {
	printUsageAndDesc(c.Usage, c.Desc)
}

func printUsageAndDesc(usage, desc string) {
	fmt.Printf("Usage: nob %s\n\n", usage)
	fmt.Printf("%s\n", desc)
}
