package handlers

import (
	"slices"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

// PostMovo fork: some networks fetch a post's files from an address on the
// internet. The files of a channel that signs in on PostMovo's cloud are sent
// there first, so for such a channel a server at home needs no such address.

func filesForChannel(account models.SocialAccount, media []capabilities.MediaItem) []capabilities.MediaItem {
	if !platform.ConnectedThroughPostMovo(account.Platform, account.CapabilityState) {
		return media
	}
	media = slices.Clone(media)
	for i := range media {
		media[i].PublicURLReady = true
	}
	return media
}

func segmentsForChannel(account models.SocialAccount, segments []capabilities.ResolveSegment) []capabilities.ResolveSegment {
	segments = slices.Clone(segments)
	for i := range segments {
		segments[i].Media = filesForChannel(account, segments[i].Media)
	}
	return segments
}
