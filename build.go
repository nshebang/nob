package main

import (
	"fmt"
	"time"
)

const buildDesc = "Generate the static site from content/ into the output directory"

var cmdBuild = &Command{
	Run:   runBuild,
	Usage: "build",
	Desc:  buildDesc,
}

func init() {
	NobRunner.AppendCmd("build", cmdBuild)
}

func runBuild(params *[]string) int {
	if len(*params) > 0 {
		fmt.Printf("Error: unknown option %s\n", (*params)[0])
		printUsageAndDesc("build", buildDesc)
		return 1
	}

	cfg, err := LoadConfig(".")
	if err != nil {
		fmt.Println("Error:", err)
		return 1
	}

	start := time.Now()
	fmt.Printf("Building site into %s/\n", cfg.Output)
	if err := BuildSite(".", cfg); err != nil {
		fmt.Println("Error:", err)
		return 1
	}
	fmt.Printf("Done! (%d ms)\n", time.Since(start).Milliseconds())
	return 0
}
