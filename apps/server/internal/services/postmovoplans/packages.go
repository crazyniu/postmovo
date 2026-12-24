package postmovoplans

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// packages.json is the one list of what PostMovo sells. The web app and the
// site keep the same numbers in billing/plans.ts, which a test compares, and
// scripts/paddle-catalog.mjs makes Paddle's prices from it.
//
//go:embed packages.json
var packagesJSON []byte

// Package is what a paid plan costs and what it holds.
type Package struct {
	// Monthly is the price of a month in US dollars, before tax.
	Monthly int `json:"monthly"`
	// Channels is how many channels the plan connects.
	Channels int64 `json:"channels"`
	// XPosts is how many posts go to X in a calendar month, see Limits.
	XPosts int64 `json:"x_posts"`
	// XReplies is how many replies are read from X in that time.
	XReplies int64 `json:"x_replies"`
}

// LinkPack is a number of X posts with a link, bought once beside a plan.
type LinkPack struct {
	// Price is in US dollars, before tax.
	Price int   `json:"price"`
	Posts int64 `json:"posts"`
}

type packageList struct {
	// YearlyMonths is how many months a year costs.
	YearlyMonths  int              `json:"yearly_months"`
	TrialDays     int              `json:"trial_days"`
	TrialXPosts   int64            `json:"trial_x_posts"`
	TrialXReplies int64            `json:"trial_x_replies"`
	XLinkPack     LinkPack         `json:"x_link_pack"`
	Packages      map[Plan]Package `json:"packages"`
}

var onSale = readPackages()

var (
	// TrialDays is how long the free trial of a plan runs.
	TrialDays = onSale.TrialDays
	// TrialXPosts is how many posts go to X during a whole trial.
	TrialXPosts = onSale.TrialXPosts
	// TrialXReplies is how many replies are read from X during it.
	TrialXReplies = onSale.TrialXReplies
	// XLinkPack is what adds X posts with a link to any plan.
	XLinkPack = onSale.XLinkPack
)

func readPackages() packageList {
	var list packageList
	if err := json.Unmarshal(packagesJSON, &list); err != nil {
		panic(fmt.Sprintf("reading packages.json: %v", err))
	}
	return list
}

// PackageOf returns what a paid plan costs and connects. It answers false for
// a plan nobody can buy.
func PackageOf(plan Plan) (Package, bool) {
	sold, ok := onSale.Packages[plan]
	return sold, ok
}
