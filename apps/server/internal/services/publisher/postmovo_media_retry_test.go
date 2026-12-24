package publisher

import (
	"errors"
	"testing"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/platform"
	"github.com/stretchr/testify/require"
)

func TestAFailureBeforeTheUploadNeverBlocksTheFile(t *testing.T) {
	t.Parallel()
	for name, err := range map[string]error{
		"no connection":   &platform.TransportError{Kind: platform.TransportFailureConnection},
		"busy":            &platform.HTTPError{StatusCode: 503},
		"too many":        &platform.HTTPError{StatusCode: 429},
		"signed out":      &platform.HTTPError{StatusCode: 401},
		"quota for today": &platform.HTTPError{StatusCode: 403, Code: "youtube:daily_upload_quota_exceeded"},
	} {
		require.True(t, mediaNeverAccepted(deliveryfailure.Classify(err)), name)
	}
	for name, err := range map[string]error{
		"refused": &platform.HTTPError{StatusCode: 400},
		"unknown": errors.New("unexpected answer"),
	} {
		require.False(t, mediaNeverAccepted(deliveryfailure.Classify(err)), name)
	}
}
