package postmovofeeds

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/mmcdole/gofeed"

	"github.com/openpost/backend/internal/netguard"
	"github.com/openpost/backend/internal/textutil"
)

const (
	maxFeedBytes        = 2 * 1024 * 1024
	maxFeedTitleBytes   = 20000
	maxFeedExcerptBytes = 600
	// maxFeedKeyBytes stays well below the 2,704 bytes PostgreSQL can index.
	maxFeedKeyBytes = 1024
	// maxFeedRedirects follows four redirects and refuses the fifth.
	maxFeedRedirects = 4
)

// HTTPReader reads feeds from public addresses only: netguard checks the
// address, every redirect and the address each connection dials.
type HTTPReader struct {
	policy netguard.URLPolicy
	client *http.Client
}

func NewHTTPReader() *HTTPReader {
	policy := netguard.URLPolicy{Label: "feed", AllowedSchemes: []string{"https", "http"}}
	return &HTTPReader{policy: policy, client: netguard.NewHTTPClient(25*time.Second, policy)}
}

// FeedDocument is a feed's title, site and items in the order the feed lists
// them. Its links are web addresses or empty.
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

// ReadFeed fetches and parses the feed at address.
func (r *HTTPReader) ReadFeed(ctx context.Context, address string) (FeedDocument, error) {
	data, err := r.fetch(ctx, address)
	if err != nil {
		return FeedDocument{}, err
	}
	feed, err := gofeed.NewParser().ParseString(string(data))
	if err != nil {
		return FeedDocument{}, errors.New("this address did not return a readable RSS or Atom feed")
	}
	site := webLink(address, feed.Link)
	base := site
	if base == "" {
		base = address
	}
	document := FeedDocument{Title: feedTitle(feed.Title), SiteURL: site}
	for _, item := range feed.Items {
		body := item.Description
		if body == "" {
			body = item.Content
		}
		entry := FeedEntry{GUID: feedKey(item), Title: feedTitle(item.Title), Excerpt: feedExcerpt(body), URL: webLink(base, item.Link)}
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

func (r *HTTPReader) fetch(ctx context.Context, address string) ([]byte, error) {
	remote, err := url.Parse(address)
	if err != nil || remote.User != nil {
		return nil, errors.New("feed address is invalid")
	}
	if err := netguard.ValidateURL(ctx, remote, r.policy); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, remote.String(), nil)
	if err != nil {
		return nil, errors.New("feed address is invalid")
	}
	req.Header.Set("User-Agent", "PostMovo-Feeds/1.0")
	req.Header.Set("Accept", "application/atom+xml, application/rss+xml, application/xml, text/xml")
	client := *r.client
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) > maxFeedRedirects {
			return errors.New("feed redirected too many times")
		}
		return netguard.ValidateURL(next.Context(), next.URL, r.policy)
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, errors.New("feed could not be reached; check its address and try again")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("feed returned HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxFeedBytes+1))
	if err != nil {
		return nil, errors.New("feed response could not be read")
	}
	if len(data) > maxFeedBytes {
		return nil, errors.New("feed exceeds the 2 MB response limit")
	}
	return data, nil
}

// webLink completes a relative link and drops everything that is not an http or
// https address, because the app shows these links to people.
func webLink(base, link string) string {
	if strings.TrimSpace(link) == "" {
		return ""
	}
	parsedBase, err := url.Parse(base)
	if err != nil {
		return ""
	}
	resolved, err := parsedBase.Parse(strings.TrimSpace(link))
	if err != nil || resolved.Host == "" || (resolved.Scheme != "https" && resolved.Scheme != "http") {
		return ""
	}
	return resolved.String()
}

// feedKey tells an item from the feed's others at the next read. A key too long
// to index is known by its digest.
func feedKey(item *gofeed.Item) string {
	key := item.GUID
	if key == "" {
		key = item.Link
	}
	if key == "" {
		key = item.Title + "\n" + item.Published
	}
	if len(key) <= maxFeedKeyBytes {
		return key
	}
	digest := sha256.Sum256([]byte(key))
	return "sha256:" + hex.EncodeToString(digest[:])
}

func feedTitle(title string) string {
	return textutil.TruncateUTF8Bytes(strings.TrimSpace(title), maxFeedTitleBytes)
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
