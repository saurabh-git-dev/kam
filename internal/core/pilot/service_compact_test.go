package pilot

import (
	"testing"

	"kam/internal/core/pilot/queries"
)

func TestASessionIsSummarisedWhereItsModelSays(t *testing.T) {
	n := func(v int32) *int32 { return &v }
	for _, c := range []struct {
		used      *int32
		compactAt int32
		full      bool
	}{{nil, 100, false}, {n(99), 100, false}, {n(100), 100, true}, {n(100), 0, false}} {
		if Full(c.used, c.compactAt) != c.full {
			t.Errorf("%v of %v", c.used, c.compactAt)
		}
	}
	rows := []queries.MessagesRow{{Role: "user", Content: make([]byte, 4000)}, {Role: "summary", Content: make([]byte, 400)}, {Role: "user", Content: make([]byte, 40)}}
	if tokens, estimated := ContextOf(nil, rows); tokens != 110 || !estimated {
		t.Fatal(tokens, estimated)
	}
	if tokens, estimated := ContextOf(n(5000), rows); tokens != 5000 || estimated {
		t.Fatal(tokens, estimated)
	}
}
