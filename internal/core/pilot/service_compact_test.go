package pilot

import (
	"testing"

	"kam/internal/core/pilot/queries"
)

func TestAChatIsSummarisedWhenItFillsMostOfItsWindow(t *testing.T) {
	n := func(v int32) *int32 { return &v }
	for _, c := range []struct {
		used, window *int32
		full         bool
	}{{nil, n(100), false}, {n(79), n(100), false}, {n(80), n(100), true}, {n(80), nil, false}, {n(1), n(0), false}} {
		if Full(c.used, c.window) != c.full {
			t.Errorf("%v of %v", c.used, c.window)
		}
	}
	rows := []queries.AIMessagesRow{{Role: "user", Content: make([]byte, 4000)}, {Role: "summary", Content: make([]byte, 400)}, {Role: "user", Content: make([]byte, 40)}}
	if tokens, estimated := ContextOf(nil, rows); tokens != 110 || !estimated {
		t.Fatal(tokens, estimated)
	}
	if tokens, estimated := ContextOf(n(5000), rows); tokens != 5000 || estimated {
		t.Fatal(tokens, estimated)
	}
}
