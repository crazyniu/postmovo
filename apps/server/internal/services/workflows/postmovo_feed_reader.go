package workflows

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/mmcdole/gofeed"

	"github.com/openpost/backend/internal/textutil"
)

// PostMovo fork: Create › Feeds reads RSS and Atom through the workflow
// source reader, so feeds share its outbound address checks, redirect
// policy and response limit instead of a second fetcher.

// FeedDocument is a feed's title, site and items, newest first as published.
type FeedDocument struct {
	Title   string
	SiteURL string
	Items   []FeedEntry
}

// FeedEntry is one feed item reduced to plain text.
type FeedEntry struct {
	GUID        string
	Title       string
	Excerpt     string
	URL         string
	PublishedAt *time.Time
}

const maxFeedExcerptBytes = 600

// ReadFeed fetches and parses the feed at address.
func (s *Service) ReadFeed(ctx context.Context, address string) (FeedDocument, error) {
	data, err := s.readURL(ctx, address, "")
	if err != nil {
		return FeedDocument{}, err
	}
	feed, err := gofeed.NewParser().ParseString(string(data))
	if err != nil {
		return FeedDocument{}, errors.New("this address did not return a readable RSS or Atom feed")
	}
	if len(feed.Items) > maxSourceItems {
		return FeedDocument{}, errors.New("feed exceeds the 500 item limit")
	}
	document := FeedDocument{Title: boundedText(strings.TrimSpace(feed.Title)), SiteURL: feed.Link}
	for _, item := range feed.Items {
		key := item.GUID
		if key == "" {
			key = item.Link
		}
		if key == "" {
			key = item.Title + "\x00" + item.Published
		}
		body := item.Description
		if body == "" {
			body = item.Content
		}
		entry := FeedEntry{GUID: key, Title: boundedText(strings.TrimSpace(item.Title)), Excerpt: feedExcerpt(body), URL: item.Link}
		if item.PublishedParsed != nil {
			published := item.PublishedParsed.UTC()
			entry.PublishedAt = &published
		} else if item.UpdatedParsed != nil {
			updated := item.UpdatedParsed.UTC()
			entry.PublishedAt = &updated
		}
		document.Items = append(document.Items, entry)
	}
	return document, nil
}

// feedExcerpt keeps the text of an item's HTML, on one line, within a short bound.
func feedExcerpt(html string) string {
	text := html
	if document, err := goquery.NewDocumentFromReader(strings.NewReader(html)); err == nil {
		document.Find("script, style").Remove()
		text = document.Text()
	}
	text = strings.Join(strings.Fields(text), " ")
	if len(text) <= maxFeedExcerptBytes {
		return text
	}
	return strings.TrimSpace(textutil.TruncateUTF8Bytes(text, maxFeedExcerptBytes)) + "…"
}
