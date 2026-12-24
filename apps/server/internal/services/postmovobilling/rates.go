package postmovobilling

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/openpost/backend/internal/services/postmovoplans"
)

// priceKeyField marks a Paddle price as one of PostMovo's, in its custom data.
// scripts/paddle-catalog.mjs creates the prices from the same rates.json.
const priceKeyField = "postmovo_price"

//go:embed rates.json
var ratesJSON []byte

type rate struct {
	// Through is the last channel this rate covers, counted from the first.
	Through int `json:"through"`
	// Monthly is what each of those channels costs a month, in US dollars.
	Monthly int `json:"monthly"`
}

var planRates = mustLoadRates()

func mustLoadRates() map[postmovoplans.Plan][]rate {
	var file struct {
		Plans map[postmovoplans.Plan][]rate `json:"plans"`
	}
	if err := json.Unmarshal(ratesJSON, &file); err != nil {
		panic(fmt.Sprintf("reading plan rates: %v", err))
	}
	return file.Plans
}

// MaxChannels is the most channels one subscription covers.
const MaxChannels = 1000

func priceKey(plan postmovoplans.Plan, cycle string, tier int) string {
	return fmt.Sprintf("%s:%s:%d", plan, cycle, tier)
}

// tierQuantities splits a channel count over the plan's rates: 12 Team
// channels are ten at the first rate and two at the second.
func tierQuantities(plan postmovoplans.Plan, channels int) []int {
	rates := planRates[plan]
	quantities := make([]int, len(rates))
	counted := 0
	for tier, rate := range rates {
		quantities[tier] = max(min(channels, rate.Through)-counted, 0)
		counted += quantities[tier]
	}
	return quantities
}

// channelsOf counts the channels a subscription pays for. A rate only counts
// when every rate before it is full, so nobody buys only the cheap ones.
func channelsOf(plan postmovoplans.Plan, quantities map[int]int) int {
	channels, before := 0, 0
	for tier, rate := range planRates[plan] {
		size := rate.Through - before
		before = rate.Through
		paid := min(quantities[tier], size)
		channels += paid
		if paid < size {
			break
		}
	}
	return channels
}

// MonthlyPrice is what the channels cost a month at the monthly rates, in US
// dollars.
func MonthlyPrice(plan postmovoplans.Plan, channels int) int {
	total := 0
	for tier, quantity := range tierQuantities(plan, channels) {
		total += quantity * planRates[plan][tier].Monthly
	}
	return total
}
