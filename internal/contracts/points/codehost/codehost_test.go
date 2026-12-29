package codehost

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestFindBranch(t *testing.T) {
	branches := []string{"main", "feature/panel"}
	look := func(asked *[]string) func(string) (Ref, error) {
		return func(name string) (Ref, error) {
			*asked = append(*asked, name)
			if slices.Contains(branches, name) {
				return Ref{Kind: Branch, Name: name}, nil
			}
			return Ref{}, ErrHidden
		}
	}
	var asked []string
	if found, err := FindBranch("feature/panel/src/app", look(&asked)); err != nil || found.Name != "feature/panel" ||
		!slices.Equal(asked, []string{"feature/panel/src/app", "feature/panel/src", "feature/panel"}) {
		t.Fatalf("got %+v %v after %q", found, err, asked)
	}
	asked = nil
	if _, err := FindBranch("gone/x", look(&asked)); !errors.Is(err, ErrHidden) || len(asked) != 2 {
		t.Fatalf("got %v after %q", err, asked)
	}
	// A deep folder is not asked about part by part.
	asked = nil
	if found, err := FindBranch("main"+strings.Repeat("/a", 30), look(&asked)); err != nil || found.Name != "main" || len(asked) != maxBranchParts {
		t.Fatalf("got %+v %v after %d", found, err, len(asked))
	}
	// Anything but ErrHidden stops the search.
	asked = nil
	stop := errors.New("down")
	if _, err := FindBranch("a/b", func(name string) (Ref, error) { asked = append(asked, name); return Ref{}, stop }); err != stop || len(asked) != 1 {
		t.Fatalf("got %v after %q", err, asked)
	}
}
