package postmovocloud

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/posttext"
	"github.com/openpost/backend/internal/services/publications"
	"github.com/openpost/backend/internal/services/publicationsource"
	"github.com/openpost/backend/internal/textcards"
)

const (
	thumbnailTime    = "thumbnail_timestamp_ms"
	textCard         = "text_card"
	longestFileCheck = 30 * time.Second
)

// sendMedia hands the cloud a file and waits until it can go out from there.
func (c *Cloud) sendMedia(ctx context.Context, workspaceID, altText string, file platform.UploadMediaRequest) (string, error) {
	var session struct {
		MediaID string       `json:"media_id"`
		Upload  uploadTarget `json:"upload"`
		Deduped bool         `json:"deduped"`
	}
	input := map[string]any{
		"workspace_id": workspaceID, "filename": file.Filename, "mime_type": file.MimeType, "size": file.Size,
		"alt_text": altText, "source": "upload", "retention_class": "temporary",
	}
	if file.SHA256 != "" {
		// The cloud skips the upload of a file it already has.
		input["client_sha256"] = file.SHA256
	}
	if _, err := c.client.do(ctx, request{method: http.MethodPost, path: "/media/upload-session", input: input}, &session); err != nil {
		return "", err
	}
	if session.MediaID == "" {
		return "", errAnswer
	}
	if !session.Deduped {
		if err := c.client.sendFile(ctx, session.Upload, file); err != nil {
			return "", err
		}
	}
	return c.awaitMedia(ctx, workspaceID, session.MediaID)
}

// awaitMedia waits for the cloud to store and examine a file, and returns the
// ID it has from then on: that of an earlier copy when the cloud finds one. A
// video is examined after its upload, and a post can't go out before that.
func (c *Cloud) awaitMedia(ctx context.Context, workspaceID, mediaID string) (string, error) {
	for wait := c.pauses[0] / 2; ; wait = min(2*wait, longestFileCheck) {
		var file struct {
			ID             string `json:"id"`
			AnalysisStatus string `json:"analysis_status"`
			AnalysisError  string `json:"analysis_error"`
		}
		answer, err := c.client.do(ctx, request{
			method: http.MethodPost, path: "/media/upload-session/" + url.PathEscape(mediaID) + "/complete",
			input: map[string]any{"workspace_id": workspaceID, "accept_pending": true},
		}, &file)
		if err != nil {
			return "", err
		}
		if file.ID != "" {
			mediaID = file.ID
		}
		if answer.status != http.StatusAccepted && file.AnalysisStatus != "pending" {
			if file.AnalysisStatus != "failed" {
				return mediaID, nil
			}
			return "", &notPublished{deliveryfailure.Failure{
				Kind: deliveryfailure.KindValidation, Code: "postmovo:file_unreadable", Action: deliveryfailure.ActionEdit,
				Message: strings.TrimSpace("PostMovo can't read one of the files. " + file.AnalysisError),
			}}
		}
		if err := pause(ctx, wait); err != nil {
			return "", err
		}
	}
}

func pause(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return newUnreachable(ctx.Err())
	case <-timer.C:
		return nil
	}
}

// attachments sends a post's files and describes them for the draft.
func (c channels) attachments(ctx context.Context, channel channelRef, post platform.ThreadPost) ([]publications.PublicationMediaInput, error) {
	media := make([]publications.PublicationMediaInput, 0, len(post.Media))
	for i, file := range post.Media {
		var item publications.PublicationMediaInput
		if i < len(post.Request.MediaAltTexts) {
			item.AltText = post.Request.MediaAltTexts[i]
		}
		if i < len(post.Request.MediaSettings) {
			settings, err := c.settings(ctx, channel, post.Request, post.Request.MediaSettings[i])
			if err != nil {
				return nil, err
			}
			item.ThumbnailTimestampMS = wholeNumber(settings[thumbnailTime])
			delete(settings, thumbnailTime)
			item.Settings = settings
		}
		var err error
		if item.MediaID, err = c.cloud.sendMedia(ctx, channel.workspaceID, item.AltText, file); err != nil {
			return nil, err
		}
		media = append(media, item)
	}
	return media, nil
}

// settings are a post's choices as the cloud takes them: files are named by
// the ID they have there, and what this server has already worked into the text
// and pictures is left out.
func (c channels) settings(ctx context.Context, channel channelRef, req *platform.PublishRequest, local map[string]any) (map[string]any, error) {
	settings := make(map[string]any, len(local))
	for key, value := range local {
		switch {
		case value == nil, strings.HasPrefix(key, textCard),
			key == posttext.SettingsKey, key == posttext.NativeSettingsKey, key == publicationsource.CaptionMentionsKey:
			continue
		case strings.HasSuffix(key, "_media_id"):
			mediaID, _ := value.(string)
			if mediaID == "" || req.OpenMedia == nil {
				continue
			}
			remoteID, err := c.sendStored(ctx, channel, req, mediaID)
			if err != nil {
				return nil, err
			}
			value = remoteID
		}
		settings[key] = value
	}
	return settings, nil
}

// postSettings also keep the cloud from drawing a text card of its own.
func (c channels) postSettings(ctx context.Context, channel channelRef, req *platform.PublishRequest) (map[string]any, error) {
	settings, err := c.settings(ctx, channel, req, req.Settings)
	if err == nil && textcards.Supported(c.network, req.OutputProfile) {
		settings[textCard] = textcards.ModeOptions[0]
	}
	return settings, err
}

func (c channels) sendStored(ctx context.Context, channel channelRef, req *platform.PublishRequest, mediaID string) (string, error) {
	file, closer, err := req.OpenMedia(ctx, mediaID)
	if err != nil {
		return "", err
	}
	defer closer.Close()
	return c.cloud.sendMedia(ctx, channel.workspaceID, "", file)
}

func wholeNumber(value any) int {
	switch number := value.(type) {
	case int:
		return number
	case int64:
		return int(number)
	case float64:
		return int(number)
	default:
		return 0
	}
}
