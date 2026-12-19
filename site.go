package main

import (
	"encoding/base64"
	"fmt"
	"html/template"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type SiteInfo struct {
	Title            string
	Description      string
	Author           string
	URL              string
	FeedURL          string
	RSSURL           string
	Icon             string
	Language         string
	Hatsu            string
	HatsuAliases     string
	HatsuBannerImage string
}

type PostSummary struct {
	Title   string
	Date    string
	URL     string
	Path    string
	Tags    []string
	TagsCSV string
}

type PostView struct {
	Site      SiteInfo
	Title     string
	Date      string
	Summary   string
	Content   template.HTML
	Tags      []string
	URL       string
	Path      string
	AS2URL    string
	NoticeURL string
	Root      string
	HomePath  string
}

type IndexView struct {
	Site     SiteInfo
	Posts    []PostSummary
	Root     string
	HomePath string
}

type feedEntry struct {
	Entry
	URL     string
	HTML    string
	Summary string
}

func BuildSite(root string, cfg *Config) error {
	contentDir := filepath.Join(root, "content")
	templatesDir := filepath.Join(root, "templates")
	staticDir := filepath.Join(root, "static")
	outputDir := filepath.Join(root, cfg.Output)

	entries, err := loadEntries(contentDir)
	if err != nil {
		return err
	}

	indexTmpl, err := parseTemplateFile(filepath.Join(templatesDir, "index.html"))
	if err != nil {
		return err
	}
	postTmpl, err := parseTemplateFile(filepath.Join(templatesDir, "post.html"))
	if err != nil {
		return err
	}

	published := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if !e.Draft {
			published = append(published, e)
		}
	}

	if err := os.RemoveAll(outputDir); err != nil {
		return err
	}
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return err
	}
	if err := copyStatic(staticDir, outputDir); err != nil {
		return err
	}

	site := SiteInfo{
		Title:            cfg.Title,
		Description:      cfg.Description,
		Author:           cfg.Author,
		URL:              cfg.URL,
		FeedURL:          resolveURL(cfg.URL, "feed.json"),
		RSSURL:           resolveURL(cfg.URL, "rss.xml"),
		Icon:             cfg.Icon,
		Language:         cfg.Language,
		Hatsu:            cfg.Hatsu,
		HatsuAliases:     cfg.HatsuAliases,
		HatsuBannerImage: cfg.HatsuBannerImage,
	}

	posts := make([]PostSummary, 0, len(published))
	feedEntries := make([]feedEntry, 0, len(published))

	for _, e := range published {
		relFile, relURL := postPaths(e.Slug, cfg.UglyURLs)
		canonicalURL := resolveURL(cfg.URL, relURL)

		pageContent := renderMarkdown(e.ContentMD, "")
		feedContent := renderMarkdown(e.ContentMD, canonicalURL)
		summary := e.Summary
		if summary == "" {
			summary = excerptFromHTML(feedContent, 280)
		}

		rootPrefix := "../"
		homePath := "../"
		if cfg.UglyURLs {
			rootPrefix = ""
			homePath = "index.html"
		}

		view := PostView{
			Site:     site,
			Title:    e.Title,
			Date:     e.formattedDate(),
			Summary:  summary,
			Content:  template.HTML(pageContent),
			Tags:     e.Tags,
			URL:      canonicalURL,
			Path:     relURL,
			Root:     rootPrefix,
			HomePath: homePath,
		}
		if cfg.Hatsu != "" {
			view.AS2URL = cfg.Hatsu + "/posts/" + canonicalURL
			view.NoticeURL = cfg.Hatsu + "/notice/" +
				base64.RawURLEncoding.EncodeToString([]byte(canonicalURL))
		}

		var page strings.Builder
		if err := postTmpl.Execute(&page, view); err != nil {
			return fmt.Errorf("post template: %w", err)
		}
		if err := writeOutputFile(filepath.Join(outputDir, relFile), []byte(page.String())); err != nil {
			return err
		}

		posts = append(posts, PostSummary{
			Title:   e.Title,
			Date:    e.formattedDate(),
			URL:     canonicalURL,
			Path:    relURL,
			Tags:    e.Tags,
			TagsCSV: strings.Join(e.Tags, ","),
		})
		feedEntries = append(feedEntries, feedEntry{
			Entry:   e,
			URL:     canonicalURL,
			HTML:    feedContent,
			Summary: summary,
		})
	}

	var index strings.Builder
	indexView := IndexView{
		Site:     site,
		Posts:    posts,
		Root:     "",
		HomePath: "index.html",
	}
	if err := indexTmpl.Execute(&index, indexView); err != nil {
		return fmt.Errorf("index template: %w", err)
	}
	if err := writeOutputFile(filepath.Join(outputDir, "index.html"), []byte(index.String())); err != nil {
		return err
	}

	jsonFeed, err := buildJSONFeed(site, feedEntries)
	if err != nil {
		return err
	}
	rssFeed, err := buildRSSFeed(site, feedEntries)
	if err != nil {
		return err
	}
	if err := writeOutputFile(filepath.Join(outputDir, "feed.json"), jsonFeed); err != nil {
		return err
	}
	if err := writeOutputFile(filepath.Join(outputDir, "rss.xml"), rssFeed); err != nil {
		return err
	}
	return nil
}

func postPaths(slug string, ugly bool) (relFile string, relURL string) {
	if ugly {
		name := slug + ".html"
		return name, (&url.URL{Path: name}).String()
	}
	return filepath.Join(slug, "index.html"), (&url.URL{Path: slug + "/"}).String()
}

func parseTemplateFile(path string) (*template.Template, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	name := filepath.Base(path)
	tmpl, err := template.New(name).Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return tmpl, nil
}

func writeOutputFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return err
	}
	return nil
}

func copyStatic(srcDir, dstDir string) error {
	info, err := os.Stat(srcDir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("static must be a directory")
	}
	return filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dstDir, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, fi.Mode().Perm())
	})
}
