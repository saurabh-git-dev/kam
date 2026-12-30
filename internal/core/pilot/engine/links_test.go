package engine

import (
	"encoding/json"
	"testing"
)

// A stored action keeps the kind of its relation, also once it is turned around for an undo.
func TestRelationKept(t *testing.T) {
	given := Field{Name: "relation", New: "b", NewText: "TST-2", Relation: "blocked_by"}
	raw, err := json.Marshal(given.Reverse())
	if err != nil {
		t.Fatal(err)
	}
	var kept Field
	if err := json.Unmarshal(raw, &kept); err != nil {
		t.Fatal(err)
	}
	if want := (Field{Name: "relation", Old: "b", OldText: "TST-2", Relation: "blocked_by"}); kept != want {
		t.Errorf("got %+v, want %+v", kept, want)
	}
	if raw, _ := json.Marshal(Field{Name: "title", New: "A"}); string(raw) != `{"name":"title","old":"","new":"A"}` {
		t.Errorf("a field without a relation is stored as %s", raw)
	}
}
