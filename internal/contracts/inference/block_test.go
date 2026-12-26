package inference

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestOwnGoesOnlyToItsProvider(t *testing.T) {
	b := Block{Kind: KindThought, Own: &Own{Provider: "one", Data: json.RawMessage(`{"signature":"s"}`)}}
	if string(b.OwnFor("one")) != `{"signature":"s"}` || b.OwnFor("two") != nil || (Block{}).OwnFor("one") != nil {
		t.Fatal("own data reached the wrong provider")
	}
}

func TestBlocksRoundTrip(t *testing.T) {
	in := []Block{{Kind: KindText, Text: "Hi"}, {Kind: KindResult, ID: "c1", Text: "Shot", Attached: []Block{{Kind: KindImage, MediaType: "image/png", Data: []byte{1, 2}}}},
		{Kind: KindSearch, ID: "s1", Query: "q", Found: []Found{{URL: "https://a.example", Title: "A"}}}}
	out, err := Unpack(Pack(in...))
	if err != nil || string(Pack(out...)) != string(Pack(in...)) {
		t.Fatalf("got %s, %v", Pack(out...), err)
	}
	if string(Pack(Block{Kind: KindText, Text: "Hi"})) != `[{"kind":"text","text":"Hi"}]` {
		t.Fatal("empty fields are written:", string(Pack(Block{Kind: KindText, Text: "Hi"})))
	}
}

func TestWebSteps(t *testing.T) {
	for _, test := range []struct {
		block Block
		want  Step
	}{
		{Block{Kind: KindSearch, ID: "s", Query: "kam docs"}, Step{ID: "s", Text: "Searched the web for “kam docs”", Web: true}},
		{Block{Kind: KindSearch, ID: "s", Query: "q", Failed: true}, Step{ID: "s", Text: "Searched the web for “q”", Failed: true, Web: true}},
		{Block{Kind: KindPage, ID: "p", URL: "https://a.example", Title: "A"}, Step{ID: "p", Text: "Read", URL: "https://a.example", Title: "A", Web: true}},
		{Block{Kind: KindPage, ID: "p", URL: "javascript:alert(1)"}, Step{ID: "p", Text: "Tried to read a web page", Web: true}},
	} {
		if got := test.block.Step(); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%+v: got %+v", test.block, got)
		}
	}
	if note := (Block{Kind: KindPage, URL: "https://a.example"}).Note(); note != "(Read https://a.example)" {
		t.Error(note)
	}
}
