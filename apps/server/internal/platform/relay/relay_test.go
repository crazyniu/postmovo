package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/openpost/backend/internal/inboxactivity"
	"github.com/openpost/backend/internal/platform"
	"github.com/stretchr/testify/require"
)

// loopback runs a call the way the two servers do, with JSON in between.
type loopback struct {
	adapter platform.Adapter
	channel Channel
}

func (l loopback) Relay(ctx context.Context, _, call string, input any) (json.RawMessage, error) {
	raw, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	result, err := Run(ctx, call, l.adapter, l.channel, raw)
	if err != nil {
		wire, _ := json.Marshal(FailureFrom(err, l.channel.AccessToken))
		var failure CallFailure
		if err := json.Unmarshal(wire, &failure); err != nil {
			return nil, err
		}
		return nil, failure.Err()
	}
	return json.Marshal(result)
}

type fakeNetwork struct {
	platform.Adapter
	err error
}

func (f fakeNetwork) ListAccountActivity(_ context.Context, token, accountID string, input platform.AccountActivityRequest) (platform.AccountActivityPage, error) {
	stars := 4
	return platform.AccountActivityPage{NextCursor: input.Cursor + "+", Items: []platform.AccountActivityItem{{
		Comment: platform.Comment{ID: token, AuthorID: accountID, Text: "Hello", CanReply: true},
		Kind:    "review", ObservedAt: input.Since,
		Subject: inboxactivity.EngagementSubject{Kind: "review", RemoteID: "r1", Review: &inboxactivity.ReviewContext{Stars: &stars}},
	}}}, f.err
}

func (f fakeNetwork) AccountActivitySupport() []platform.AccountActivitySupport { return nil }

func (f fakeNetwork) ResolveAccountPublishingCapabilities(_ context.Context, _ string, input platform.AccountCapabilityInput) (platform.AccountCapabilityResult, error) {
	return platform.AccountCapabilityResult{
		PostingAs: input.WorkspaceID, SettingOptions: map[string][]string{"method": {fmt.Sprint(input.Settings["method"])}},
		State: map[string]string{"kind": "business"}, AvailableFeatures: map[string]bool{"duet": false},
	}, f.err
}

func TestACallAnswersAsTheAdapterItself(t *testing.T) {
	since := time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC)
	channel := Channel{AccessToken: "network-token", WorkspaceID: "cloud-workspace", ExternalID: "location-1"}
	transport := loopback{adapter: fakeNetwork{}, channel: channel}

	request := platform.AccountActivityRequest{Feed: "reviews", Cursor: "c1", Since: since}
	got, err := Activity.Do(t.Context(), transport, "account", request)
	require.NoError(t, err)
	want, err := fakeNetwork{}.ListAccountActivity(t.Context(), channel.AccessToken, channel.ExternalID, request)
	require.NoError(t, err)
	require.Equal(t, want, got)

	capabilities, err := Capabilities.Do(t.Context(), transport, "account", platform.AccountCapabilityInput{
		WorkspaceID: "a workspace of the other server", Settings: map[string]any{"method": "UPLOAD"},
	})
	require.NoError(t, err)
	require.Equal(t, "cloud-workspace", capabilities.PostingAs, "the server holding the sign-in decides whose workspace it is")
	require.Equal(t, map[string][]string{"method": {"UPLOAD"}}, capabilities.SettingOptions)
	require.Equal(t, map[string]string{"kind": "business"}, capabilities.State)
}

func TestACallKeepsTheKindOfAnError(t *testing.T) {
	fail := func(err error) error {
		_, got := Activity.Do(t.Context(), loopback{adapter: fakeNetwork{err: err}, channel: Channel{AccessToken: "network-token"}}, "account", platform.AccountActivityRequest{})
		return got
	}

	var provider *platform.HTTPError
	err := fail(fmt.Errorf("creator info: %w", &platform.HTTPError{StatusCode: 429, Code: "busy", Subcode: "s", TraceID: "t", RetryAfter: 1500 * time.Millisecond}))
	require.ErrorAs(t, err, &provider)
	require.Equal(t, platform.HTTPError{StatusCode: 429, Code: "busy", Subcode: "s", TraceID: "t", RetryAfter: 2 * time.Second}, *provider)
	require.ErrorContains(t, err, "creator info")

	var analytics *platform.AnalyticsError
	require.ErrorAs(t, fail(platform.NewAnalyticsError(platform.AnalyticsStatusNotFound, "gone")), &analytics)
	require.Equal(t, platform.AnalyticsStatusNotFound, analytics.Status)

	for name, known := range namedErrors {
		require.ErrorIs(t, fail(fmt.Errorf("while asking: %w", known)), known, name)
	}
	require.EqualError(t, fail(errors.New("the board is full")), "the board is full")
	require.NotContains(t, fail(errors.New("GET /me?access_token=network-token failed")).Error(), "network-token")
}

func TestACallNeedsTheFeatureAndValidInput(t *testing.T) {
	_, err := Comments.Do(t.Context(), loopback{adapter: fakeNetwork{}}, "account", Post{ExternalID: "1"})
	require.ErrorIs(t, err, ErrUnsupported)
	_, err = Run(t.Context(), "activity", fakeNetwork{}, Channel{}, json.RawMessage(`{"Since":"yesterday"}`))
	require.ErrorIs(t, err, ErrInput)
	_, err = Run(t.Context(), "no-such-call", fakeNetwork{}, Channel{}, json.RawMessage(`{}`))
	require.ErrorIs(t, err, ErrUnknownCall)
}

func TestCallsPeopleCanSeeAreMarkedAsWrites(t *testing.T) {
	marked := []string{}
	for name := range runners {
		if changes, _ := Writes(name); changes {
			marked = append(marked, name)
		}
	}
	require.ElementsMatch(t, []string{
		"comment-delete", "comment-hide", "comment-reply", "comment-unhide", "post-comment", "post-delete", "publishing-option-create", "review-reply", "review-reply-delete",
	}, marked)
}
