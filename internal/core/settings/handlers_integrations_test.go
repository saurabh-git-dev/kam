package settings

import (
	"slices"
	"testing"

	"kam/internal/contracts/provider"
)

type twoPoints struct{}

func (twoPoints) Kind() string { return "twopoints" }
func (twoPoints) About() provider.About {
	return provider.About{Name: "Two points", Points: []string{"first", "second"}}
}
func (twoPoints) Register(*provider.Plug) error { return nil }

func TestIntegrationsListEveryPoint(t *testing.T) {
	if err := provider.Register([]provider.Provider{twoPoints{}}); err != nil {
		t.Fatal(err)
	}
	listed := slices.DeleteFunc(integrations(), func(one Integration) bool { return one.Kind != "twopoints" })
	if len(listed) != 1 || !slices.Equal(listed[0].Points, []string{"first", "second"}) {
		t.Errorf("listed %+v", listed)
	}
}
