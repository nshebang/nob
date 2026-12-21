# nob 🐱

nob is a small static site generator for blogs. It is fast, has no plugin
system and no theming layer: you write Markdown and plain HTML/CSS templates,
and nob writes a static site ready for any host (Neocities, GitHub Pages,
Netlify, nginx, ...).

## Installation

Grab a binary for your operating system from the
[releases page](https://github.com/nshebang/nob/releases/) and move it to a
convenient directory (for example, `~/.local/bin` if you are using Linux).

Finally, just run `nob` from your terminal and that's it!

## Features

* Plain HTML/CSS templates. No theme system: just `<link>` any stylesheets.
* Posts are Markdown files with a tiny front matter block.
* Clean URLs (directories) or ugly URLs (`.html`), your choice.
* JSON Feed 1.1 and RSS 2.0 with absolute URLs, generated automatically.
* Optional [Hatsu](https://hatsu.cli.rs/) integration for the Fediverse (nob 3.0.0+)
* Static assets copied as-is.
* No dependencies on any specific hosting provider.

## Quick start

```sh
nob create myblog -u https://example.com/
cd myblog
nob new "My first post"
nob build
```

Your site is now in `public/`. Upload that directory with whatever tool you
like, for example:

```sh
neocities push public
```

## Directory layout

```
myblog/
  nob.toml       configuration (see below)
  content/       your posts, one .md file per post
  templates/     index.html and post.html
  static/        CSS, JS, images... copied into the output as-is
  public/        generated output (safe to delete; rebuilt by `nob build`)
```

`nob build` regenerates `public/` from scratch, so stale pages disappear on
their own. You never need to edit or track generated files.

The generated `.gitignore` ignores `public/` and `nob.toml`. If you prefer to
share your site URL and settings in git, remove `nob.toml` from `.gitignore`.

## Writing posts

Create a draft with `nob new "Title"` (it opens `$VISUAL` / `$EDITOR`, or
`nano` if neither is set). The filename is the URL slug, so changing the
title does not break links. New posts are created with `draft: true`; flip it
to `false` when you are ready to publish.

```markdown
---
title: Diario de gatos
date: 2024-12-16T09:35:40Z
tags: gatos, miau
summary: Un resumen corto de la entrada.
draft: false
---

Contenido en **Markdown**.
```

* `date` is required: use `YYYY-MM-DD` or RFC 3339
  (`YYYY-MM-DDTHH:MM:SSZ`). `nob new` writes a full timestamp.
* `tags` is optional; separate tags with commas (`#` is stripped).
* `summary` is optional; it is emitted as the JSON Feed `summary`. If omitted,
  nob generates a short plain-text excerpt from the content. Hatsu builds each
  Fediverse note from the title, the summary and the post URL.
* `draft` is optional (`false` by default). Drafts are skipped by `build`.
* `title` defaults to the filename.

Markdown supports the usual extensions: tables, fenced code, footnotes
(`[^1]` with definitions and inline `^[...]` notes, with return links),
autolinking, strikethrough, sub/superscript, automatic heading IDs, block
attributes (`{#id .class}`), ordered lists that keep their starting number,
and LaTeX blocks (you need to load KaTeX or MathJax in your template to
render the math).

## Templates

Templates use Go's `html/template`; everything is HTML-escaped except
`.Content`, which is rendered Markdown.

`templates/index.html` receives:

* `.Site.Title`, `.Site.Description`, `.Site.Author`, `.Site.URL`,
  `.Site.FeedURL`, `.Site.RSSURL`, `.Site.Icon`, `.Site.Language`,
  `.Site.Hatsu`, `.Site.HatsuAliases`, `.Site.HatsuBannerImage`
* `.Posts`: each has `.Title`, `.Date`, `.URL` (absolute), `.Path` (relative),
  `.Tags`, `.TagsCSV`
* `.Root` and `.HomePath`

`templates/post.html` receives:

* `.Site` (same as above)
* `.Title`, `.Date`, `.Summary`, `.Content`, `.Tags`, `.URL` (canonical
  absolute), `.Path`
* `.Root`: prefix for static assets from this page (`../` with clean URLs,
  empty otherwise)
* `.HomePath`: relative link back to the index
* `.AS2URL` and `.NoticeURL`: only non-empty when `hatsu` is configured

The default templates include feed auto-discovery links in the index `<head>`
and, when Hatsu is configured, the ActivityPub alternate link in posts:

```html
<link rel="alternate" type="application/feed+json" href="{{.Site.FeedURL}}"/>
<link rel="alternate" type="application/rss+xml" href="{{.Site.RSSURL}}"/>
```

```html
{{if .AS2URL}}<link rel="alternate" type="application/activity+json" href="{{.AS2URL}}"/>{{end}}
```

## Configuration (`nob.toml`)

```toml
url = "https://example.com/blog/"   # required, absolute, trailing slash added
title = "Mi blog"                   # default: Blog
description = ""                    # used in feeds
author = ""                         # used in feeds, falls back to title
icon = "https://example.com/avatar.png" # optional, JSON Feed icon
language = "es"                     # optional, BCP 47 language tag
output = "public"                   # output directory, relative to blog root
ugly_urls = false                   # false => clean URLs, true => .html files
hatsu = ""                          # optional, see below
hatsu_aliases = ""                  # optional, custom Fediverse username
hatsu_banner_image = ""             # optional, Fediverse banner image URL
```

With `ugly_urls = false` (default), a post in `content/gatos.md` is written to
`public/gatos/index.html` and served at `/gatos/`. With `ugly_urls = true` it
is written to `public/gatos.html`. The clean URL approach needs no server
rewrites and works on every static host.

Static files are copied from `static/` to the root of the output. Note that
relative links in Markdown resolve against the post's URL like in a browser:
with clean URLs use `../img/foto.png` for content in `static/img/`, with ugly
URLs use `img/foto.png`.

## Feeds

`nob build` always writes:

* `public/feed.json`: JSON Feed 1.1 (preferred by Hatsu and modern readers)
* `public/rss.xml`: RSS 2.0 with `<pubDate>`, `<guid>`, `<language>` and
  categories

Both use canonical absolute URLs and resolve relative links and images inside
post HTML against the post URL, so they render correctly outside your site.
`feed.json` also includes `icon`, `language` and per-item `summary` when
configured/available.

## Hatsu / Fediverse

[Hatsu](https://hatsu.cli.rs/) is an ActivityPub bridge for static sites. Set
your Hatsu instance in `nob.toml`:

```toml
hatsu = "https://hatsu.example.com"
```

nob then gives post templates `.AS2URL` for the ActivityPub alternate link
and `.NoticeURL` (the `/notice/<base64url>` URL for backfeed/comments), and
emits the [Hatsu JSON Feed Extension](https://hatsu.cli.rs/others/json-feed-extension.html)
in `feed.json`:

```toml
hatsu = "https://hatsu.example.com"
hatsu_aliases = "myblog"                                  # custom username (FEP-4adb/FEP-2c59)
hatsu_banner_image = "https://example.com/banner.png"     # actor banner image
```

When `hatsu` is set, the feed includes `_hatsu.about` (the extension URL from
the Hatsu spec), plus `aliases` and `banner_image` if configured. Hatsu also
uses other standard feed/config fields:

* `title` → actor display name.
* `description` → actor summary/bio.
* `icon` → actor avatar.
* `language` → note language.
* Item `summary` (from the `summary:` front matter field, or an automatic
  plain-text excerpt) → note content together with the title and post URL.

The rest stays with Hatsu and your static host:

* The feed (`feed.json`, with `rss.xml` as fallback) and its auto-discovery
  links are already generated. Item `id` and `url` are identical absolute
  URLs matching the generated page URL.
* `.well-known` requests can be handled with host redirects (Netlify, Vercel,
  nginx, Caddy...) to Hatsu, or by copying the static files into
  `static/.well-known/` (they are copied to `public/`). With a custom domain
  you can also use the FEP-612d DNS TXT record
  `_apobjid.example.com TXT https://hatsu.example.com/users/example.com`.
* For comments, `.NoticeURL` can be passed to a component such as KKna or
  Mastodon Comments; nob does not inject any JavaScript by default.

Hatsu is completely optional: if `hatsu` is empty, no Fediverse markup or
`_hatsu` extension is added to your pages or feed.

## Upgrading from 2.x

Version 3.0.0 is a breaking release:

* `.nob/entries/` becomes `content/`, `.nob/templates/` becomes `templates/`,
  and `static/` is new.
* Replace `.nob/templates/my_blog_link.txt` with `nob.toml` (`url`, `title`,
  ...). The `rss.xml` template is gone: feeds are generated from config.
* Front matter keys are lowercase and there is a single `date` in ISO format;
  `DATE RFC2822` is no longer needed.
* Output goes to `public/` instead of the blog root. `--autodelete` is gone;
  stale files are removed automatically inside `public/`.
* `ugly_urls = true` restores the old `post.html` URLs.

## Q&A

### Is this project still in development?

As long as there are people pushing commits, it's active. As for me, the main
maintainer (Olivia), I'm often too busy with my life and just maintain this
whenever I can.

### Does nob support themes?

There is no theme system on purpose. You can use any CSS stylesheet by
`<link>`ing it in your HTML templates.

### Does nob support Markdown and LaTeX?

Yes, Markdown is supported with common extensions. The Markdown parser detects
LaTeX blocks too, but you need a JavaScript typesetting library such as
[KaTeX](https://katex.org/) or [MathJax](https://www.mathjax.org/) in your
template for those blocks to be rendered.

### How can I upload my blog to Neocities?

Build the site and upload `public/` with the
[Neocities CLI](https://neocities.org/cli):

```sh
nob build
neocities push public
```

### "This generator is missing a feature that Hugo already has!"

Hugo is a general-purpose site manager. nob is a deliberately small blog
generator: plain templates, Markdown, feeds and clean URLs. Features that are
not essential are left out to keep the code easy to read and maintain. If you
think something is essential, open a PR.
