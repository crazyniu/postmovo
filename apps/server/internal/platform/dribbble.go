package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/gif"
	_ "image/jpeg" // decodes shots
	"image/png"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/image/draw"

	"github.com/openpost/backend/internal/providerlimits"
)

// DribbbleAdapter publishes shots.
type DribbbleAdapter struct {
	oauthNetworkApp
	apiURL string
}

func NewDribbbleAdapter(clientID, clientSecret, redirectURI string) *DribbbleAdapter {
	return &DribbbleAdapter{
		oauthNetworkApp: oauthNetworkApp{
			name: providerDribbble, clientID: clientID, clientSecret: clientSecret, redirectURI: redirectURI,
			authorizeURL: "https://dribbble.com/oauth/authorize", tokenURL: "https://dribbble.com/oauth/token",
			scopes: []string{"public", "upload"},
		},
		apiURL: "https://api.dribbble.com/v2",
	}
}

// RefreshCapability is off because Dribbble's tokens don't expire.
func (*DribbbleAdapter) RefreshCapability() RefreshCapability {
	return RefreshCapability{Supported: false, CredentialSource: RefreshCredentialNone}
}

func (d *DribbbleAdapter) GetProfile(ctx context.Context, token string) (*UserProfile, error) {
	body, err := DoRequest(ctx, http.MethodGet, d.apiURL+"/user", nil, bearerHeaders(token))
	if err != nil {
		return nil, fmt.Errorf("dribbble profile: %w", err)
	}
	var user struct {
		ID            int64  `json:"id"`
		Name          string `json:"name"`
		Login         string `json:"login"`
		AvatarURL     string `json:"avatar_url"`
		CanUploadShot *bool  `json:"can_upload_shot"`
	}
	if json.Unmarshal(body, &user) != nil || user.ID <= 0 {
		return nil, errors.New("dribbble returned no profile")
	}
	if user.CanUploadShot != nil && !*user.CanUploadShot {
		return nil, errors.New("this Dribbble account can't upload shots yet")
	}
	return oauthProfile(strconv.FormatInt(user.ID, 10), user.Login, user.Name, user.AvatarURL)
}

func (d *DribbbleAdapter) RefreshAccountMetadata(ctx context.Context, token string, _ AccountMetadataRequest) (*UserProfile, error) {
	return d.GetProfile(ctx, token)
}

func (*DribbbleAdapter) Publish(context.Context, string, string, *PublishRequest) (PublishResult, error) {
	return PublishResult{}, errors.New("a Dribbble shot needs one picture")
}

func (d *DribbbleAdapter) PublishWithMedia(ctx context.Context, token, _ string, req *PublishRequest, media []UploadMediaRequest) (PublishResult, error) {
	title, err := dribbbleTitle(req)
	if err != nil {
		return PublishResult{}, err
	}
	if len(media) != 1 {
		return PublishResult{}, errors.New("a Dribbble shot needs exactly one picture")
	}
	tags := tagList(req.Settings)
	if len(tags) > providerlimits.DribbbleMaxTags {
		return PublishResult{}, fmt.Errorf("a Dribbble shot takes at most %d tags", providerlimits.DribbbleMaxTags)
	}
	picture, mimeType, err := dribbblePicture(media[0])
	if err != nil {
		return PublishResult{}, err
	}
	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	if err := writeFormPart(writer, "image", "shot."+strings.TrimPrefix(mimeType, "image/"), mimeType, bytes.NewReader(picture)); err != nil {
		return PublishResult{}, err
	}
	fields := [][2]string{{"title", title}, {"description", req.Content}}
	for _, tag := range tags {
		fields = append(fields, [2]string{"tags[]", tag})
	}
	if settingBoolDefault(req.Settings, "low_profile", false) {
		fields = append(fields, [2]string{"low_profile", "true"})
	}
	for _, field := range fields {
		if err := writer.WriteField(field[0], field[1]); err != nil {
			return PublishResult{}, err
		}
	}
	if err := writer.Close(); err != nil {
		return PublishResult{}, err
	}
	shot := ""
	result, err := executePublishWrite(req, "create_shot", func() (string, error) {
		headers := bearerHeaders(token)
		headers[headerContentType] = writer.FormDataContentType()
		_, answer, err := sendProviderRequest(ctx, httpClient, http.MethodPost, d.apiURL+"/shots", &form, headers)
		if err != nil {
			return "", fmt.Errorf("dribbble shot: %w", err)
		}
		// Dribbble answers 202 and names the shot only in the Location header,
		// as ".../shots/471756" or ".../shots/471756-Its-title".
		if shot, _, _ = strings.Cut(path.Base(answer.Get("Location")), "-"); !numericContent.MatchString(shot) {
			return "", errors.New("dribbble returned no shot ID")
		}
		return shot, nil
	})
	if err == nil {
		result.ExternalURL = "https://dribbble.com/shots/" + shot
	}
	return result, err
}

