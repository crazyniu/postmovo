package postmovostores

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	oauthjwt "golang.org/x/oauth2/jwt"

	"github.com/openpost/backend/internal/services/postmovoplans"
)

// Google's documentation, read 2026-12-24:
// https://developers.google.com/android-publisher/api-ref/rest/v3/purchases.subscriptionsv2
// https://developer.android.com/google/play/billing/lifecycle/subscriptions
// https://cloud.google.com/pubsub/docs/authenticate-push-subscriptions

const (
	googlePlayURL    = "https://androidpublisher.googleapis.com"
	googlePlayScope  = "https://www.googleapis.com/auth/androidpublisher"
	googleIssuer     = "https://accounts.google.com"
	googleKeysURL    = "https://www.googleapis.com/oauth2/v3/certs"
	storeCallTimeout = 20 * time.Second
	// maxReplacements bounds the walk back through replaced purchases.
	maxReplacements = 5
	// googleFreeTrial names a free trial that a change of plan carried over.
	googleFreeTrial = "FREE_TRIAL"
)

var errNotSentByGoogle = errors.New("not sent by Google Pub/Sub")

type googlePlay struct {
	client      *http.Client
	url         string
	pushAccount string
	push        *oidc.IDTokenVerifier
}

func newGooglePlay(config Config, client *http.Client) (*googlePlay, error) {
	if config.PlayServiceAccount == "" {
		return nil, nil
	}
	var account struct {
		Email    string `json:"client_email"`
		Key      string `json:"private_key"`
		KeyID    string `json:"private_key_id"`
		TokenURL string `json:"token_uri"`
	}
	if json.Unmarshal([]byte(config.PlayServiceAccount), &account) != nil || account.Email == "" || account.Key == "" || account.TokenURL == "" {
		return nil, errors.New("the Google Play service account is not a JSON key")
	}
	if config.PlayPushAccount == "" || config.PlayPushAudience == "" {
		return nil, errors.New("the service account that sends the notifications of Google Play and the public address are needed")
	}
	// Token requests and key downloads outlive the request that causes them.
	background := context.WithValue(context.Background(), oauth2.HTTPClient, client)
	signed := (&oauthjwt.Config{
		Email: account.Email, PrivateKey: []byte(account.Key), PrivateKeyID: account.KeyID,
		TokenURL: account.TokenURL, Scopes: []string{googlePlayScope},
	}).Client(background)
	signed.Timeout = storeCallTimeout
	play := &googlePlay{client: signed, url: config.PlayURL, pushAccount: config.PlayPushAccount}
	if play.url == "" {
		play.url = googlePlayURL
	}
	keysURL := config.GoogleKeysURL
	if keysURL == "" {
		keysURL = googleKeysURL
	}
	keys := oidc.NewRemoteKeySet(oidc.ClientContext(context.Background(), client), keysURL)
	play.push = oidc.NewVerifier(googleIssuer, keys, &oidc.Config{ClientID: config.PlayPushAudience})
	return play, nil
}

// notified names the purchase a Pub/Sub message is about, or nothing for a
// message about something else.
func (g *googlePlay) notified(ctx context.Context, authorization string, body []byte) (reference, error) {
	raw, found := strings.CutPrefix(authorization, "Bearer ")
	if !found {
		return reference{}, errNotSentByGoogle
	}
	token, err := g.push.Verify(ctx, raw)
	if err != nil {
		return reference{}, errNotSentByGoogle
	}
	var claims struct {
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
	}
	if token.Claims(&claims) != nil || !claims.Verified || !strings.EqualFold(claims.Email, g.pushAccount) {
		return reference{}, errNotSentByGoogle
	}
	var push struct {
		Message struct {
			Data []byte `json:"data"`
		} `json:"message"`
	}
	type purchase struct {
		Token string `json:"purchaseToken"`
	}
	var notification struct {
		PackageName  string    `json:"packageName"`
		Subscription *purchase `json:"subscriptionNotification"`
		Voided       *purchase `json:"voidedPurchaseNotification"`
	}
	// Sending a message again that cannot be read would change nothing.
	if json.Unmarshal(body, &push) != nil || json.Unmarshal(push.Message.Data, &notification) != nil || notification.PackageName != AppID {
		return reference{}, nil
	}
	for _, about := range []*purchase{notification.Subscription, notification.Voided} {
		if about != nil && about.Token != "" {
			return reference{Store: postmovoplans.StoreGooglePlay, ID: about.Token}, nil
		}
	}
	return reference{}, nil
}

type playAccount struct {
	Organization string `json:"obfuscatedExternalAccountId"`
}

