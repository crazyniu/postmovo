package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type allPagesContext struct{}

// WithAllPages makes a list read with this context follow every page. The
// result looks like one page that holds everything.
func WithAllPages(ctx context.Context) context.Context {
	return context.WithValue(ctx, allPagesContext{}, true)
}

func allPages(ctx context.Context) bool {
	all, _ := ctx.Value(allPagesContext{}).(bool)
	return all
}

const pageAttempts = 4

var pageRetryDelay = time.Second

// pageLists are the fields a list answer keeps its items in, with the field
// that names the next page.
var pageLists = []struct{ items, next string }{
	{"publications", "publication_next_cursor"}, {"items", "next_cursor"}, {"options", "next_cursor"}, {"media", ""}, {"links", ""},
}

func (c *Client) getAllPages(ctx context.Context, path string, out any) (*responseMeta, error) {
	address, err := url.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path %s: %w", path, err)
	}
	query := address.Query()
	offset, _ := strconv.Atoi(query.Get("offset"))
	// Feed items use a fixed-size offset page without a total or cursor. The
	// generic API command may omit offset, whose server default is zero.
	offsetWithoutTotal := query.Has("offset") || address.Path == "/api/v1/feeds/items"
	var object map[string]json.RawMessage
	field, meta := "", (*responseMeta)(nil)
	items, seen := []json.RawMessage{}, map[string]bool{}
	for {
		address.RawQuery = query.Encode()
		var raw json.RawMessage
		if meta, err = c.getPage(ctx, address.String(), &raw); err != nil {
			return nil, err
		}
		var page map[string]json.RawMessage
		var found []json.RawMessage
		next, total := "", -1
		if json.Unmarshal(raw, &found) == nil {
			next = meta.Header.Get("X-Next-Cursor")
		} else {
			if err := json.Unmarshal(raw, &page); err != nil {
				return nil, &interruptedResponse{fmt.Errorf("decode response: %w", err)}
			}
			for _, list := range pageLists {
				if _, exists := page[list.items]; !exists || json.Unmarshal(page[list.items], &found) != nil {
					continue
				}
				field = list.items
				_ = json.Unmarshal(page[list.next], &next)
				_ = json.Unmarshal(page["total"], &total)
				break
			}
			if object == nil {
				object = page
			}
			if field == "" {
				return meta, json.Unmarshal(raw, out) // not a list
			}
		}
		// A list may grow while it is read; what moved to a later page is one item.
		added := 0
		for _, item := range found {
			if key := pageItemKey(item); !seen[key] {
				seen[key] = true
				items = append(items, item)
				added++
			}
		}
		if next != "" {
			if next == query.Get("cursor") {
				return nil, errors.New("the server repeated a page of this list")
			}
			query.Set("cursor", next)
			query.Del("offset")
			continue
		}
		// Lists without a cursor count from an offset, with or without a total.
		offset += len(found)
		byOffset := query.Get("cursor") == "" && (total >= 0 || offsetWithoutTotal)
		if !byOffset || added == 0 || total >= 0 && offset >= total {
			break
		}
		query.Set("offset", strconv.Itoa(offset))
	}
	var merged any = items
	if object != nil {
		list, err := json.Marshal(items)
		if err != nil {
			return nil, err
		}
		object[field] = list
		delete(object, "next_cursor")
		delete(object, "publication_next_cursor")
		if _, exists := object["has_more"]; exists {
			object["has_more"] = json.RawMessage("false")
		}
		merged = object
	}
	data, err := json.Marshal(merged)
	if err != nil {
		return nil, err
	}
	return meta, json.Unmarshal(data, out)
}

// getPage reads one page. A long list must not fail as a whole because the
// request limit or the connection stopped one of its pages.
func (c *Client) getPage(ctx context.Context, path string, raw *json.RawMessage) (*responseMeta, error) {
	for attempt := 1; ; attempt++ {
		meta, err := c.sendOnce(ctx, http.MethodGet, path, nil, raw)
		if err == nil || attempt == pageAttempts {
			return meta, err
		}
		wait := time.Duration(attempt) * pageRetryDelay
		var answer *Error
		if errors.As(err, &answer) && answer.StatusCode == http.StatusTooManyRequests {
			if answer.RetryAfter > time.Minute {
				return nil, err
			}
			wait = max(wait, answer.RetryAfter)
		} else if !Interrupted(err) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, err
		case <-time.After(wait):
		}
	}
}

func pageItemKey(item json.RawMessage) string {
	var named struct {
		ID            string `json:"id"`
		PublicationID string `json:"publication_id"`
	}
	if json.Unmarshal(item, &named) == nil {
		if named.ID != "" {
			return named.ID
		}
		if named.PublicationID != "" {
			return named.PublicationID
		}
	}
	return string(item)
}
