package provider

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

type fake struct {
	kind, name string
	points     []string
	err        error
	plugged    *Plug
}

func (f *fake) Kind() string { return f.kind }
func (f *fake) About() About {
	if f.points == nil {
		return About{Name: f.name, Points: []string{"test"}}
	}
	return About{Name: f.name, Points: f.points}
}
func (f *fake) Register(p *Plug) error { f.plugged = p; return f.err }

func TestRegister(t *testing.T) {
	one, two := &fake{kind: "one", name: "One"}, &fake{kind: "two", name: "Two"}
	if err := Register([]Provider{one, two}); err != nil || one.plugged.Kind != "one" || two.plugged.Kind != "two" {
		t.Fatal("registers each with its own kind", err)
	}
	for _, list := range [][]Provider{
		{&fake{kind: "one", name: "One"}, &fake{kind: "one", name: "Again"}},
		{&fake{kind: "Bad-kind", name: "Bad"}},
		{&fake{kind: "unnamed"}},
		{&fake{kind: "nopoint", name: "No point", points: []string{}}},
		{&fake{kind: "twice", name: "Twice", points: []string{"test", "test"}}},
		{&fake{kind: "two", name: "Two again", points: []string{"other", "test"}}},
	} {
		if Register(list) == nil {
			t.Error("registered", list[len(list)-1].Kind())
		}
	}
	failing := &fake{kind: "failing", name: "Failing", err: errors.New("no")}
	if err := Register([]Provider{failing}); err == nil || !strings.Contains(err.Error(), "failing") {
		t.Error("the error names the provider", err)
	}
}

func TestSeveralPoints(t *testing.T) {
	both := &fake{kind: "both", name: "Both", points: []string{"first", "second"}}
	elsewhere := &fake{kind: "one", name: "One elsewhere", points: []string{"third"}}
	if err := Register([]Provider{both, elsewhere}); err != nil {
		t.Fatal("a kind on two points, or on another point than before, registers", err)
	}
	if n := len(slices.DeleteFunc(Registered(), func(p Provider) bool { return p != both })); n != 1 {
		t.Errorf("registered %d times", n)
	}
	for _, point := range []string{"first", "second"} {
		if p, ok := Lookup(point, "both"); !ok || p != both {
			t.Errorf("Lookup(%s) does not find it", point)
		}
	}
	if p, ok := Lookup("third", "one"); !ok || p != elsewhere {
		t.Error("Lookup finds the kind on the point of its own provider")
	}
	if Register([]Provider{&fake{kind: "both", name: "Again", points: []string{"second"}}}) == nil {
		t.Error("registered a kind twice on one point")
	}
}

type firstCore struct{ name string }
type secondCore interface{ Second() string }
type second struct{}

func (second) Second() string { return "second" }

func TestCoreOf(t *testing.T) {
	plug := &Plug{Kind: "both", Cores: []any{firstCore{"first"}, second{}}}
	if CoreOf[firstCore](plug).name != "first" || CoreOf[secondCore](plug).Second() != "second" {
		t.Error("CoreOf does not find each core")
	}
	if CoreOf[secondCore](&Plug{Kind: "bare"}) != nil {
		t.Error("a Plug without cores gives the zero value")
	}
	defer func() {
		if recover() == nil {
			t.Error("a Plug without the core asked for does not stop")
		}
	}()
	CoreOf[secondCore](&Plug{Kind: "first", Cores: []any{firstCore{}}})
}
