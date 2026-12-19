package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"time"
)

const hatsuExtensionAbout = "https://github.com/importantimport/hatsu/issues/1"

type jsonFeed struct {
	Version     string           `json:"version"`
	Title       string           `json:"title"`
	HomePageURL string           `json:"home_page_url"`
	FeedURL     string           `json:"feed_url"`
	Description string           `json:"description,omitempty"`
	Icon        string           `json:"icon,omitempty"`
	Language    string           `json:"language,omitempty"`
	Authors     []jsonFeedAuthor `json:"authors"`
	Hatsu       *jsonFeedHatsu   `json:"_hatsu,omitempty"`
	Items       []jsonFeedItem   `json:"items"`
}

type jsonFeedAuthor struct {
	Name string `json:"name"`
}

type jsonFeedHatsu struct {
	About       string `json:"about,omitempty"`
	Aliases     string `json:"aliases,omitempty"`
	BannerImage string `json:"banner_image,omitempty"`
}

type jsonFeedItem struct {
	ID            string   `json:"id"`
	URL           string   `json:"url"`
	Title         string   `json:"title"`
	Summary       string   `json:"summary,omitempty"`
	ContentHTML   string   `json:"content_html"`
	DatePublished string   `json:"date_published"`
	Tags          []string `json:"tags,omitempty"`
}

func buildJSONFeed(site SiteInfo, entries []feedEntry) ([]byte, error) {
	author := site.Author
	if author == "" {
		author = site.Title
	}
	feed := jsonFeed{
		Version:     "https://jsonfeed.org/version/1.1",
		Title:       site.Title,
		HomePageURL: site.URL,
		FeedURL:     site.FeedURL,
		Description: site.Description,
		Icon:        site.Icon,
		Language:    site.Language,
		Authors:     []jsonFeedAuthor{{Name: author}},
		Items:       make([]jsonFeedItem, 0, len(entries)),
	}
	if site.Hatsu != "" {
		feed.Hatsu = &jsonFeedHatsu{
			About:       hatsuExtensionAbout,
			Aliases:     site.HatsuAliases,
			BannerImage: site.HatsuBannerImage,
		}
	}
	for _, e := range entries {
		feed.Items = append(feed.Items, jsonFeedItem{
			ID:            e.URL,
			URL:           e.URL,
			Title:         e.Title,
			Summary:       e.Summary,
			ContentHTML:   e.HTML,
			DatePublished: e.Date.UTC().Format(time.RFC3339),
			Tags:          e.Tags,
		})
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(feed); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type rssFeed struct {
	XMLName   xml.Name   `xml:"rss"`
	Version   string     `xml:"version,attr"`
	XmlnsAtom string     `xml:"xmlns:atom,attr"`
	Channel   rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string        `xml:"title"`
	Link        string        `xml:"link"`
	Description string        `xml:"description"`
	Language    string        `xml:"language,omitempty"`
	AtomLink    rssAtomLink   `xml:"atom:link"`
	Items       []rssFeedItem `xml:"item"`
}

type rssAtomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type rssGUID struct {
	IsPermaLink string `xml:"isPermaLink,attr"`
	Value       string `xml:",chardata"`
}

type rssFeedItem struct {
	Title       string   `xml:"title"`
	Link        string   `xml:"link"`
	GUID        rssGUID  `xml:"guid"`
	PubDate     string   `xml:"pubDate"`
	Description string   `xml:"description"`
	Categories  []string `xml:"category,omitempty"`
}

func buildRSSFeed(site SiteInfo, entries []feedEntry) ([]byte, error) {
	channel := rssChannel{
		Title:       site.Title,
		Link:        site.URL,
		Description: site.Description,
		Language:    site.Language,
		AtomLink: rssAtomLink{
			Href: site.RSSURL,
			Rel:  "self",
			Type: "application/rss+xml",
		},
		Items: make([]rssFeedItem, 0, len(entries)),
	}
	for _, e := range entries {
		channel.Items = append(channel.Items, rssFeedItem{
			Title: e.Title,
			Link:  e.URL,
			GUID: rssGUID{
				IsPermaLink: "true",
				Value:       e.URL,
			},
			PubDate:     e.Date.UTC().Format(time.RFC1123Z),
			Description: e.HTML,
			Categories:  e.Tags,
		})
	}
	feed := rssFeed{
		Version:   "2.0",
		XmlnsAtom: "http://www.w3.org/2005/Atom",
		Channel:   channel,
	}
	data, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return nil, err
	}
	out := append([]byte(xml.Header), data...)
	return append(out, '\n'), nil
}
