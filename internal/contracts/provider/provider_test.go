package provider

import (
	"errors"
	"strings"
	"testing"
)

type fake struct {
	kind, name string
	err        error
	plugged    *Plug
}

func (f *fake) Kind() string           { return f.kind }
func (f *fake) About() About           { return About{Name: f.name, Point: "test"} }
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
