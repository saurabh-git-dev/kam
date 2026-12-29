package app

import (
	"testing"

	"kam/internal/contracts/provider"
)

type twoPoints struct{}

func (twoPoints) Kind() string { return "twopoints" }
func (twoPoints) About() provider.About {
	return provider.About{Name: "Two points", Points: []string{"first", "second", "none"}, Uses: []string{"reading"}}
}
func (twoPoints) Register(*provider.Plug) error { return nil }

type firstCore struct{ kind string }
type secondCore struct{ kind string }
type reading struct{ kind string }

func TestPlugHandsEachPointsCore(t *testing.T) {
	if err := provider.Register([]provider.Provider{twoPoints{}}); err != nil {
		t.Fatal(err)
	}
	a := &App{Cores: map[string]func(string) any{
		"first":  func(kind string) any { return firstCore{kind} },
		"second": func(kind string) any { return secondCore{kind} },
		"other":  func(string) any { t.Error("handed the core of a point it did not name"); return nil },
	}, Hosts: map[string]func(string) any{
		"reading": func(kind string) any { return reading{kind} },
		"writing": func(string) any { t.Error("handed a host service it did not name"); return nil },
	}}
	for name, plug := range map[string]*provider.Plug{
		"Plug":   a.Plug(twoPoints{}),
		"PlugOn": a.PlugOn("first", "twopoints", firstCore{"own"}),
	} {
		if len(plug.Cores) != 3 || provider.CoreOf[secondCore](plug).kind != "twopoints" || provider.CoreOf[reading](plug).kind != "twopoints" {
			t.Errorf("%s hands %+v", name, plug.Cores)
		}
	}
	if got := provider.CoreOf[firstCore](a.PlugOn("first", "twopoints", firstCore{"own"})); got.kind != "own" {
		t.Errorf("PlugOn does not hand the point's own core: %+v", got)
	}
	if plug := a.PlugOn("first", "unregistered", firstCore{"own"}); len(plug.Cores) != 1 {
		t.Errorf("an unregistered kind got %+v", plug.Cores)
	}
}
