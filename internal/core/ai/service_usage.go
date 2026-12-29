package ai

import (
	"encoding/json"

	"kam/internal/contracts/points/inference"
	"kam/internal/core/ai/queries"
)

// Rates are the prices that apply to one call, in dollars for a million tokens.
type Rates struct{ Input, Output, CacheRead, CacheWrite float64 }

// Cost is what a call cost in dollars.
func (r Rates) Cost(used inference.Usage) float64 {
	fresh := used.Input - used.CacheRead - used.CacheWrite
	return (float64(fresh)*r.Input + float64(used.CacheRead)*r.CacheRead + float64(used.CacheWrite)*r.CacheWrite + float64(used.Output)*r.Output) / 1_000_000
}

// toolCost is what the calls of built-in tools cost, in dollars, by the model's prices for 1,000 calls. A tool without
// a price costs only its tokens.
func toolCost(stored []byte, calls map[string]int64) float64 {
	cost := 0.0
	for _, tool := range readBuiltins(stored) {
		if tool.PricePer1kCalls != nil {
			cost += float64(calls[tool.Name]) * *tool.PricePer1kCalls / 1000
		}
	}
	return cost
}

// rates are the prices of a model for one call. The prices of the highest step that the prompt reaches count for the
// whole call. A cached token without a price of its own costs what any other input token does. Without an input and
// an output price there are none.
func rates(m queries.AIModelPricesRow, used inference.Usage) *Rates {
	in, out, read, write := m.InputPrice, m.OutputPrice, m.CacheReadPrice, m.CacheWritePrice
	var tiers []inference.PriceTier
	_ = json.Unmarshal(m.PriceTiers, &tiers)
	reached := int32(-1)
	for _, tier := range tiers {
		if used.Input >= int64(tier.MinPromptTokens) && tier.MinPromptTokens > reached {
			reached, in, out, read, write = tier.MinPromptTokens, &tier.Input, &tier.Output, tier.CacheRead, tier.CacheWrite
		}
	}
	if in == nil || out == nil {
		return nil
	}
	if read == nil {
		read = in
	}
	if write == nil {
		write = in
	}
	return &Rates{*in, *out, *read, *write}
}
