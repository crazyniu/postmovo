package postmovostores

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/openpost/backend/internal/services/postmovobilling"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

// Names registered at Apple and Google. They can never be changed there. The
// app has the same ones in lib/features/plans/products.dart.
const (
	// AppID is the bundle ID and the package name.
	AppID = "com.postmovo.app"
	// PlaySubscription is the one Google Play subscription. Each product is a
	// base plan of it.
	PlaySubscription = "postmovo"
	// MostChannels is the largest channel count the phone stores sell.
	MostChannels = 10
)

// Product is what one store product pays for.
type Product struct {
	Plan     postmovoplans.Plan
	Channels int
	Cycle    string
}

// ID is the product's name in both stores, such as team-3-yearly.
func (p Product) ID() string { return fmt.Sprintf("%s-%d-%s", p.Plan, p.Channels, p.Cycle) }

// ParseProduct reads a product ID. It answers false for anything else.
func ParseProduct(id string) (Product, bool) {
	parts := strings.Split(id, "-")
	if len(parts) != 3 {
		return Product{}, false
	}
	channels, err := strconv.Atoi(parts[1])
	product := Product{Plan: postmovoplans.Plan(parts[0]), Channels: channels, Cycle: parts[2]}
	switch {
	case err != nil, channels < 1, channels > MostChannels,
		product.Plan != postmovoplans.Essentials && product.Plan != postmovoplans.Team,
		product.Cycle != "monthly" && product.Cycle != "yearly",
		product.ID() != id:
		return Product{}, false
	}
	return product, true
}

// outranks reports that changing from other to p is an upgrade, which starts at
// once. Any other change waits for the end of the paid period. The order is the
// one of the App Store's subscription group: by the monthly price of the
// channels, then Team before Essentials, then yearly before monthly.
func (p Product) outranks(other Product) bool {
	mine, theirs := postmovobilling.MonthlyPrice(p.Plan, p.Channels), postmovobilling.MonthlyPrice(other.Plan, other.Channels)
	if mine != theirs {
		return mine > theirs
	}
	if p.Plan != other.Plan {
		return p.Plan == postmovoplans.Team
	}
	return p.Cycle == "yearly" && other.Cycle != "yearly"
}
