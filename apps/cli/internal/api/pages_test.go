package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"
)

// listServer pages through items the way the named list of the API does.
func listServer(t *testing.T, answer func(w http.ResponseWriter, query url.Values, request int)) (*Client, *int) {
	t.Helper()
	requests := new(int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests++
		if *requests > 20 {
			t.Error("the list is read forever")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		answer(w, r.URL.Query(), *requests)
	}))
	t.Cleanup(server.Close)
	return New(server.URL, "t"), requests
}

func TestAllPagesAreReadInEveryStyleOfTheAPI(t *testing.T) {
	pages := map[string]string{"": `{"id":"1"},{"id":"2"}`, "c2": `{"id":"2"},{"id":"3"}`, "c3": `{"id":"4"}`}
	next := map[string]string{"": "c2", "c2": "c3"}
	byOffset := map[string]string{"": `{"id":"1"},{"id":"2"}`, "0": `{"id":"1"},{"id":"2"}`, "2": `{"id":"3"},{"id":"4"}`}
	for _, test := range []struct {
		name, path, want string
		requests         int
		answer           func(w http.ResponseWriter, query url.Values, request int)
	}{
		{"cursor in a header", "/list?offset=0", `[{"id":"1"},{"id":"2"},{"id":"3"},{"id":"4"}]`, 3, func(w http.ResponseWriter, query url.Values, _ int) {
			cursor := query.Get("cursor")
			if cursor != "" && query.Has("offset") {
				t.Error("a cursor and an offset were sent together")
			}
			w.Header().Set("X-Next-Cursor", next[cursor])
			_, _ = fmt.Fprintf(w, "[%s]", pages[cursor])
		}},
		{"cursor in the body", "/list", `{"has_more":false,"items":[{"id":"1"},{"id":"2"},{"id":"3"},{"id":"4"}],"sync":[7]}`, 3, func(w http.ResponseWriter, query url.Values, _ int) {
			cursor := query.Get("cursor")
			_, _ = fmt.Fprintf(w, `{"items":[%s],"next_cursor":%q,"has_more":true,"sync":[7]}`, pages[cursor], next[cursor])
		}},
		{"posts of the analytics", "/list", `{"publications":[{"id":"1"},{"id":"2"},{"id":"3"},{"id":"4"}],"summary":1}`, 3, func(w http.ResponseWriter, query url.Values, _ int) {
			cursor := query.Get("cursor")
			_, _ = fmt.Fprintf(w, `{"publications":[%s],"publication_next_cursor":%q,"summary":1}`, pages[cursor], next[cursor])
		}},
		{"offset with a total", "/list", `{"media":[{"id":"1"},{"id":"2"},{"id":"3"},{"id":"4"}],"total":4}`, 2, func(w http.ResponseWriter, query url.Values, _ int) {
			_, _ = fmt.Fprintf(w, `{"media":[%s],"total":4}`, byOffset[query.Get("offset")])
		}},
		{"offset without a total", "/list?offset=0", `{"items":[{"id":"1"},{"id":"2"},{"id":"3"},{"id":"4"}]}`, 3, func(w http.ResponseWriter, query url.Values, _ int) {
			_, _ = fmt.Fprintf(w, `{"items":[%s]}`, byOffset[query.Get("offset")])
		}},
		{"one short page", "/list", `{"options":[{"id":"1"}]}`, 1, func(w http.ResponseWriter, _ url.Values, _ int) {
			_, _ = w.Write([]byte(`{"options":[{"id":"1"}]}`))
		}},
		{"not a list", "/one", `{"id":"1"}`, 1, func(w http.ResponseWriter, _ url.Values, _ int) {
			_, _ = w.Write([]byte(`{"id":"1"}`))
		}},
		{"empty list", "/list", `[]`, 1, func(w http.ResponseWriter, _ url.Values, _ int) { _, _ = w.Write([]byte(`null`)) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, requests := listServer(t, test.answer)
			var got json.RawMessage
			if err := client.GetJSON(WithAllPages(t.Context()), test.path, &got); err != nil {
				t.Fatal(err)
			}
			if string(got) != test.want || *requests != test.requests {
				t.Errorf("read %s with %d requests, want %s with %d", got, *requests, test.want, test.requests)
			}
		})
	}
}

func TestALongListSurvivesTheRequestLimitAndABrokenPage(t *testing.T) {
	pageRetryDelay = time.Millisecond
	t.Cleanup(func() { pageRetryDelay = time.Second })
	client, requests := listServer(t, func(w http.ResponseWriter, query url.Values, request int) {
		switch request {
		case 2:
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
		case 3:
			w.WriteHeader(http.StatusBadGateway)
		default:
			page, _ := strconv.Atoi(query.Get("cursor"))
			if page < 2 {
				w.Header().Set("X-Next-Cursor", strconv.Itoa(page+1))
			}
			_, _ = fmt.Fprintf(w, `[%d]`, page)
		}
	})
	var got []int
	if err := client.GetJSON(WithAllPages(t.Context()), "/list", &got); err != nil || fmt.Sprint(got) != "[0 1 2]" || *requests != 5 {
		t.Errorf("read %v with %d requests: %v", got, *requests, err)
	}

	for _, refusal := range []struct {
		status int
		after  string
	}{{http.StatusTooManyRequests, "900"}, {http.StatusForbidden, ""}} {
		client, requests = listServer(t, func(w http.ResponseWriter, _ url.Values, _ int) {
			w.Header().Set("Retry-After", refusal.after)
			w.WriteHeader(refusal.status)
		})
		var answer *Error
		if err := client.GetJSON(WithAllPages(t.Context()), "/list", &got); !errors.As(err, &answer) || answer.StatusCode != refusal.status || *requests != 1 {
			t.Errorf("status %d: %v after %d requests", refusal.status, err, *requests)
		}
	}
}

func TestARepeatedCursorStopsTheList(t *testing.T) {
	client, _ := listServer(t, func(w http.ResponseWriter, _ url.Values, _ int) {
		_, _ = w.Write([]byte(`{"items":[1],"next_cursor":"same"}`))
	})
	if err := client.GetJSON(WithAllPages(t.Context()), "/list", new(json.RawMessage)); err == nil {
		t.Error("a repeated cursor was accepted")
	}
}
