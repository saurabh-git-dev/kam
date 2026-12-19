package inference

// Usage is what a call used, as the provider's API reported it.
type Usage struct {
	// Input counts every token of the prompt, the cached ones too. CacheRead and CacheWrite are the parts of it that
	// were read from or written to the provider's cache.
	Input, Output, CacheRead, CacheWrite int64
	// Cost is what the provider said the call cost. It is nil when the provider does not report it: kam never
	// estimates one.
	Cost *Cost
	// Provider is the kind that answered. Pilot fills it in.
	Provider string
}

// Cost is in US dollars. Input and Output are nil when the provider reports only the total.
type Cost struct {
	Input, Output *float64
	Total         float64
}

// Tokens is what counts against the limits.
func (u Usage) Tokens() int64 { return u.Input + u.Output }

// Add sums two calls. The cost stays known only when every call that used tokens reported one.
func (u Usage) Add(other Usage) Usage {
	sum := Usage{Input: u.Input + other.Input, Output: u.Output + other.Output, CacheRead: u.CacheRead + other.CacheRead,
		CacheWrite: u.CacheWrite + other.CacheWrite, Provider: u.Provider}
	if other.Provider != "" {
		sum.Provider = other.Provider
	}
	switch {
	case other.unused():
		sum.Cost = u.Cost
	case u.unused():
		sum.Cost = other.Cost
	case u.Cost != nil && other.Cost != nil:
		sum.Cost = &Cost{Input: addPart(u.Cost.Input, other.Cost.Input), Output: addPart(u.Cost.Output, other.Cost.Output),
			Total: u.Cost.Total + other.Cost.Total}
	}
	return sum
}

func (u Usage) unused() bool {
	return u.Cost == nil && u.Input == 0 && u.Output == 0 && u.CacheRead == 0 && u.CacheWrite == 0
}

func addPart(a, b *float64) *float64 {
	if a == nil || b == nil {
		return nil
	}
	sum := *a + *b
	return &sum
}
