package inference

import "testing"

func TestReadDefaultsRefusesAnUnknownField(t *testing.T) {
	if got := ReadDefaults([]byte(`[{"id":"a","name":"A","inputPrice":1}]`)); len(got) != 1 || *got[0].InputPrice != 1 {
		t.Fatalf("read %+v", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("a misspelled field was read without a word")
		}
	}()
	ReadDefaults([]byte(`[{"id":"a","name":"A","input_price":1}]`))
}

func TestUsageAddsToolCalls(t *testing.T) {
	var one Usage
	one.Count(WebSearch, 2)
	one.Count(WebFetch, 0)
	two := Usage{Calls: map[string]int64{WebSearch: 1, WebFetch: 1}}
	sum := one.Add(two)
	if sum.Calls[WebSearch] != 3 || sum.Calls[WebFetch] != 1 || len(one.Calls) != 1 || one.Calls[WebSearch] != 2 {
		t.Errorf("got %v from %v and %v", sum.Calls, one.Calls, two.Calls)
	}
}
