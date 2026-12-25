package handlers

import (
	"cmp"
	"context"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

// search_docs reads the published docs as one text file and searches their
// sections. The file comes from PostMovo's own site, holds no customer data and
// the question never leaves the server. While it cannot be read, the built-in
// list of pages answers.
const (
	// PublishedDocsURL is the published docs as one text file.
	PublishedDocsURL = "https://postmovo.com/docs/llms-full.txt"

	mcpDocsMaxBytes   = 8 << 20
	mcpDocsTimeout    = 5 * time.Second
	mcpDocsFresh      = 6 * time.Hour
	mcpDocsRetryAfter = 10 * time.Minute
	mcpDocsExcerpt    = 1500
)

type mcpDocsCorpus struct {
	address string
	client  *http.Client
	now     func() time.Time

	mu       sync.Mutex
	sections []mcpDocSection
	next     time.Time
}

type mcpDocSection struct {
	page, heading, path, text string
}

// SetDocsCorpus names the text file search_docs reads.
func (h *MCPHandler) SetDocsCorpus(address string) {
	h.docs = &mcpDocsCorpus{address: address, client: &http.Client{Timeout: mcpDocsTimeout}, now: time.Now}
}

// current returns the sections, reading the file again once it is old. An old
// copy is better than none, so a failed read keeps it.
func (c *mcpDocsCorpus) current(ctx context.Context) []mcpDocSection {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.now().Before(c.next) {
		return c.sections
	}
	c.next = c.now().Add(mcpDocsRetryAfter)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.address, nil)
	if err != nil {
		return c.sections
	}
	response, err := c.client.Do(request)
	if err != nil {
		return c.sections
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return c.sections
	}
	text, err := io.ReadAll(io.LimitReader(response.Body, mcpDocsMaxBytes))
	if err != nil {
		return c.sections
	}
	if sections := parseMCPDocs(string(text)); len(sections) > 0 {
		c.sections, c.next = sections, c.now().Add(mcpDocsFresh)
	}
	return c.sections
}

// parseMCPDocs splits the corpus: "### Page", a line "Source: [url](url)", then
// text with "####" sections.
func parseMCPDocs(corpus string) []mcpDocSection {
	var sections []mcpDocSection
	var title, page string
	var current *mcpDocSection
	fenced := false
	for line := range strings.SplitSeq(corpus, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
		}
		heading, isHeading := strings.CutPrefix(line, "### ")
		section, isSection := strings.CutPrefix(line, "#### ")
		switch {
		case !fenced && isHeading:
			title, page, current = strings.TrimSpace(heading), "", nil
		case !fenced && strings.HasPrefix(line, "## "):
			current = nil
		case page == "" && strings.HasPrefix(line, "Source: ["):
			page = mcpDocPath(line)
			if page != "" {
				sections = append(sections, mcpDocSection{page: title, path: page})
				current = &sections[len(sections)-1]
			}
		case page != "" && !fenced && isSection:
			section = strings.TrimSpace(section)
			sections = append(sections, mcpDocSection{page: title, heading: section, path: page + "#" + mcpDocAnchor(section)})
			current = &sections[len(sections)-1]
		case current != nil:
			current.text += line + "\n"
		}
	}
	return slices.DeleteFunc(sections, func(section mcpDocSection) bool { return strings.TrimSpace(section.text) == "" })
}

func mcpDocPath(line string) string {
	address, _, _ := strings.Cut(strings.TrimPrefix(line, "Source: ["), "]")
	parsed, err := url.Parse(address)
	if err != nil || !strings.HasPrefix(parsed.Path, "/docs") {
		return ""
	}
	return strings.TrimSuffix(strings.TrimSuffix(parsed.Path, ".md"), "/index")
}

func mcpDocAnchor(heading string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '-', r == '_':
			return unicode.ToLower(r)
		}
		return -1
	}, heading)
}

type mcpDocMatch struct {
	section mcpDocSection
	score   int
}

// search ranks sections by how many of the words they hold, then by where: a
// heading says more than a mention in the text.
func (c *mcpDocsCorpus) search(ctx context.Context, terms []string, limit int) []map[string]any {
	matches := []mcpDocMatch{}
	for _, section := range c.current(ctx) {
		page, heading, text := strings.ToLower(section.page), strings.ToLower(section.heading), strings.ToLower(section.text)
		score := 0
		for _, term := range terms {
			mentions := min(strings.Count(text, term), 3)
			if strings.Contains(heading, term) {
				mentions += 6
			}
			if strings.Contains(page, term) {
				mentions += 4
			}
			if mentions > 0 {
				score += 10 + mentions
			}
		}
		if score > 0 {
			matches = append(matches, mcpDocMatch{section: section, score: score})
		}
	}
	slices.SortStableFunc(matches, func(a, b mcpDocMatch) int { return cmp.Compare(b.score, a.score) })
	origin := strings.TrimSuffix(c.address, "/docs/llms-full.txt")
	matches = matches[:min(len(matches), limit)]
	results := make([]map[string]any, 0, len(matches))
	for _, match := range matches {
		title := match.section.page
		if match.section.heading != "" {
			title += ": " + match.section.heading
		}
		results = append(results, map[string]any{
			"title": title, "path": match.section.path, "url": origin + match.section.path,
			"snippet": mcpDocExcerpt(match.section.text),
		})
	}
	return results
}

func mcpDocExcerpt(text string) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) <= mcpDocsExcerpt {
		return string(runes)
	}
	return string(runes[:mcpDocsExcerpt]) + "…"
}
