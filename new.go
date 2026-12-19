package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

var cmdNew = &Command{
	Run:   runNew,
	Usage: "new [<entry title>]",
	Desc:  "Create a new blog post/entry as a markdown draft",
}

func init() {
	NobRunner.AppendCmd("new", cmdNew)
}

func runNew(params *[]string) int {
	if _, err := LoadConfig("."); err != nil {
		fmt.Println("Error:", err)
		return 1
	}

	title := strings.TrimSpace(strings.Join(*params, " "))
	if title == "" {
		title = "New Post"
	}

	path, err := CreateDraftAndEdit(title)
	if err != nil {
		fmt.Println("Error:", err)
		return 1
	}
	fmt.Printf("Created %s\n", path)
	fmt.Println("Remember to run 'nob build' to apply changes to your blog.")
	return 0
}

func CreateDraftAndEdit(title string) (string, error) {
	contentDir := filepath.Join("content")
	if err := os.MkdirAll(contentDir, 0755); err != nil {
		return "", err
	}

	slug := toSlug(title)
	fpath := filepath.Join(contentDir, slug+".md")
	for i := 1; ; i++ {
		if _, err := os.Stat(fpath); os.IsNotExist(err) {
			break
		} else if err != nil {
			return "", err
		}
		fpath = filepath.Join(contentDir, fmt.Sprintf("%s-%d.md", slug, i))
	}

	entry := &Entry{
		Slug:  slug,
		Title: title,
		Date:  time.Now().UTC(),
		Draft: true,
	}
	if err := os.WriteFile(fpath, []byte(entry.formatFrontMatter()), 0644); err != nil {
		return "", err
	}

	if err := editFile(fpath); err != nil {
		return fpath, err
	}
	return fpath, nil
}

func editFile(path string) error {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		fmt.Println("Set $EDITOR or $VISUAL to use your preferred editor; falling back to nano")
		editor = "nano"
	}
	parts := strings.Fields(editor)
	if len(parts) == 0 {
		return fmt.Errorf("empty editor command")
	}
	args := append(parts[1:], path)
	cmd := exec.Command(parts[0], args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("editor %q failed: %w", editor, err)
	}
	return nil
}

func toSlug(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
			b.WriteRune(r)
			lastDash = false
		case r == '-' || r == ' ' || r == '/' || r == '\\' || r == '\t':
			if !lastDash && b.Len() > 0 {
				b.WriteRune('-')
				lastDash = true
			}
		default:
			// Drop punctuation such as quotes, apostrophes, commas, etc.
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		return "post"
	}
	return slug
}
