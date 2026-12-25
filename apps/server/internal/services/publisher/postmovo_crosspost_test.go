package publisher

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

type followedChannel struct {
	*fakePublisherAdapter
	sent []string
	err  error
}

func (f *followedChannel) Crosspost(_ context.Context, settings map[string]any, externalID string) error {
	f.sent = append(f.sent, settings["channel_id"].(string)+"/"+externalID)
	return f.err
}

// The post is out before its followers hear of it, so it stays published
// whatever happens then, and is never sent twice.
func TestAPublishedMessageGoesToFollowersWhenAsked(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		settings string
		err      error
		sent     []string
	}{
		"asked":     {`{"channel_id":"news","crosspost":true}`, nil, []string{"news/message-1"}},
		"not asked": {`{"channel_id":"news"}`, nil, nil},
		"refused":   {`{"channel_id":"news","crosspost":true}`, errors.New("refused"), []string{"news/message-1"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			adapter := &followedChannel{fakePublisherAdapter: &fakePublisherAdapter{externalID: "message-1"}, err: test.err}
			srv := newPublisherLifecycleTestServer(t, adapter)
			_, err := srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("settings_json = ?", test.settings).Where("id = ?", "rendition-1").Exec(t.Context())
			require.NoError(t, err)
			require.NoError(t, srv.publishPublication(t))
			require.Equal(t, test.sent, adapter.sent)
			require.Equal(t, 1, adapter.publishCalls)
			var rendition models.Rendition
			require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = ?", "rendition-1").Scan(t.Context()))
			require.Equal(t, models.RenditionStatusPublished, rendition.Status)
		})
	}
}
