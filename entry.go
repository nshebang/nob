package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Entry struct {
	Slug      string
	Title     string
	Date      time.Time
	Tags      []string
	Summary   string
	Draft     bool
	ContentMD string
	Path      string
}

func loadEntries(contentDir string) ([]Entry, error) {
	dirEntries, err := os.ReadDir(contentDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("content directory %q does not exist", contentDir)
		}
		return nil, err
	}

	entries := make([]Entry, 0, len(dirEntries))
	for _, de := range dirEntries {
		name := de.Name()
		if de.IsDir() || strings.HasPrefix(name, ".") || filepath.Ext(name) != ".md" {
			continue
		}
		path := filepath.Join(contentDir, name)
		e, err := parseEntryFile(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		entries = append(entries, *e)
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if !entries[i].Date.Equal(entries[j].Date) {
			return entries[i].Date.After(entries[j].Date)
		}
		return entries[i].Slug < entries[j].Slug
	})
	return entries, nil
}

func parseEntryFile(path string) (*Entry, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	slug := strings.TrimSuffix(filepath.Base(path), ".md")
	if slug == "" {
		return nil, fmt.Errorf("empty filename slug")
	}

	header, body, err := splitFrontMatter(text)
	if err != nil {
		return nil, err
	}

	e := &Entry{
		Slug:      slug,
		Title:     slug,
		ContentMD: body,
		Path:      path,
	}

	var hasDate bool
	for lineNo, line := range header {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("front matter line %d: expected key: value", lineNo+1)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)

		switch key {
		case "title":
			if val != "" {
				e.Title = val
			}
		case "date":
			d, err := parseEntryDate(val)
			if err != nil {
				return nil, fmt.Errorf("invalid date %q: %w", val, err)
			}
			e.Date = d
			hasDate = true
		case "tags":
			e.Tags = parseTags(val)
		case "summary":
			e.Summary = val
		case "draft":
			if val == "" {
				continue
			}
			b, err := strconv.ParseBool(strings.ToLower(val))
			if err != nil {
				return nil, fmt.Errorf("draft must be true or false, got %q", val)
			}
			e.Draft = b
		default:
			return nil, fmt.Errorf("unknown front matter key %q", key)
		}
	}
	if !hasDate {
		return nil, fmt.Errorf("missing required front matter field \"date\"")
	}
	return e, nil
}

func splitFrontMatter(text string) (header []string, body string, err error) {
	lines := strings.Split(text, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return nil, "", fmt.Errorf("missing front matter (file must start with ---)")
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return lines[1:i], strings.Join(lines[i+1:], "\n"), nil
		}
	}
	return nil, "", fmt.Errorf("missing closing --- in front matter")
}

func parseEntryDate(val string) (time.Time, error) {
	if val == "" {
		return time.Time{}, fmt.Errorf("empty date")
	}
	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, val); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("use YYYY-MM-DD or RFC3339 (YYYY-MM-DDTHH:MM:SSZ)")
}

func parseTags(val string) []string {
	if strings.TrimSpace(val) == "" {
		return nil
	}
	parts := strings.Split(val, ",")
	tags := make([]string, 0, len(parts))
	seen := make(map[string]bool, len(parts))
	for _, p := range parts {
		tag := strings.TrimSpace(p)
		tag = strings.TrimPrefix(tag, "#")
		tag = strings.TrimSpace(tag)
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		tags = append(tags, tag)
	}
	return tags
}

func (e *Entry) formattedDate() string {
	return e.Date.Format("2006-01-02")
}

func (e *Entry) formatFrontMatter() string {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "title: %s\n", e.Title)
	fmt.Fprintf(&b, "date: %s\n", e.Date.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "tags: %s\n", strings.Join(e.Tags, ", "))
	if e.Summary != "" {
		fmt.Fprintf(&b, "summary: %s\n", e.Summary)
	}
	fmt.Fprintf(&b, "draft: %t\n", e.Draft)
	b.WriteString("---\n")
	b.WriteString(e.ContentMD)
	return b.String()
}