func dribbbleTitle(req *PublishRequest) (string, error) {
	title := articleTitle(req)
	if title == "" {
		return "", errors.New("a Dribbble shot needs a title")
	}
	if utf8.RuneCountInString(title) <= providerlimits.DribbbleMaxTitle {
		return title, nil
	}
	if title == settingString(req.Settings, CommunitySettingTitle) {
		return "", fmt.Errorf("a Dribbble title takes at most %d characters", providerlimits.DribbbleMaxTitle)
	}
	// Nobody wrote this title for Dribbble, so shorten it.
	return strings.TrimSpace(string([]rune(title)[:providerlimits.DribbbleMaxTitle-1])) + "…", nil
}

// dribbblePicture fits a (nearly) 4:3 picture to one of the two sizes Dribbble takes.
// Animated GIFs can't be resized without a loss, so they must already fit.
func dribbblePicture(item UploadMediaRequest) ([]byte, string, error) {
	data, err := io.ReadAll(io.LimitReader(item.Reader, providerlimits.DribbbleMaxImageBytes*4))
	if err != nil {
		return nil, "", fmt.Errorf("reading the Dribbble picture: %w", err)
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, "", errors.New("dribbble takes JPEG, PNG and GIF pictures")
	}
	// The same tolerance as the composer's check; a pixel or two is cropped.
	if math.Abs(float64(config.Width)/float64(config.Height)-4.0/3) >= 0.08 || config.Width < 400 {
		return nil, "", errors.New("a Dribbble shot must be 4:3 and at least 400x300, such as 800x600")
	}
	exact := (config.Width == 400 && config.Height == 300) || (config.Width == 800 && config.Height == 600)
	if exact && len(data) <= providerlimits.DribbbleMaxImageBytes {
		return data, "image/" + format, nil
	}
	if format == "gif" {
		if animation, err := gif.DecodeAll(bytes.NewReader(data)); err != nil || len(animation.Image) > 1 {
			return nil, "", errors.New("an animated Dribbble shot must be exactly 400x300 or 800x600")
		}
	}
	fitted, err := dribbbleResize(data, config.Width)
	return fitted, "image/png", err
}

func dribbbleResize(data []byte, width int) ([]byte, error) {
	source, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("the Dribbble picture could not be read")
	}
	size := image.Rect(0, 0, 800, 600)
	if width < 800 {
		size = image.Rect(0, 0, 400, 300)
	}
	bounds := source.Bounds()
	crop := image.Rect(0, 0, min(bounds.Dx(), bounds.Dy()*4/3), min(bounds.Dy(), bounds.Dx()*3/4))
	crop = crop.Add(bounds.Min).Add(image.Pt((bounds.Dx()-crop.Dx())/2, (bounds.Dy()-crop.Dy())/2))
	fitted := image.NewRGBA(size)
	draw.CatmullRom.Scale(fitted, size, source, crop, draw.Src, nil)
	var out bytes.Buffer
	if err := png.Encode(&out, fitted); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func (d *DribbbleAdapter) DeletePublishedPost(ctx context.Context, token, _ string, externalID string) error {
	if !numericContent.MatchString(externalID) {
		return errors.New("dribbble delete post: invalid shot ID")
	}
	_, err := DoRequest(ctx, http.MethodDelete, d.apiURL+"/shots/"+externalID, nil, bearerHeaders(token))
	return deletedOrGone(providerDribbble, err)
}
