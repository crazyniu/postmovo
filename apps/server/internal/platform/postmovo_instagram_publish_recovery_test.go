package platform

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Recorded on 2026-12-19: media_publish answered code 4, subcode 2207051, the
// post went live, and the container then read this status.
const instagramFailedContainerStatus = `{"id":"container-1","status":"Error: Media upload has failed","status_code":"ERROR"}`

func instagramRecoveryRequest() *PublishRequest {
	return &PublishRequest{
		Content:          "Launch image",
		PlatformMediaIDs: []string{"https://media.example/image.jpg"},
		Media:            []MediaItem{{ID: "media-1", MimeType: "image/jpeg"}},
	}
}

// instagramRecoveryGraph answers the container status, the account's recent
// media and the recovered post's timestamp, recording every request.
func instagramRecoveryGraph(t *testing.T, recentMedia string, publishedAt time.Time, requests *[]string) {
	t.Helper()
	t.Setenv("META_GRAPH_API_VERSION", "v25.0")
	original := httpClient
	t.Cleanup(func() { httpClient = original })
	httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		*requests = append(*requests, req.Method+" "+req.URL.Path)
		if req.Method != http.MethodGet {
			t.Fatalf("recovery must only read: %s %s", req.Method, req.URL.Path)
		}
		switch req.URL.Path {
		case "/v25.0/container-1":
			return jsonResponse(req, instagramFailedContainerStatus), nil
		case "/v25.0/ig-1/media":
			return jsonResponse(req, recentMedia), nil
		case "/v25.0/17965398633254342":
			return jsonResponse(req, `{"id":"17965398633254342","timestamp":"`+publishedAt.UTC().Format(instagramTimestampLayout)+`"}`), nil
		default:
			t.Fatalf("unexpected request %s %s", req.Method, req.URL.Path)
			return nil, nil
		}
	})}
}

const instagramRecentMediaWithMatch = `{"data":[{"id":"17965398633254342","caption":"Launch image","media_type":"IMAGE"},{"id":"other","caption":"Older post","media_type":"VIDEO"}]}`

func TestInstagramContainerErrorAfterPublishRecoversTheLivePost(t *testing.T) {
	var requests []string
	instagramRecoveryGraph(t, instagramRecentMediaWithMatch, time.Now().Add(-15*time.Minute), &requests)

	result, err := NewInstagramAdapter("", "", "").ResumePublish(t.Context(), "page-token", "ig-1", instagramRecoveryRequest(), "ig1:p:container-1")

	require.NoError(t, err)
	require.Equal(t, PublishSubmissionAccepted, result.SubmissionState)
	require.Equal(t, "17965398633254342", result.ExternalID)
	require.Equal(t, "ig1:p:container-1", result.ProviderReference)
}

func TestInstagramContainerErrorAfterPublishStaysFailedWithoutALivePost(t *testing.T) {
	for _, tc := range []struct {
		name        string
		recentMedia string
		publishedAt time.Time
	}{
		{"no post carries the caption", `{"data":[{"id":"other","caption":"Older post","media_type":"IMAGE"}]}`, time.Now()},
		{"the matching post is older than a container lives", instagramRecentMediaWithMatch, time.Now().Add(-25 * time.Hour)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests []string
			instagramRecoveryGraph(t, tc.recentMedia, tc.publishedAt, &requests)

			result, err := NewInstagramAdapter("", "", "").ResumePublish(t.Context(), "page-token", "ig-1", instagramRecoveryRequest(), "ig1:p:container-1")

			require.Error(t, err)
			require.Equal(t, PublishSubmissionRejected, result.SubmissionState)
			require.Equal(t, PublishRetryNever, result.RetrySafety)
			require.Empty(t, result.ExternalID)
			require.Contains(t, requests, "GET /v25.0/ig-1/media")
		})
	}
}

// A container that failed before media_publish was sent cannot have produced
// a post, so its failure stands without looking for one.
func TestInstagramContainerErrorBeforePublishDoesNotLookForAPost(t *testing.T) {
	var requests []string
	instagramRecoveryGraph(t, instagramRecentMediaWithMatch, time.Now(), &requests)

	result, err := NewInstagramAdapter("", "", "").ResumePublish(t.Context(), "page-token", "ig-1", instagramRecoveryRequest(), "ig1:f:container-1")

	require.Error(t, err)
	require.Equal(t, PublishSubmissionRejected, result.SubmissionState)
	require.Equal(t, "GET /v25.0/container-1", strings.Join(requests, ","))
}
