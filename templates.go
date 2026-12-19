package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const indexTemplate = `<!doctype html>
<html>
<head>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1"/>
  <title>{{.Site.Title}}</title>
  <link rel="alternate" type="application/feed+json" href="{{.Site.FeedURL}}"/>
  <link rel="alternate" type="application/rss+xml" href="{{.Site.RSSURL}}"/>
</head>
<body>
  <h1>{{.Site.Title}}</h1>
  <hr>
  <ul>
    {{range .Posts}}<li data-tags="{{.TagsCSV}}"><a href="{{.Path}}">{{.Title}}</a> <small>{{.Date}}</small></li>
    {{end}}
  </ul>
  <hr>
  <small>- <a href="{{.Site.FeedURL}}">JSON Feed</a> - <a href="{{.Site.RSSURL}}">RSS</a> -</small>
</body>
</html>
`

const postTemplate = `<!doctype html>
<html>
<head>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1"/>
  <title>{{.Title}}</title>
  <link rel="canonical" href="{{.URL}}"/>
  {{if .AS2URL}}<link rel="alternate" type="application/activity+json" href="{{.AS2URL}}"/>
  {{end}}</head>
<body>
  <h1>{{.Title}}</h1>
  <hr>
  <p>
    <small>{{.Date}}</small>
  </p>
  {{.Content}}
  {{if .Tags}}<p>
    <small>{{range .Tags}}<span class="nob-tag">#{{.}}</span> {{end}}</small>
  </p>
  {{end}}<hr>
  <small>- <a href="{{.HomePath}}">home</a> -</small>
</body>
</html>
`

func CreateBlog(dirname, siteURL string) error {
	if dirname == "" {
		return fmt.Errorf("missing blog directory name")
	}
	normalized, err := normalizeSiteURL(siteURL)
	if err != nil {
		return err
	}

	if _, err := os.Stat(dirname); err == nil {
		return fmt.Errorf("the directory %q already exists", dirname)
	} else if !os.IsNotExist(err) {
		return err
	}

	dirs := []string{
		filepath.Join(dirname, "content"),
		filepath.Join(dirname, "templates"),
		filepath.Join(dirname, "static"),
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	files := map[string]string{
		filepath.Join(dirname, "templates", "index.html"): indexTemplate,
		filepath.Join(dirname, "templates", "post.html"):  postTemplate,
		filepath.Join(dirname, configFileName):            defaultConfigFile(normalized),
		filepath.Join(dirname, ".gitignore"):              "public/\nnob.toml\n",
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	}
	return nil
}

func defaultConfigFile(siteURL string) string {
	return fmt.Sprintf(`# nob configuration
url = %s
title = "Blog"
description = ""
# author = ""
# icon = "https://example.com/avatar.png"
# language = "en"
output = "public"
# false generates post/index.html (clean URLs); true generates post.html
ugly_urls = false

# Optional ActivityPub bridge (Hatsu). When set, templates receive
# .AS2URL and .NoticeURL for each post, and feed.json includes the
# Hatsu JSON Feed extension.
# hatsu = "https://hatsu.example.com"
# hatsu_aliases = "myblog"
# hatsu_banner_image = "https://example.com/banner.png"
`, strconv.Quote(siteURL))
}
