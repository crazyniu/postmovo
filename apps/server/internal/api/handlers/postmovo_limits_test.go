package handlers

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

type unreadLimits struct {
	platform.Adapter
	err   error
	asked *int
}

func (p unreadLimits) ResolveAccountPublishingCapabilities(context.Context, string, platform.AccountCapabilityInput) (platform.AccountCapabilityResult, error) {
	*p.asked++
	return platform.AccountCapabilityResult{}, p.err
}

type limitsToken struct {
	err   error
	asked *int
}

func (s limitsToken) GetValidAccessToken(context.Context, string) (string, error) {
	*s.asked++
	return "token", s.err
}

func TestAnOutageHoldsUpNoPost(t *testing.T) {
	const instance = "https://pixelfed.example"
	check := func(limits, token error) string {
		asked := 0
		handler := &PublicationHandler{
			providers:   map[string]platform.Adapter{"pixelfed:" + instance: unreadLimits{err: limits, asked: &asked}},
			tokenSource: limitsToken{err: token, asked: &asked},
		}
		result, problem := handler.refreshDestinationCapabilities(t.Context(), &validationDestination{
			account:   models.SocialAccount{ID: "account", Platform: "pixelfed", InstanceURL: instance},
			rendition: models.Rendition{ID: "rendition", Platform: "pixelfed"},
		})
		require.Nil(t, result)
		if token == nil {
			asked--
		}
		require.Equal(t, 1, asked)
		if problem == nil {
			return ""
		}
		require.Equal(t, "error", problem.Severity)
		return problem.Message
	}
	status := func(code int) error {
		return errors.Join(errors.New("loading Pixelfed instance configuration"), platform.NewHTTPError(code, http.Header{}, nil))
	}
	unreachable := &url.Error{Op: "Get", URL: instance, Err: &net.DNSError{IsNotFound: true}}

	require.Empty(t, check(status(530), nil))
	require.Empty(t, check(status(http.StatusTooManyRequests), nil))
	require.Empty(t, check(unreachable, nil))
	require.Empty(t, check(nil, unreachable))

	require.Equal(t, "Reconnect this channel, then publish again.", check(status(http.StatusUnauthorized), nil))
	require.Equal(t, "Reconnect this channel, then publish again.", check(nil, errors.New("invalid_grant")))
	require.Equal(t, limitsUnknown, check(status(http.StatusBadRequest), nil))
	require.Equal(t, limitsUnknown, check(errors.New("decoding instance configuration: invalid character"), nil))
	require.Equal(t, platform.TikTokPostingUnavailable.Error(), check(platform.TikTokPostingUnavailable, nil))
}
