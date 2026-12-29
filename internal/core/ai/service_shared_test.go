package ai

import "testing"

func TestWhereAChatIsSummarised(t *testing.T) {
	n := func(v int32) *int32 { return &v }
	for name, c := range map[string]struct {
		set, window *int32
		want        int32
	}{
		"the model's own value":             {n(300_000), n(1_000_000), 300_000},
		"never more than the window":        {n(300_000), n(128_000), 128_000},
		"its own value, window not known":   {n(90_000), nil, 90_000},
		"a small window keeps a share":      {nil, n(128_000), 76_800},
		"a large window is held to the cap": {nil, n(1_000_000), 200_000},
		"nothing known":                     {nil, nil, 0},
	} {
		if got := CompactAt(c.set, c.window); got != c.want {
			t.Errorf("%s: %d, want %d", name, got, c.want)
		}
	}
}
