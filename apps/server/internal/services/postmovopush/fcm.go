// Package postmovopush sends a push to one phone through Firebase Cloud
// Messaging's HTTP v1 API, which reaches Android phones and iPhones alike.
//
// Source: https://firebase.google.com/docs/reference/fcm/rest/v1/projects.messages/send
// and https://firebase.google.com/docs/cloud-messaging/error-codes, read 2026-12-24.
package postmovopush

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/jwt"

	"github.com/openpost/backend/internal/config"
	"github.com/openpost/backend/internal/services/notifications"
)

const (
	messagingScope = "https://www.googleapis.com/auth/firebase.messaging"
	googleTokenURL = "https://oauth2.googleapis.com/token"
	apiURL         = "https://fcm.googleapis.com"
	// keepFor is how long Firebase holds a push for a phone that is off.
	keepFor        = 24 * time.Hour
	requestTimeout = 20 * time.Second
)

// Sender sends pushes for one Firebase project.
type Sender struct {
	endpoint string
	client   *http.Client
}

// New reads a service account key. An empty key returns nil: push is off.
func New(serviceAccount string) (*Sender, error) {
	return newSender(serviceAccount, apiURL)
}

func newSender(serviceAccount, api string) (*Sender, error) {
	if strings.TrimSpace(serviceAccount) == "" {
		return nil, nil
	}
	var account struct {
		Type         string `json:"type"`
		ProjectID    string `json:"project_id"`
		ClientEmail  string `json:"client_email"`
		PrivateKey   string `json:"private_key"`
		PrivateKeyID string `json:"private_key_id"`
		TokenURI     string `json:"token_uri"`
	}
	// The key itself must never reach an error text.
	if json.Unmarshal([]byte(serviceAccount), &account) != nil || account.Type != "service_account" ||
		account.ProjectID == "" || account.ClientEmail == "" || account.PrivateKey == "" {
		return nil, errors.New(config.PostmovoPushServiceAccountEnv + " must be the JSON key of a Google service account")
	}
	if account.TokenURI == "" {
		account.TokenURI = googleTokenURL
	}
	credentials := &jwt.Config{
		Email: account.ClientEmail, PrivateKey: []byte(account.PrivateKey), PrivateKeyID: account.PrivateKeyID,
		Scopes: []string{messagingScope}, TokenURL: account.TokenURI,
	}
	base := &http.Client{Timeout: requestTimeout}
	client := credentials.Client(context.WithValue(context.Background(), oauth2.HTTPClient, base))
	client.Timeout = requestTimeout
	return &Sender{
		endpoint: strings.TrimRight(api, "/") + "/v1/projects/" + url.PathEscape(account.ProjectID) + "/messages:send",
		client:   client,
	}, nil
}

type message struct {
	FID          string            `json:"fid"`
	Notification text              `json:"notification"`
	Data         map[string]string `json:"data,omitempty"`
	Android      android           `json:"android"`
	APNS         apns              `json:"apns"`
}

type text struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
}

type android struct {
	Priority     string              `json:"priority"`
	TTL          string              `json:"ttl"`
	Notification androidNotification `json:"notification"`
}

type androidNotification struct {
	ChannelID string `json:"channelId"`
}

type apns struct {
	Payload struct {
		APS struct {
			Sound    string `json:"sound"`
			ThreadID string `json:"thread-id"`
		} `json:"aps"`
	} `json:"payload"`
}

// SendPush delivers one push. An installation Firebase no longer knows answers
// notifications.ErrPushDeviceGone.
func (s *Sender) SendPush(ctx context.Context, push notifications.PushMessage) error {
	out := message{
		FID:          push.InstallationID,
		Notification: text{Title: push.Title, Body: push.Body},
		Data:         push.Data,
		Android: android{
			Priority: "HIGH", TTL: fmt.Sprintf("%ds", int(keepFor.Seconds())),
			Notification: androidNotification{ChannelID: push.Channel},
		},
	}
	out.APNS.Payload.APS.Sound, out.APNS.Payload.APS.ThreadID = "default", push.Channel
	body, err := json.Marshal(map[string]any{"message": out})
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := s.client.Do(request)
	if err != nil {
		var denied *oauth2.RetrieveError
		if errors.As(err, &denied) {
			return errors.New("the push service account was refused by Google")
		}
		return errors.New("the push service could not be reached")
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 1<<16))
		return nil
	}
	return failure(response)
}

func failure(response *http.Response) error {
	var answer struct {
		Error struct {
			Status  string `json:"status"`
			Details []struct {
				ErrorCode       string `json:"errorCode"`
				FieldViolations []struct {
					Field string `json:"field"`
				} `json:"fieldViolations"`
			} `json:"details"`
		} `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(response.Body, 1<<16)).Decode(&answer)
	code := answer.Error.Status
	for _, detail := range answer.Error.Details {
		if detail.ErrorCode != "" {
			code = detail.ErrorCode
		}
		// A malformed ID is reported as a bad field, not with a code of its own.
		for _, violation := range detail.FieldViolations {
			if violation.Field == "message.fid" {
				return notifications.ErrPushDeviceGone
			}
		}
	}
	if code == "UNREGISTERED" || code == "SENDER_ID_MISMATCH" {
		return notifications.ErrPushDeviceGone
	}
	return fmt.Errorf("the push service answered %d %s", response.StatusCode, code)
}
