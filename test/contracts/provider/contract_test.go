package contract

import (
	"context"
	"testing"

	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/points/externalconversation"
	"kam/internal/contracts/provider"
)

// both is a provider on two points at once: a code host and a chat service.
type both struct{}

const bothKind = "both"

type host struct{ codehost.Host }

func (both) Kind() string { return bothKind }
func (both) About() provider.About {
	return provider.About{Name: "Both", Points: []string{codehost.Families.Name, externalconversation.Families.Name}}
}

func (both) Register(*provider.Plug) error {
	codehost.Implement(bothKind, codehost.Family{
		Kinds:    []codehost.Kind{{ID: bothKind, Name: "Both"}},
		Open:     func(string, string, string) (codehost.Host, error) { return host{}, nil },
		Find:     func(context.Context, string, string) (string, error) { return "", nil },
		FilePath: func(string) (string, string, string, bool) { return "", "", "", false },
	})
	externalconversation.Families.Implement(bothKind, externalconversation.Family{Kind: externalconversation.Kind{ID: bothKind, Name: "Both"}})
	return nil
}

func TestSeveralPoints(t *testing.T) {
	Run(t, both{})
	if _, ok := codehost.Lookup(bothKind); !ok {
		t.Error("the code hosts do not list it")
	}
	if _, ok := externalconversation.Lookup(bothKind); !ok {
		t.Error("the chat services do not list it")
	}
	for _, point := range []string{codehost.Families.Name, externalconversation.Families.Name} {
		if _, ok := provider.Lookup(point, bothKind); !ok {
			t.Errorf("provider.Lookup(%s) does not find it", point)
		}
	}
	Run(t, both{})
}
