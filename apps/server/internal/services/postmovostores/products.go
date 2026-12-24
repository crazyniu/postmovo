package postmovostores

import (
	"fmt"
	"regexp"
	"strconv"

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
	// highestPrice is the App Store's highest one, in US dollars. Team by the
	// year reaches it above eight channels.
	highestPrice = 1000
	// yearlyMonths is what a yearly plan costs, as in postmovobilling's rates.json.
	yearlyMonths = 10
)

var productID = regexp.MustCompile(`^(essentials|team)([1-9][0-9]?)(monthly|yearly)$`)

// Product is what one store product pays for.
type Product struct {
	Plan     postmovoplans.Plan
	Channels int
	Cycle    string
}

// ID is the product's name in both stores, such as team3yearly. Apple refuses
// hyphens and Google anything but hyphens, so it has only letters and digits.
func (p Product) ID() string { return fmt.Sprintf("%s%d%s", p.Plan, p.Channels, p.Cycle) }

// sold reports that the phone stores sell the product.
func (p Product) sold() bool {
	price := postmovobilling.MonthlyPrice(p.Plan, p.Channels)
	if p.Cycle == "yearly" {
		price *= yearlyMonths
	}
	return p.Channels <= MostChannels && price <= highestPrice
}

// ParseProduct reads a product ID. It answers false for anything else.
func ParseProduct(id string) (Product, bool) {
	parts := productID.FindStringSubmatch(id)
	if parts == nil {
		return Product{}, false
	}
	channels, err := strconv.Atoi(parts[2])
	product := Product{Plan: postmovoplans.Plan(parts[1]), Channels: channels, Cycle: parts[3]}
	if err != nil || !product.sold() {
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
