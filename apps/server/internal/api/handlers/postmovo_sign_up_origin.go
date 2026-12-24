package handlers

import (
	"context"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/services/signups"
)

// SignUpOrigin is what the sign-up page knows about how the person got there.
// Nothing in it can refuse a sign-up: what does not fit is dropped.
type SignUpOrigin struct {
	Source      string `json:"source,omitempty" doc:"Campaign source, such as utm_source"`
	Medium      string `json:"medium,omitempty" doc:"Campaign medium, such as utm_medium"`
	Campaign    string `json:"campaign,omitempty" doc:"Campaign name, such as utm_campaign"`
	Referrer    string `json:"referrer,omitempty" doc:"Host of the site the person came from"`
	LandingPage string `json:"landing_page,omitempty" doc:"Path of the first page of the website the person opened"`
}

// signUpOrigin joins what the page reports with what the request shows.
func signUpOrigin(ctx context.Context, reported *SignUpOrigin) signups.Origin {
	origin := signups.Origin{Surface: middleware.ClientHint(ctx), Country: middleware.ClientCountry(ctx)}
	if reported == nil {
		return origin
	}
	origin.Reported = true
	origin.Source, origin.Medium, origin.Campaign = reported.Source, reported.Medium, reported.Campaign
	origin.Referrer, origin.LandingPage = reported.Referrer, reported.LandingPage
	return origin
}
