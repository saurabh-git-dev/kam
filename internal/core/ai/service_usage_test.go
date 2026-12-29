package ai

import (
	"math"
	"testing"

	"kam/internal/contracts/points/inference"
	"kam/internal/core/ai/queries"
)

func TestRates(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	tiers := []byte(`[{"minPromptTokens":200000,"input":6,"output":22.5,"cacheRead":0.6},{"minPromptTokens":100000,"input":4,"output":18}]`)
	for name, test := range map[string]struct {
		model queries.AIModelPricesRow
		used  inference.Usage
		rates *Rates
		cost  float64
	}{
		"input and output by the million": {queries.AIModelPricesRow{InputPrice: f(3), OutputPrice: f(15)}, inference.Usage{Input: 1_000_000, Output: 100_000},
			&Rates{3, 15, 3, 3}, 3 + 1.5},
		"cached tokens have their own prices": {queries.AIModelPricesRow{InputPrice: f(3), OutputPrice: f(15), CacheReadPrice: f(0.3), CacheWritePrice: f(3.75)},
			inference.Usage{Input: 1_000_000, CacheRead: 500_000, CacheWrite: 100_000}, &Rates{3, 15, 0.3, 3.75}, 0.4*3 + 0.5*0.3 + 0.1*3.75},
		"below every step": {queries.AIModelPricesRow{InputPrice: f(3), OutputPrice: f(15), PriceTiers: tiers}, inference.Usage{Input: 99_999, Output: 1_000_000},
			&Rates{3, 15, 3, 3}, 0.299997 + 15},
		"the highest step that is reached": {queries.AIModelPricesRow{InputPrice: f(3), OutputPrice: f(15), CacheReadPrice: f(0.3), PriceTiers: tiers},
			inference.Usage{Input: 200_000, Output: 1_000_000, CacheRead: 100_000}, &Rates{6, 22.5, 0.6, 6}, 0.1*6 + 0.1*0.6 + 22.5},
		"a step between": {queries.AIModelPricesRow{InputPrice: f(3), OutputPrice: f(15), PriceTiers: tiers}, inference.Usage{Input: 150_000, Output: 1_000_000},
			&Rates{4, 18, 4, 4}, 0.6 + 18},
		"no price, no rates": {queries.AIModelPricesRow{InputPrice: f(3)}, inference.Usage{Input: 10}, nil, 0},
	} {
		got := rates(test.model, test.used)
		if (got == nil) != (test.rates == nil) || got != nil && (*got != *test.rates || math.Abs(got.Cost(test.used)-test.cost) > 1e-9) {
			t.Errorf("%s: got %+v, want %+v costing %v", name, got, test.rates, test.cost)
		}
	}
}

func TestToolCost(t *testing.T) {
	stored := []byte(`[{"name":"web_search","pricePer1kCalls":10},{"name":"web_fetch"}]`)
	for name, test := range map[string]struct {
		stored []byte
		calls  map[string]int64
		cost   float64
	}{
		"priced by the thousand":         {stored, map[string]int64{"web_search": 3}, 0.03},
		"a tool without a price is free": {stored, map[string]int64{"web_fetch": 5}, 0},
		"a tool the model does not list": {stored, map[string]int64{"code_execution": 2}, 0},
		"not known":                      {nil, map[string]int64{"web_search": 3}, 0},
	} {
		if got := toolCost(test.stored, test.calls); math.Abs(got-test.cost) > 1e-12 {
			t.Errorf("%s: got %v, want %v", name, got, test.cost)
		}
	}
}
