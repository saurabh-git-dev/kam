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
