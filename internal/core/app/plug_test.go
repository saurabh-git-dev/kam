package app

import (
	"testing"

	"kam/internal/contracts/host"
	"kam/internal/contracts/provider"
)

type twoPoints struct{}

func (twoPoints) Kind() string { return "twopoints" }
func (twoPoints) About() provider.About {
	return provider.About{Name: "Two points", Points: []string{"first", "second", "none"}}
}
func (twoPoints) Register(*provider.Plug) error { return nil }

type firstCore struct{ kind string }
type secondCore struct{ kind string }

func TestPlugHandsEachPointsCore(t *testing.T) {
	if err := provider.Register([]provider.Provider{twoPoints{}}); err != nil {
		t.Fatal(err)
	}
	var hosted []string
	a := &App{HostServices: func(kind string) host.Services { hosted = append(hosted, kind); return host.Services{} }, Cores: map[string]func(string) any{
		"first":  func(kind string) any { return firstCore{kind} },
		"second": func(kind string) any { return secondCore{kind} },
		"other":  func(string) any { t.Error("handed the core of a point it did not name"); return nil },
	}}
	for name, plug := range map[string]*provider.Plug{
		"Plug":   a.Plug(twoPoints{}),
		"PlugOn": a.PlugOn("first", "twopoints", firstCore{"own"}),
	} {
		if len(plug.Cores) != 2 || provider.CoreOf[secondCore](plug).kind != "twopoints" {
			t.Errorf("%s hands %+v", name, plug.Cores)
		}
	}
	if got := provider.CoreOf[firstCore](a.PlugOn("first", "twopoints", firstCore{"own"})); got.kind != "own" {
		t.Errorf("PlugOn does not hand the point's own core: %+v", got)
	}
	if len(hosted) != 3 || hosted[0] != "twopoints" {
		t.Errorf("the host services were made for %v", hosted)
	}
	if plug := a.PlugOn("first", "unregistered", firstCore{"own"}); len(plug.Cores) != 1 {
		t.Errorf("an unregistered kind got %+v", plug.Cores)
	}
}
