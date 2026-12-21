# Changelog

All notable changes to nob are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [3.2.0] - 2026-12-21

### Added

- Enable the `Footnotes` (with return links), `Attributes` and
  `OrderedListStart` Markdown parser extensions, alongside the existing
  tables, fenced code, definition lists, MathJax, sub/superscript and
  automatic heading IDs, for academic-style writing.
- Footnote anchors are left untouched when resolving relative links for
  feeds.

## [3.1.0] - 2026-12-19

### Added

- Complete Hatsu JSON Feed Extension support: `_hatsu.about` (extension URL),
  `hatsu_aliases` and `hatsu_banner_image` config options emitted in
  `feed.json`.
- `icon` and `language` config options, emitted in JSON Feed (and `<language>`
  in RSS).
- Optional `summary` front matter field, emitted in JSON Feed; an automatic
  plain-text excerpt is generated when it is omitted. Hatsu uses it as note
  content.
- Post templates receive `.Summary`, and site templates receive
  `.Site.Icon`, `.Site.Language`, `.Site.HatsuAliases` and
  `.Site.HatsuBannerImage`.

### Changed

- Release workflow builds smaller static binaries with
  `CGO_ENABLED=0 -trimpath -ldflags="-s -w"`, runs the test suite before
  publishing, zips binaries at the archive root, and uses minimal
  `contents: write` permissions.

## [3.0.0] - 2026-12-19

This is a breaking release. See "Upgrading from 2.x" in the README for a
migration guide.

### Breaking

- **New project layout.** `.nob/entries/` is now `content/`,
  `.nob/templates/` is now `templates/`, and `static/` is a new directory
  copied as-is into the output.
- **Output moved to `public/`.** Generated files no longer mix with source
  files in the blog root. `nob build` regenerates the output directory from
  scratch, removing stale files automatically.
- **Configuration in `nob.toml`.** Replaces `.nob/templates/my_blog_link.txt`.
  Supports `url`, `title`, `description`, `author`, `output`, `ugly_urls` and
  optional `hatsu`. Generated blogs ignore `nob.toml` and `public/` in
  `.gitignore`.
- **New front matter format.** Lowercase keys (`title`, `date`, `tags`,
  `draft`), a single ISO date (`YYYY-MM-DD` or RFC3339), and no more
  `DATE RFC2822` field. Unknown keys and invalid dates are reported as errors.
- **Feed templates removed.** `templates/rss.xml` is no longer used; feeds are
  generated automatically.
- **`nob build --autodelete` removed.** Stale output is cleaned automatically
  inside the output directory.
- **URL style is configurable.** `ugly_urls = false` (default) writes
  `post/index.html` and serves clean URLs; `ugly_urls = true` restores the
  old `post.html` layout.
- **Host-agnostic `nob create`.** The default URL is a generic
  `https://example.com/` placeholder instead of a Neocities subdomain.

### Added

- JSON Feed 1.1 output at `feed.json` and RSS 2.0 output at `rss.xml`.
- RSS items now include `pubDate`, `guid`, `atom:link` self reference and
  post categories.
- Feed HTML resolves relative links and images against each post's canonical
  URL so content renders correctly outside the site.
- Optional [Hatsu](https://hatsu.cli.rs/) integration via the `hatsu` config
  option. Post templates receive `.AS2URL` and `.NoticeURL`; the default post
  template emits the `application/activity+json` alternate link.
- Default templates include feed auto-discovery links and post canonical URLs.
- `static/` assets are copied into the output directory.
- Post template variables `.Root` and `.HomePath`, and index template
  `.Posts` list with `.Path`, `.URL`, `.Tags` and `.TagsCSV`.
- `nob new` sets `draft: true`, uses `$VISUAL` before `$EDITOR`, and joins
  multiple words in the title.
- Unit tests for configuration, front matter, slugs, URL generation, feeds and
  Hatsu markup.

### Changed

- Rewrote the manager as a small set of files in `package main`; removed the
  `blogmngr` package and its pointer/map-heavy interfaces.
- Templates are rendered with `html/template`; titles, dates and tags are
  HTML-escaped while `.Content` is inserted as rendered HTML.
- All errors are propagated and reported with file context instead of being
  ignored or causing panics.
- Generated files use `0644` permissions instead of `0600`.
- Configuration and output paths are validated before deleting or writing
  anything.
- Slug generation now handles punctuation, accents and repeated separators.
- Minimum Go version is 1.22; deprecated `io/ioutil` usage was removed.

### Fixed

- RFC 2822 date layout used the month token instead of the day token, causing
  wrong dates, parse errors and silently overwritten posts for timestamps
  that collided in the old map keyed by timestamp.
- Front matter parsing no longer depends on line counts or fragile substring
  checks, and accepts CRLF input.
- Titles and tags can no longer inject raw HTML into generated pages.
- RSS output is always well-formed XML (no CDATA breakage on `]]>`).
- `$EDITOR` values containing arguments (for example `code --wait`) now work.
- Template errors are reported by filename instead of panicking.

### Removed

- `blogmngr` package.
- `.nob/` source directory layout and `.nob/templates/my_blog_link.txt`.
- `templates/rss.xml` template.
- `nob build --autodelete` / `-d`.
- `DATE RFC2822` front matter field.
- Unimplemented `--more` flag from `nob help` usage text.

[Unreleased]: https://github.com/nshebang/nob/compare/v3.2.0...HEAD
[3.2.0]: https://github.com/nshebang/nob/compare/v3.1.0...v3.2.0
[3.1.0]: https://github.com/nshebang/nob/compare/v3.0.0...v3.1.0
[3.0.0]: https://github.com/nshebang/nob/compare/v2.1.0...v3.0.0
