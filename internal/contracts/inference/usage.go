package inference

// Usage is what a call used. What it cost is worked out by kam's AI service, from the prices of the model.
type Usage struct {
	// Input counts every token of the prompt, the cached ones too. CacheRead and CacheWrite are the parts of it that
	// were read from or written to the provider's cache.
	Input, Output, CacheRead, CacheWrite int64
	// Calls counts the calls of each tool the provider ran itself, by its name, such as WebSearch.
	Calls map[string]int64
	// Provider is the kind that answered. Pilot fills it in.
	Provider string
}

// Tokens are the input and output tokens together.
func (u Usage) Tokens() int64 { return u.Input + u.Output }

// Add sums two calls.
func (u Usage) Add(other Usage) Usage {
	sum := Usage{Input: u.Input + other.Input, Output: u.Output + other.Output, CacheRead: u.CacheRead + other.CacheRead,
		CacheWrite: u.CacheWrite + other.CacheWrite, Provider: u.Provider}
	for _, calls := range []map[string]int64{u.Calls, other.Calls} {
		for name, n := range calls {
			sum.Count(name, n)
		}
	}
	if other.Provider != "" {
		sum.Provider = other.Provider
	}
	return sum
}

// Count adds calls of a tool the provider ran itself.
func (u *Usage) Count(tool string, n int64) {
	if n <= 0 {
		return
	}
	if u.Calls == nil {
		u.Calls = map[string]int64{}
	}
	u.Calls[tool] += n
}
