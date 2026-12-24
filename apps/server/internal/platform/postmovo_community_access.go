package platform

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strconv"
)

// Why a community takes no post from a channel, as the code of the failure.
const (
	communityUnknownCode        = "community_unknown"
	communityModeratorsOnlyCode = "community_moderators_only"
)

func communityRefusal(code string) error {
	return &HTTPError{StatusCode: http.StatusUnprocessableEntity, Code: code}
}

// errSignedOut is what a server means that leaves the account out of its
// answer: the session has ended, for example with a new password.
func errSignedOut() error {
	return &HTTPError{StatusCode: http.StatusUnauthorized, Code: "signed_out"}
}

type moderatedCommunity struct {
	Community struct {
		ID int64 `json:"id"`
	} `json:"community"`
}

// communityAccount is what a server tells an account about itself. MyUser is
// missing once the account is signed out.
type communityAccount struct {
	MyUser *struct {
		Moderates []moderatedCommunity `json:"moderates"`
	} `json:"my_user"`
}

func fetchCommunityAccount(ctx context.Context, instanceURL, api, token string) (communityAccount, error) {
	return communityJSONGet[communityAccount](ctx, instanceURL, api+"/site", nil, token, "community account")
}

// communityNotFound says why a server does not find a community: it looks up
// those of other servers only for an account that is signed in.
func communityNotFound(ctx context.Context, instanceURL, api, token string) error {
	account, err := fetchCommunityAccount(ctx, instanceURL, api, token)
	switch {
	case err != nil:
		return err
	case account.MyUser == nil:
		return errSignedOut()
	default:
		return communityRefusal(communityUnknownCode)
	}
}

// openToModerators lifts the restriction from the communities the account
// moderates: those take its posts.
func openToModerators(ctx context.Context, instanceURL, api, token string, communities ...CommunityIdentity) ([]CommunityIdentity, error) {
	if !slices.ContainsFunc(communities, func(community CommunityIdentity) bool { return community.PostingRestrictedToMods }) {
		return communities, nil
	}
	account, err := fetchCommunityAccount(ctx, instanceURL, api, token)
	if err != nil || account.MyUser == nil {
		return communities, err
	}
	for index := range communities {
		if slices.ContainsFunc(account.MyUser.Moderates, func(moderated moderatedCommunity) bool {
			return strconv.FormatInt(moderated.Community.ID, 10) == communities[index].LocalID
		}) {
			communities[index].PostingRestrictedToMods = false
		}
	}
	return communities, nil
}

// homeHost is the host a name without one belongs to: the channel's server.
func homeHost(instanceURL string) string {
	home, err := url.Parse(instanceURL)
	if err != nil {
		return ""
	}
	return home.Host
}
