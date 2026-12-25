package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestKeyedWritesAreRepeatedOnlyWhenTheResultIsUnknown(t *testing.T) {
	keyedRetryDelay = time.Millisecond
	t.Cleanup(func() { keyedRetryDelay = time.Second })
	for _, test := range []struct {
		name            string
		key             string
		answers         []int
		requests, final int
	}{
		{"gateway error then success", "k1", []int{502, 200}, 2, 0},
		{"stays down", "k1", []int{503, 503, 503, 503}, 3, 503},
		{"refused", "k1", []int{422, 200}, 1, 422},
		{"rate limited", "k1", []int{429, 200}, 1, 429},
		{"no key", "", []int{502, 200}, 1, 502},
	} {
		t.Run(test.name, func(t *testing.T) {
			keys := []string{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				keys = append(keys, r.Header.Get("Idempotency-Key"))
				w.WriteHeader(test.answers[len(keys)-1])
				_, _ = w.Write([]byte(`{"id":"post-1"}`))
			}))
			defer server.Close()
			_, err := New(server.URL, "t").CreatePublication(WithRequestKey(t.Context(), test.key), CreatePublicationInput{})
			var answer *Error
			status := 0
			if errors.As(err, &answer) {
				status = answer.StatusCode
			}
			if len(keys) != test.requests || status != test.final {
				t.Fatalf("requests = %d, status = %d, want %d and %d", len(keys), status, test.requests, test.final)
			}
			for _, key := range keys {
				if key != test.key {
					t.Fatalf("keys = %q", keys)
				}
			}
		})
	}
}

func TestKeyedWriteWithTruncatedSuccessResponse(t *testing.T) {
	keyedRetryDelay = time.Millisecond
	t.Cleanup(func() { keyedRetryDelay = time.Second })
	for _, tc := range []struct {
		name, key        string
		status, attempts int
		alwaysBroken     bool
		wantInterrupted  bool
	}{
		{"lost success then recovered", "fixed-key", 200, 2, false, false},
		{"lost every success", "fixed-key", 200, 3, true, true},
		{"unkeyed write", "", 200, 1, false, true},
		{"known refusal", "fixed-key", 422, 1, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests, committed := 0, map[string]bool{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				key := r.Header.Get("Idempotency-Key")
				if key != tc.key {
					t.Errorf("key = %q, want %q", key, tc.key)
				}
				if tc.status == 200 {
					committed[key] = true
				}
				if requests == 1 || tc.alwaysBroken {
					w.Header().Set("Content-Length", "100")
					w.WriteHeader(tc.status)
					_, _ = w.Write([]byte(`{"id":"post-`))
					return
				}
				_, _ = w.Write([]byte(`{"id":"post-1"}`))
			}))
			defer server.Close()
			post, err := New(server.URL, "t").CreatePublication(WithRequestKey(t.Context(), tc.key), CreatePublicationInput{})
			if requests != tc.attempts || Interrupted(err) != tc.wantInterrupted {
				t.Errorf("requests = %d, err = %v, interrupted = %t; want %d, interrupted = %t", requests, err, Interrupted(err), tc.attempts, tc.wantInterrupted)
			}
			if tc.status == 422 {
				var answer *Error
				if !errors.As(err, &answer) || answer.StatusCode != tc.status {
					t.Errorf("known refusal not retained: %v", err)
				}
			}
			if tc.status == 200 && len(committed) != 1 {
				t.Errorf("logical commits = %d", len(committed))
			}
			if tc.name == "lost success then recovered" && (err != nil || post == nil || post.ID != "post-1") {
				t.Errorf("post = %+v, err = %v", post, err)
			}
		})
	}
}
