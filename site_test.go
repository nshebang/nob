package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestParseEntryFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gatos.md")
	writeTestFile(t, path, "---\r\ntitle: Diario de gatos\r\ndate: 2025-01-16\r\ntags: gatos, #miau, gatos, perros\r\nsummary: Un resumen\r\ndraft: false\r\n---\r\n\r\nHola\r\n")

	e, err := parseEntryFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if e.Slug != "gatos" || e.Title != "Diario de gatos" || e.Draft {
		t.Fatalf("unexpected entry: %+v", e)
	}
	if e.Summary != "Un resumen" {
		t.Fatalf("summary = %q", e.Summary)
	}
	if got, want := e.Date.Format("2006-01-02"), "2025-01-16"; got != want {
		t.Fatalf("date = %q, want %q", got, want)
	}
	if got, want := strings.Join(e.Tags, ","), "gatos,miau,perros"; got != want {
		t.Fatalf("tags = %q, want %q", got, want)
	}
	if !strings.Contains(e.ContentMD, "Hola") {
		t.Fatalf("body not parsed: %q", e.ContentMD)
	}
}

func TestParseEntryFileErrors(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"no-front-matter.md": "hello",
		"no-date.md":         "---\ntitle: x\n---\nbody\n",
		"bad-date.md":        "---\ndate: 12-16-2024\n---\nbody\n",
		"bad-draft.md":       "---\ndate: 2024-12-16\ndraft: maybe\n---\nbody\n",
		"unknown-key.md":     "---\ndate: 2024-12-16\nfoo: bar\n---\nbody\n",
	}
	for name, content := range cases {
		path := filepath.Join(dir, name)
		writeTestFile(t, path, content)
		if _, err := parseEntryFile(path); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestParseEntryDateFormats(t *testing.T) {
	cases := []string{
		"2024-12-16",
		"2024-12-16T10:14:01Z",
		"2024-12-16 10:14:01",
		"2024-12-16T10:14:01",
	}
	for _, c := range cases {
		if _, err := parseEntryDate(c); err != nil {
			t.Errorf("parseEntryDate(%q): %v", c, err)
		}
	}
	if _, err := parseEntryDate("Thu, 16 Jan 2025 10:14:01 +0000"); err == nil {
		t.Error("RFC2822 date should not be accepted as the entry date format")
	}
}

func TestToSlug(t *testing.T) {
	cases := map[string]string{
		"Hablemos de Serial Experiments Lain": "hablemos-de-serial-experiments-lain",
		"  ¡Hola, mundo!  ":                   "hola-mundo",
		"'quotes' and /slashes\\":             "quotes-and-slashes",
		"---":                                 "post",
	}
	for in, want := range cases {
		if got := toSlug(in); got != want {
			t.Errorf("toSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestConfig(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, configFileName), `
# comment
url = "https://example.com/blog"
title = "Mi blog"
description = "Hola"
author = "Olivia"
icon = "https://example.com/icon.png"
language = "es"
output = "dist"
ugly_urls = true
hatsu = "https://hatsu.example.com/"
hatsu_aliases = "carol"
hatsu_banner_image = "https://example.com/banner.png"
`)
	cfg, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.URL != "https://example.com/blog/" {
		t.Fatalf("url = %q", cfg.URL)
	}
	if cfg.Title != "Mi blog" || cfg.Description != "Hola" || cfg.Author != "Olivia" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.Output != "dist" || !cfg.UglyURLs || cfg.Hatsu != "https://hatsu.example.com" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.Icon != "https://example.com/icon.png" || cfg.Language != "es" ||
		cfg.HatsuAliases != "carol" || cfg.HatsuBannerImage != "https://example.com/banner.png" {
		t.Fatalf("unexpected config: %+v", cfg)
	}

	bad := []string{
		`url = "not a url"`,
		`url = "https://example.com/"` + "\noutput = \"../outside\"",
		`url = "https://example.com/"` + "\noutput = \"content/site\"",
		`url = "https://example.com/"` + "\nunknown = \"x\"",
		`url = "https://example.com/"` + "\nhatsu = \"nope\"",
		`url = "https://example.com/"` + "\nicon = \"not a url\"",
		`url = "https://example.com/"` + "\nhatsu_aliases = \"carol\"",
		`url = "https://example.com/"` + "\nhatsu = \"https://hatsu.example.com\"\nhatsu_aliases = \"@carol\"",
		`url = "https://example.com/"` + "\nhatsu = \"https://hatsu.example.com\"\nhatsu_banner_image = \"nope\"",
		`url = "https://example.com/"` + "\nhatsu_banner_image = \"https://example.com/banner.png\"",
	}
	for _, c := range bad {
		d := t.TempDir()
		writeTestFile(t, filepath.Join(d, configFileName), c)
		if _, err := LoadConfig(d); err == nil {
			t.Errorf("expected config error for:\n%s", c)
		}
	}
}

func TestBuildSitePrettyAndHatsu(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, configFileName), `
url = "https://example.com/blog/"
title = "Blog de prueba"
description = "Desc"
author = "Olivia"
icon = "https://example.com/icon.png"
language = "es"
hatsu = "https://hatsu.example.com"
hatsu_aliases = "carol"
hatsu_banner_image = "https://example.com/banner.png"
`)
	writeTestFile(t, filepath.Join(dir, "templates", "index.html"), indexTemplate)
	writeTestFile(t, filepath.Join(dir, "templates", "post.html"),
		postTemplate+`{{if .NoticeURL}}<div data-notice="{{.NoticeURL}}"></div>{{end}}`)
	writeTestFile(t, filepath.Join(dir, "content", "gatos.md"), `---
title: Gatos <script>alert(1)</script>
date: 2024-12-16T09:35:40Z
tags: gatos, miau
summary: Resumen manual
draft: false
---
Hola **mundo**

![foto](img/foto.png)

[absoluto](https://example.org)

[ancla](#hola)
`)
	writeTestFile(t, filepath.Join(dir, "content", "borrador.md"), `---
title: Borrador
date: 2024-12-17
draft: true
---
No debe salir.
`)
	writeTestFile(t, filepath.Join(dir, "static", "style.css"), "body{}")
	writeTestFile(t, filepath.Join(dir, "public", "obsoleto.html"), "viejo")

	cfg, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := BuildSite(dir, cfg); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(dir, "public", "obsoleto.html")); !os.IsNotExist(err) {
		t.Fatal("stale output file should be removed")
	}
	if _, err := os.Stat(filepath.Join(dir, "public", "borrador", "index.html")); !os.IsNotExist(err) {
		t.Fatal("draft should not be built")
	}
	if _, err := os.Stat(filepath.Join(dir, "public", "style.css")); err != nil {
		t.Fatalf("static file not copied: %v", err)
	}

	postPath := filepath.Join(dir, "public", "gatos", "index.html")
	postHTML, err := os.ReadFile(postPath)
	if err != nil {
		t.Fatal(err)
	}
	post := string(postHTML)
	pageURL := "https://example.com/blog/gatos/"
	if !strings.Contains(post, `rel="canonical" href="`+pageURL+`"`) {
		t.Errorf("missing canonical URL in post:\n%s", post)
	}
	if !strings.Contains(post, `<link rel="alternate" type="application/activity+json" href="https://hatsu.example.com/posts/`+pageURL+`"/>`) {
		t.Errorf("missing ActivityPub alternate link in post:\n%s", post)
	}
	if !strings.Contains(post, "Gatos &lt;script&gt;") || strings.Contains(post, "<script>alert(1)") {
		t.Errorf("title was not HTML-escaped:\n%s", post)
	}
	if !strings.Contains(post, `<a href="../">home</a>`) {
		t.Errorf("missing pretty home link:\n%s", post)
	}

	indexHTML, err := os.ReadFile(filepath.Join(dir, "public", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	index := string(indexHTML)
	if !strings.Contains(index, `rel="alternate" type="application/feed+json" href="https://example.com/blog/feed.json"`) {
		t.Errorf("missing JSON feed discovery link:\n%s", index)
	}
	if !strings.Contains(index, `href="gatos/"`) {
		t.Errorf("missing pretty post link:\n%s", index)
	}
	if strings.Contains(index, "Borrador") {
		t.Errorf("draft title leaked into index:\n%s", index)
	}

	var feed struct {
		Version     string `json:"version"`
		HomePageURL string `json:"home_page_url"`
		FeedURL     string `json:"feed_url"`
		Icon        string `json:"icon"`
		Language    string `json:"language"`
		Hatsu       *struct {
			About       string `json:"about"`
			Aliases     string `json:"aliases"`
			BannerImage string `json:"banner_image"`
		} `json:"_hatsu"`
		Items []struct {
			ID            string   `json:"id"`
			URL           string   `json:"url"`
			Title         string   `json:"title"`
			Summary       string   `json:"summary"`
			ContentHTML   string   `json:"content_html"`
			DatePublished string   `json:"date_published"`
			Tags          []string `json:"tags"`
		} `json:"items"`
	}
	feedData, err := os.ReadFile(filepath.Join(dir, "public", "feed.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(feedData, &feed); err != nil {
		t.Fatal(err)
	}
	if feed.Version != "https://jsonfeed.org/version/1.1" || feed.FeedURL != "https://example.com/blog/feed.json" {
		t.Fatalf("unexpected feed metadata: %+v", feed)
	}
	if feed.Icon != "https://example.com/icon.png" || feed.Language != "es" {
		t.Fatalf("unexpected feed icon/language: %+v", feed)
	}
	if feed.Hatsu == nil || feed.Hatsu.About != hatsuExtensionAbout ||
		feed.Hatsu.Aliases != "carol" || feed.Hatsu.BannerImage != "https://example.com/banner.png" {
		t.Fatalf("unexpected _hatsu extension: %+v", feed.Hatsu)
	}
	if len(feed.Items) != 1 {
		t.Fatalf("expected 1 feed item, got %d", len(feed.Items))
	}
	item := feed.Items[0]
	if item.ID != pageURL || item.URL != pageURL {
		t.Fatalf("feed item ID/URL mismatch: %q %q", item.ID, item.URL)
	}
	if item.DatePublished != "2024-12-16T09:35:40Z" {
		t.Errorf("date_published = %q", item.DatePublished)
	}
	if item.Summary != "Resumen manual" {
		t.Errorf("summary = %q", item.Summary)
	}
	if !strings.Contains(item.ContentHTML, `src="https://example.com/blog/gatos/img/foto.png"`) {
		t.Errorf("relative image not absolutized in feed content: %s", item.ContentHTML)
	}
	if !strings.Contains(item.ContentHTML, `href="https://example.org"`) || !strings.Contains(item.ContentHTML, `href="#hola"`) {
		t.Errorf("absolute/anchor links mangled in feed content: %s", item.ContentHTML)
	}
	notice := "https://hatsu.example.com/notice/" + base64.RawURLEncoding.EncodeToString([]byte(pageURL))
	if !strings.Contains(post, `data-notice="`+notice+`"`) {
		t.Errorf("missing NoticeURL in post:\n%s", post)
	}

	rssData, err := os.ReadFile(filepath.Join(dir, "public", "rss.xml"))
	if err != nil {
		t.Fatal(err)
	}
	rss := string(rssData)
	for _, want := range []string{
		`<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">`,
		`<language>es</language>`,
		`<guid isPermaLink="true">` + pageURL + `</guid>`,
		`<pubDate>Mon, 16 Dec 2024 09:35:40 +0000</pubDate>`,
		`<atom:link href="https://example.com/blog/rss.xml" rel="self" type="application/rss+xml">`,
	} {
		if !strings.Contains(rss, want) {
			t.Errorf("RSS missing %q:\n%s", want, rss)
		}
	}
}

func TestBuildSiteUglyURLs(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, configFileName), `
url = "https://example.com/blog/"
title = "Blog"
ugly_urls = true
`)
	writeTestFile(t, filepath.Join(dir, "templates", "index.html"), indexTemplate)
	writeTestFile(t, filepath.Join(dir, "templates", "post.html"), postTemplate)
	writeTestFile(t, filepath.Join(dir, "content", "gatos.md"), `---
title: Gatos
date: 2024-12-16
---
Hola
`)
	cfg, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := BuildSite(dir, cfg); err != nil {
		t.Fatal(err)
	}
	pageURL := "https://example.com/blog/gatos.html"
	postData, err := os.ReadFile(filepath.Join(dir, "public", "gatos.html"))
	if err != nil {
		t.Fatal(err)
	}
	post := string(postData)
	if !strings.Contains(post, `rel="canonical" href="`+pageURL+`"`) {
		t.Errorf("missing canonical URL:\n%s", post)
	}
	if !strings.Contains(post, `<a href="index.html">home</a>`) {
		t.Errorf("missing ugly home link:\n%s", post)
	}
	if strings.Contains(post, "activity+json") {
		t.Error("Hatsu link must not be rendered when hatsu is not configured")
	}
	if _, err := os.Stat(filepath.Join(dir, "public", "gatos", "index.html")); !os.IsNotExist(err) {
		t.Error("pretty path should not exist with ugly_urls = true")
	}
	indexData, err := os.ReadFile(filepath.Join(dir, "public", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(indexData), `href="gatos.html"`) {
		t.Errorf("missing ugly post link in index:\n%s", indexData)
	}
	feedData, err := os.ReadFile(filepath.Join(dir, "public", "feed.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(feedData), `"url": "`+pageURL+`"`) {
		t.Errorf("feed item URL mismatch:\n%s", feedData)
	}
	if strings.Contains(string(feedData), `"_hatsu"`) {
		t.Errorf("_hatsu extension must not be emitted without hatsu config:\n%s", feedData)
	}
}

func TestExcerptFromHTML(t *testing.T) {
	got := excerptFromHTML("<p>Hola <strong>mundo</strong> &amp; compañía</p>", 100)
	if got != "Hola mundo & compañía" {
		t.Errorf("excerpt = %q", got)
	}
	long := excerptFromHTML("<p>uno dos tres cuatro cinco seis siete ocho nueve diez</p>", 20)
	if len([]rune(long)) > 21 || !strings.HasSuffix(long, "…") {
		t.Errorf("truncated excerpt = %q", long)
	}
}

func TestPostPaths(t *testing.T) {
	file, rel := postPaths("a b", false)
	if file != filepath.Join("a b", "index.html") || rel != "a%20b/" {
		t.Errorf("pretty paths = %q, %q", file, rel)
	}
	file, rel = postPaths("a b", true)
	if file != "a b.html" || rel != "a%20b.html" {
		t.Errorf("ugly paths = %q, %q", file, rel)
	}
}
