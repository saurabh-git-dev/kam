package codehosts

import "testing"

func TestMergedText(t *testing.T) {
	for _, c := range []struct {
		host    string
		number  int64
		address string
		want    string
	}{
		{"github", 12, "https://github.com/acme/shop/pull/12", "PR merged: [#12](https://github.com/acme/shop/pull/12)"},
		{"gitlab", -12, "https://gitlab.example/acme/shop/-/merge_requests/12", "MR merged: [!12](https://gitlab.example/acme/shop/-/merge_requests/12)"},
		{"github", 12, "", "PR merged: #12"},
		{"gitlab", -12, "", "MR merged: !12"},
	} {
		if got := mergedText(c.host, c.number, c.address); got != c.want {
			t.Errorf("%s %d %q: got %q, want %q", c.host, c.number, c.address, got, c.want)
		}
	}
}
