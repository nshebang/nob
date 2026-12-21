package main

import (
	stdhtml "html"
	"net/url"
	"regexp"
	"strings"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/ast"
	mdhtml "github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
)

var htmlTagRegexp = regexp.MustCompile(`<[^>]*>`)

// excerptFromHTML produces a short plain-text summary from rendered HTML.
func excerptFromHTML(rendered string, limit int) string {
	text := htmlTagRegexp.ReplaceAllString(rendered, " ")
	text = stdhtml.UnescapeString(text)
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return ""
	}
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	cut := string(runes[:limit])
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimSpace(cut) + "…"
}

// renderMarkdown converts Markdown to HTML. When absBase is non-empty, relative
// links and image sources are resolved against it, which is required for feeds
// where the HTML is rendered outside the context of the original page.
func renderMarkdown(md string, absBase string) string {
	p := parser.NewWithExtensions(parser.CommonExtensions |
		parser.AutoHeadingIDs |
		parser.SuperSubscript |
		parser.Footnotes |
		parser.Attributes |
		parser.OrderedListStart)
	doc := markdown.Parse([]byte(md), p)

	if absBase != "" {
		ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
			if !entering {
				return ast.GoToNext
			}
			switch n := node.(type) {
			case *ast.Link:
				// Footnote references store their footnote slug in Destination,
				// not a URL; rewriting them would break the anchor links.
				if n.NoteID == 0 {
					n.Destination = []byte(absoluteRef(absBase, string(n.Destination)))
				}
			case *ast.Image:
				n.Destination = []byte(absoluteRef(absBase, string(n.Destination)))
			}
			return ast.GoToNext
		})
	}

	renderer := mdhtml.NewRenderer(mdhtml.RendererOptions{
		Flags: mdhtml.CommonFlags | mdhtml.FootnoteReturnLinks,
	})
	return string(markdown.Render(doc, renderer))
}

func absoluteRef(base, ref string) string {
	if ref == "" || strings.HasPrefix(ref, "#") {
		return ref
	}
	r, err := url.Parse(ref)
	if err != nil || r.Scheme != "" {
		return ref
	}
	b, err := url.Parse(base)
	if err != nil {
		return ref
	}
	return b.ResolveReference(r).String()
}

func resolveURL(base, ref string) string {
	b, err := url.Parse(base)
	if err != nil {
		return ref
	}
	r, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	return b.ResolveReference(r).String()
}
