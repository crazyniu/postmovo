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
