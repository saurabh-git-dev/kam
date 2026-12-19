//go:build kamnoint

// WASM size experiment (ATL-275): no providers compiled in.
package all

import "kam/internal/contracts/provider"

var All = []provider.Provider{}

func Register() error { return provider.Register(All) }

func MustRegister() {
	if err := Register(); err != nil {
		panic(err)
	}
}
