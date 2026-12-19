package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const configFileName = "nob.toml"

type Config struct {
	URL              string
	Title            string
	Description      string
	Author           string
	Output           string
	Icon             string
	Language         string
	UglyURLs         bool
	Hatsu            string
	HatsuAliases     string
	HatsuBannerImage string
}

func defaultConfig() *Config {
	return &Config{
		Title:       "Blog",
		Description: "",
		Author:      "",
		Output:      "public",
		UglyURLs:    false,
	}
}

func LoadConfig(root string) (*Config, error) {
	path := filepath.Join(root, configFileName)
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no %s found in %s (is this a nob blog?)", configFileName, root)
		}
		return nil, err
	}
	defer f.Close()

	cfg := defaultConfig()
	scanner := bufio.NewScanner(f)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, raw, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("%s:%d: expected key = value", configFileName, lineNo)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		val, err := parseConfigValue(strings.TrimSpace(raw))
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", configFileName, lineNo, err)
		}

		switch key {
		case "url":
			cfg.URL = val
		case "title":
			cfg.Title = val
		case "description":
			cfg.Description = val
		case "author":
			cfg.Author = val
		case "output":
			cfg.Output = val
		case "icon":
			cfg.Icon = val
		case "language":
			cfg.Language = val
		case "hatsu":
			cfg.Hatsu = val
		case "hatsu_aliases":
			cfg.HatsuAliases = val
		case "hatsu_banner_image":
			cfg.HatsuBannerImage = val
		case "ugly_urls":
			b, err := strconv.ParseBool(strings.ToLower(val))
			if err != nil {
				return nil, fmt.Errorf("%s:%d: ugly_urls must be true or false", configFileName, lineNo)
			}
			cfg.UglyURLs = b
		default:
			return nil, fmt.Errorf("%s:%d: unknown option %q", configFileName, lineNo, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", configFileName, err)
	}
	return cfg, nil
}

func parseConfigValue(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	if strings.HasPrefix(raw, `"`) {
		s, err := strconv.Unquote(raw)
		if err != nil {
			return "", fmt.Errorf("invalid quoted string %s", raw)
		}
		return s, nil
	}
	return raw, nil
}

func (c *Config) validate() error {
	if c.URL == "" {
		return fmt.Errorf("missing required option \"url\"")
	}
	normalized, err := normalizeSiteURL(c.URL)
	if err != nil {
		return err
	}
	c.URL = normalized

	if c.Output == "" {
		c.Output = "public"
	}
	out := filepath.Clean(c.Output)
	if out == "." || out == ".." || filepath.IsAbs(out) ||
		out == string(filepath.Separator) ||
		strings.HasPrefix(out, ".."+string(filepath.Separator)) {
		return fmt.Errorf("output must be a directory inside the blog, got %q", c.Output)
	}
	for _, protected := range []string{"content", "templates", "static", configFileName} {
		if out == protected || strings.HasPrefix(out, protected+string(filepath.Separator)) {
			return fmt.Errorf("output cannot be inside %q", protected)
		}
	}
	c.Output = out

	if c.Hatsu != "" {
		u, err := url.Parse(c.Hatsu)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("hatsu must be an absolute http(s) URL, got %q", c.Hatsu)
		}
		c.Hatsu = strings.TrimRight(c.Hatsu, "/")
	}

	if c.Icon != "" && !isHTTPURL(c.Icon) {
		return fmt.Errorf("icon must be an absolute http(s) URL, got %q", c.Icon)
	}
	c.Language = strings.TrimSpace(c.Language)
	c.HatsuAliases = strings.TrimSpace(c.HatsuAliases)
	c.HatsuBannerImage = strings.TrimSpace(c.HatsuBannerImage)

	if c.HatsuAliases != "" {
		if c.Hatsu == "" {
			return fmt.Errorf("hatsu_aliases requires \"hatsu\" to be set")
		}
		if strings.ContainsAny(c.HatsuAliases, " \t\r\n@/") {
			return fmt.Errorf("hatsu_aliases must be a bare username without spaces or @, got %q", c.HatsuAliases)
		}
	}
	if c.HatsuBannerImage != "" {
		if c.Hatsu == "" {
			return fmt.Errorf("hatsu_banner_image requires \"hatsu\" to be set")
		}
		if !isHTTPURL(c.HatsuBannerImage) {
			return fmt.Errorf("hatsu_banner_image must be an absolute http(s) URL, got %q", c.HatsuBannerImage)
		}
	}
	return nil
}

func isHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func normalizeSiteURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("url must be an absolute http(s) URL, got %q", raw)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("url must not contain a query or fragment, got %q", raw)
	}
	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	return u.String(), nil
}
