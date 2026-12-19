package main

import (
	"fmt"
	"strings"
)

const (
	createUsage = "create <blog_directory_name> [--url <site_url> | -u <site_url>]"
	createDesc  = "Create a new blog"
)

var cmdCreate = &Command{
	Run:   runCreate,
	Usage: createUsage,
	Desc:  createDesc,
}

func init() {
	NobRunner.AppendCmd("create", cmdCreate)
}

func runCreate(params *[]string) int {
	args := *params
	if len(args) == 0 {
		fmt.Println("Error: Missing blog directory name")
		printUsageAndDesc(createUsage, createDesc)
		return 1
	}

	dirname := args[0]
	siteURL := "https://example.com/"

	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--url", "-u":
			if i+1 >= len(args) {
				fmt.Println("Error: missing value for", args[i])
				return 1
			}
			i++
			siteURL = args[i]
		default:
			fmt.Printf("Error: unknown option %s\n", args[i])
			printUsageAndDesc(createUsage, createDesc)
			return 1
		}
	}

	fmt.Printf("Creating blog in '%s'\n", dirname)
	if err := CreateBlog(dirname, siteURL); err != nil {
		fmt.Println("Error:", err)
		return 1
	}

	fmt.Printf("Blog created in '%s'\n", dirname)
	fmt.Println("Edit nob.toml with your site URL and title, then customize templates/.")
	if strings.HasPrefix(siteURL, "https://example.com") {
		fmt.Println("Note: the site URL is still a placeholder; update \"url\" in nob.toml.")
	}
	return 0
}
