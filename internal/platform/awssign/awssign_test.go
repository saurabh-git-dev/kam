package awssign

import (
	"net/url"
	"testing"
)

func TestCanonicalQuery(t *testing.T) {
	got := CanonicalQuery(url.Values{"prefix": {"a b/c+d"}, "list-type": {"2"}, "a": {"2", "1"}, "a-b": {"x"}})
	if want := "a=1&a=2&a-b=x&list-type=2&prefix=a%20b%2Fc%2Bd"; got != want {
		t.Fatalf("%s, want %s", got, want)
	}
}