type playPurchase struct {
	State       string       `json:"subscriptionState"`
	Test        *struct{}    `json:"testPurchase"`
	Linked      string       `json:"linkedPurchaseToken"`
	Acknowledge string       `json:"acknowledgementState"`
	Account     *playAccount `json:"externalAccountIdentifiers"`
	OutOfApp    *struct {
		Account *playAccount `json:"expiredExternalAccountIdentifiers"`
	} `json:"outOfAppPurchaseContext"`
	Paused *struct {
		Resumes time.Time `json:"autoResumeTime"`
	} `json:"pausedStateContext"`
	Canceled *struct {
		Replaced *struct{} `json:"replacementCancellation"`
	} `json:"canceledStateContext"`
	Items []struct {
		ProductID string    `json:"productId"`
		Expires   time.Time `json:"expiryTime"`
		Renewing  *struct {
			Enabled bool `json:"autoRenewEnabled"`
		} `json:"autoRenewingPlan"`
		Offer struct {
			BasePlanID string `json:"basePlanId"`
		} `json:"offerDetails"`
		Phase playPhase `json:"offerPhase"`
	} `json:"lineItems"`
}

// playPhase says what the present period costs.
type playPhase struct {
	FreeTrial *struct{} `json:"freeTrial"`
	// Rest is what a change of plan left of an earlier period.
	Rest struct {
		Of string `json:"originalOfferPhaseType"`
	} `json:"prorationPeriod"`
}

// status is the state of a subscription that is in use.
func (p playPhase) status() string {
	if p.FreeTrial != nil || p.Rest.Of == googleFreeTrial {
		return statusTrialing
	}
	return statusActive
}

func (g *googlePlay) address(rest string) string {
	return g.url + "/androidpublisher/v3/applications/" + AppID + "/purchases/" + rest
}

// read asks Google for the purchase's present state.
func (g *googlePlay) read(ctx context.Context, ref reference, now time.Time) (state, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, g.address("subscriptionsv2/tokens/"+url.PathEscape(ref.ID)), nil)
	if err != nil {
		return state{}, err
	}
	var purchase playPurchase
	if err := call(g.client, request, &purchase); err != nil {
		return state{}, fmt.Errorf("asking Google Play: %w", err)
	}
	return playState(ref, purchase, now), nil
}

// organization is the one the purchase was made for, or nothing.
func (p playPurchase) organization() string {
	if p.Account != nil && p.Account.Organization != "" {
		return p.Account.Organization
	}
	// Bought again in Google Play itself, which names the earlier buyer.
	if p.OutOfApp != nil && p.OutOfApp.Account != nil {
		return p.OutOfApp.Account.Organization
	}
	return ""
}

func playState(ref reference, purchase playPurchase, now time.Time) state {
	current := state{
		reference: ref, Status: statusExpired, Replaces: purchase.Linked, Organization: purchase.organization(),
		Unacknowledged: purchase.Acknowledge == "ACKNOWLEDGEMENT_STATE_PENDING",
		Replaced:       purchase.Canceled != nil && purchase.Canceled.Replaced != nil,
	}
	current.Test = purchase.Test != nil
	inUse := statusActive
	for _, item := range purchase.Items {
		if item.ProductID != PlaySubscription || item.Expires.Before(current.PaidUntil) {
			continue
		}
		current.ProductID, current.PaidUntil = item.Offer.BasePlanID, item.Expires.UTC()
		current.Renews = item.Renewing != nil && item.Renewing.Enabled
		inUse = item.Phase.status()
	}
	switch purchase.State {
	case "SUBSCRIPTION_STATE_ACTIVE":
		current.Status = inUse
	case "SUBSCRIPTION_STATE_IN_GRACE_PERIOD":
		current.Status = statusPastDue
	case "SUBSCRIPTION_STATE_ON_HOLD":
		current.Status = statusOnHold
	case "SUBSCRIPTION_STATE_PAUSED":
		current.Status = statusPaused
		if purchase.Paused != nil {
			current.ResumesAt = purchase.Paused.Resumes
		}
	case "SUBSCRIPTION_STATE_PENDING":
		current.Status = statusPending
	case "SUBSCRIPTION_STATE_CANCELED":
		// Canceled by the person; the paid period still runs.
		current.Renews = false
		if current.PaidUntil.After(now) {
			current.Status = inUse
		}
	}
	return current
}

// acknowledge tells Google that the plan was given. Without it Google refunds
// the purchase after three days.
func (g *googlePlay) acknowledge(ctx context.Context, token string) error {
	return g.post(ctx, "subscriptions/"+PlaySubscription+"/tokens/"+url.PathEscape(token)+":acknowledge", "{}")
}

// refund takes back a purchase that gives nothing, as Google asks for.
func (g *googlePlay) refund(ctx context.Context, token string) error {
	return g.post(ctx, "subscriptionsv2/tokens/"+url.PathEscape(token)+":revoke", `{"revocationContext":{"fullRefund":{}}}`)
}

func (g *googlePlay) post(ctx context.Context, rest, body string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, g.address(rest), strings.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	return call(g.client, request, nil)
}
