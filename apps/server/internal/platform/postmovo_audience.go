package platform

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// AudienceMinimum is how many followers Instagram and Threads want before they
// describe them (Meta's insights reference, read 2026-12-25).
const AudienceMinimum = 100

// AudienceShare is one value of a breakdown.
type AudienceShare struct {
	Value     string  `json:"value" doc:"Age range, gender, two-letter country code or city"`
	Followers int64   `json:"followers"`
	Percent   float64 `json:"percent" doc:"Share of the followers counted in this breakdown"`
}

// AudienceBreakdown is one view of an account's followers, largest value first.
type AudienceBreakdown struct {
	By     string          `json:"by" enum:"age,gender,country,city"`
	Shares []AudienceShare `json:"shares" doc:"The largest values; Meta names at most 45"`
}

// Audience is who follows an account, as its network counts it now.
type Audience struct {
	Breakdowns []AudienceBreakdown `json:"breakdowns" doc:"Empty while the network gives no numbers, which needs at least 100 followers"`
}

// AudienceProvider reads who follows an account.
type AudienceProvider interface {
	FetchAudience(ctx context.Context, accessToken string, input AccountAnalyticsRequest) (Audience, error)
}

func (i *InstagramAdapter) FetchAudience(ctx context.Context, accessToken string, input AccountAnalyticsRequest) (Audience, error) {
	return fetchMetaAudience(ctx, i.graphURL(url.PathEscape(input.AccountID)+"/insights"), accessToken, i.instagramScope("instagram_manage_insights"), input,
		url.Values{"metric": {"follower_demographics"}, "period": {"lifetime"}, "metric_type": {"total_value"}})
}

func (t *ThreadsAdapter) FetchAudience(ctx context.Context, accessToken string, input AccountAnalyticsRequest) (Audience, error) {
	return fetchMetaAudience(ctx, "https://graph.threads.net/v1.0/"+url.PathEscape(input.AccountID)+"/threads_insights", accessToken, "threads_manage_insights", input,
		url.Values{"metric": {"follower_demographics"}})
}

// fetchMetaAudience asks for one breakdown at a time, as Meta requires.
func fetchMetaAudience(ctx context.Context, endpoint, accessToken, scope string, input AccountAnalyticsRequest, query url.Values) (Audience, error) {
	if len(MissingAnalyticsScopes(strings.Join(input.GrantedScopes, " "), []string{scope})) > 0 {
		return Audience{}, NewAnalyticsError(AnalyticsStatusPermissionRequired, "audience_scope")
	}
	audience := Audience{Breakdowns: []AudienceBreakdown{}}
	query.Set(oauthParamAccessToken, accessToken)
	for _, by := range []string{"age", "gender", "country", "city"} {
		query.Set("breakdown", by)
		body, err := DoRequest(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil, nil)
		var answer *HTTPError
		if isMetaInsightParameterError(err) || errors.As(err, &answer) && answer.Code == "3006" {
			continue // Meta refuses the metric of an account with too few followers.
		}
		if err != nil {
			return Audience{}, fmt.Errorf("reading the audience by %s: %w", by, normalizeMetaPublishError(err))
		}
		shares, err := metaAudienceShares(by, body)
		if err != nil {
			return Audience{}, err
		}
		if len(shares) > 0 {
			audience.Breakdowns = append(audience.Breakdowns, AudienceBreakdown{By: by, Shares: shares})
		}
	}
	return audience, nil
}

func metaAudienceShares(by string, body []byte) ([]AudienceShare, error) {
	var response struct {
		Data []struct {
			TotalValue struct {
				Breakdowns []struct {
					Results []struct {
						DimensionValues []string `json:"dimension_values"`
						Value           int64    `json:"value"`
					} `json:"results"`
				} `json:"breakdowns"`
			} `json:"total_value"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("decoding the audience by %s: %w", by, err)
	}
	var shares []AudienceShare
	var total int64
	for _, metric := range response.Data {
		for _, breakdown := range metric.TotalValue.Breakdowns {
			for _, result := range breakdown.Results {
				if len(result.DimensionValues) != 1 || result.Value < 0 {
					return nil, errors.New("the audience has values PostMovo does not know")
				}
				shares = append(shares, AudienceShare{Value: metaAudienceValue(by, result.DimensionValues[0]), Followers: result.Value})
				total += result.Value
			}
		}
	}
	for i := range shares {
		if total > 0 {
			shares[i].Percent = math.Round(float64(shares[i].Followers)*1000/float64(total)) / 10
		}
	}
	slices.SortStableFunc(shares, func(a, b AudienceShare) int { return cmp.Compare(b.Followers, a.Followers) })
	return shares, nil
}

func metaAudienceValue(by, value string) string {
	if by == "gender" {
		switch value {
		case "F":
			return "female"
		case "M":
			return "male"
		case "U":
			return "unknown"
		}
	}
	return value
}
