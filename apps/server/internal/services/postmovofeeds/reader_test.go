package postmovofeeds

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// readerWith answers every request with respond. IP literals keep the address
// checks free of DNS.
func readerWith(respond func(*http.Request) *http.Response) (*HTTPReader, *int) {
	calls := 0
	reader := NewHTTPReader()
	reader.client = &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		response := respond(req)
		response.Request = req
		return response, nil
	})}
	return reader, &calls
}

func feedResponse(status int, body io.Reader, header http.Header) *http.Response {
	return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(body)}
}

func TestReadFeedParsesItems(t *testing.T) {
	t.Parallel()
	reader, _ := readerWith(func(*http.Request) *http.Response {
		return feedResponse(http.StatusOK, strings.NewReader(`<rss version="2.0"><channel><title> Dev news </title><link>https://devs.example</link>
<item><title>First</title><link>https://devs.example/1</link><description>&lt;p&gt;Hello&lt;/p&gt;</description><pubDate>Tue, 01 Dec 2026 09:00:00 GMT</pubDate></item>
</channel></rss>`), http.Header{})
	})
	document, err := reader.ReadFeed(t.Context(), "https://8.8.8.8/feed")
	require.NoError(t, err)
	require.Equal(t, "Dev news", document.Title)
	require.Equal(t, "https://devs.example", document.SiteURL)
	require.Len(t, document.Items, 1)
	require.Equal(t, "https://devs.example/1", document.Items[0].GUID, "an item without a GUID is known by its link")
	require.Equal(t, "Hello", document.Items[0].Excerpt)
	require.Equal(t, 2026, document.Items[0].PublishedAt.Year())
}

func TestReadFeedKeepsOnlyWebLinks(t *testing.T) {
	t.Parallel()
	reader, _ := readerWith(func(*http.Request) *http.Response {
		return feedResponse(http.StatusOK, strings.NewReader(`<rss version="2.0"><channel><title>Links</title><link>/blog/</link>
<item><title>Relative</title><guid>1</guid><link>first-post</link></item>
<item><title>Script</title><guid>2</guid><link>javascript:alert(1)</link></item>
<item><title>None</title><pubDate>Tue, 01 Dec 2026 09:00:00 GMT</pubDate></item>
</channel></rss>`), http.Header{})
	})
	document, err := reader.ReadFeed(t.Context(), "https://8.8.8.8/feed.xml")
	require.NoError(t, err)
	require.Equal(t, "https://8.8.8.8/blog/", document.SiteURL)
	require.Len(t, document.Items, 3)
	require.Equal(t, "https://8.8.8.8/blog/first-post", document.Items[0].URL)
	require.Empty(t, document.Items[1].URL)
	require.Empty(t, document.Items[2].URL)
	require.Equal(t, "None\nTue, 01 Dec 2026 09:00:00 GMT", document.Items[2].GUID, "PostgreSQL stores no NUL in a key")
}

func TestNewestItemsGoByDateNotByFeedOrder(t *testing.T) {
	t.Parallel()
	day := func(day int) *time.Time {
		date := time.Date(2026, 12, day, 9, 0, 0, 0, time.UTC)
		return &date
	}
	entries := []FeedEntry{{GUID: "oldest", PublishedAt: day(1)}, {GUID: "middle", PublishedAt: day(2)}, {GUID: "undated"}, {GUID: "newest", PublishedAt: day(3)}}
	kept := newestItems(entries, 3)
	require.Len(t, kept, 3)
	require.Equal(t, []string{"undated", "newest", "middle"}, []string{kept[0].GUID, kept[1].GUID, kept[2].GUID})
	require.Equal(t, "oldest", entries[0].GUID, "the document keeps its order")
}

func TestReadFeedRefusesPrivateAddresses(t *testing.T) {
	t.Parallel()
	reader, calls := readerWith(func(_ *http.Request) *http.Response {
		return feedResponse(http.StatusFound, http.NoBody, http.Header{"Location": []string{"http://10.0.0.5/feed"}})
	})
	_, err := reader.ReadFeed(t.Context(), "http://10.0.0.5/feed")
	require.ErrorContains(t, err, "private or local address")
	require.Zero(t, *calls)

	_, err = reader.ReadFeed(t.Context(), "https://8.8.8.8/feed")
	require.ErrorContains(t, err, "feed could not be reached")
	require.Equal(t, 1, *calls, "a redirect to a private address is refused before the second request")
}

func TestReadFeedLimitsRedirectsAndSize(t *testing.T) {
	t.Parallel()
	reader, calls := readerWith(func(*http.Request) *http.Response {
		return feedResponse(http.StatusFound, http.NoBody, http.Header{"Location": []string{"https://8.8.8.8/again"}})
	})
	_, err := reader.ReadFeed(t.Context(), "https://8.8.8.8/feed")
	require.ErrorContains(t, err, "feed could not be reached")
	require.Equal(t, 1+maxFeedRedirects, *calls)

	reader, _ = readerWith(func(*http.Request) *http.Response {
		return feedResponse(http.StatusOK, bytes.NewReader(make([]byte, maxFeedBytes+1)), http.Header{})
	})
	_, err = reader.ReadFeed(t.Context(), "https://8.8.8.8/feed")
	require.ErrorContains(t, err, "2 MB response limit")
}

func TestFeedExcerptKeepsShortPlainText(t *testing.T) {
	t.Parallel()
	require.Equal(t, "New levels and a hint system.", feedExcerpt("<p>New levels\n\n  and a <b>hint</b> system.</p><script>alert(1)</script>"))

	long := feedExcerpt("<p>" + strings.Repeat("é", 400) + "</p>")
	require.True(t, strings.HasSuffix(long, "…"))
	require.LessOrEqual(t, len(long), maxFeedExcerptBytes+len("…"))
	require.True(t, strings.ToValidUTF8(long, "") == long, "a cut never splits a character")
}
