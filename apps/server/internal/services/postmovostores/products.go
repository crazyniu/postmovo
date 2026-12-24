package postmovostores

import (
	"regexp"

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
)

var productID = regexp.MustCompile(`^(essentials|team|agency)(monthly|yearly)$`)

// Product is what one store product pays for.
type Product struct {
	Plan  postmovoplans.Plan
	Cycle string
}

// ID is the product's name in both stores, such as teamyearly. Apple refuses
// hyphens and Google anything but hyphens, so it has only letters.
func (p Product) ID() string { return string(p.Plan) + p.Cycle }

// ParseProduct reads a product ID. It answers false for anything else.
func ParseProduct(id string) (Product, bool) {
	parts := productID.FindStringSubmatch(id)
	if parts == nil {
		return Product{}, false
	}
	return Product{Plan: postmovoplans.Plan(parts[1]), Cycle: parts[2]}, true
}

// outranks reports that changing from other to p is an upgrade, which starts at
// once. Any other change waits for the end of the paid period. The order is the
// one of the App Store's subscription group: the larger plan first, then yearly
// before monthly.
func (p Product) outranks(other Product) bool {
	mine, _ := postmovoplans.PackageOf(p.Plan)
	theirs, _ := postmovoplans.PackageOf(other.Plan)
	if mine.Monthly != theirs.Monthly {
		return mine.Monthly > theirs.Monthly
	}
	return p.Cycle == "yearly" && other.Cycle != "yearly"
}
