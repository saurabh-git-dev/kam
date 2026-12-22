package codehosts

import "testing"

func TestMergedText(t *testing.T) {
	for _, c := range []struct {
		number  int64
		address string
		want    string
	}{
		{12, "https://github.com/acme/shop/pull/12", "PR merged: [#12](https://github.com/acme/shop/pull/12)"},
		{-12, "https://gitlab.example/acme/shop/-/merge_requests/12", "MR merged: [!12](https://gitlab.example/acme/shop/-/merge_requests/12)"},
		{12, "", "PR merged: #12"},
		{-12, "", "MR merged: !12"},
	} {
		if got := mergedText(c.number, c.address); got != c.want {
			t.Errorf("%d %q: got %q, want %q", c.number, c.address, got, c.want)
		}
	}
}
