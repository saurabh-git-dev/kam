package base

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

type checkedStep struct {
	Title string `json:"title" check:"required,max=5"`
}

type checkedBody struct {
	Title    string        `json:"title" check:"required,max=5"`
	Note     string        `json:"note,omitempty" check:"max=3"`
	IDs      []uuid.UUID   `json:"ids" check:"min=1,max=2"`
	Seen     *bool         `json:"seen" check:"required"`
	Minutes  int           `json:"minutes,omitempty" check:"min=1,max=60"`
	Kind     string        `json:"kind,omitempty" enum:"a,b"`
	Day      *string       `json:"day,omitempty" format:"date"`
	Person   uuid.UUID     `json:"person" check:"required"`
	Steps    []checkedStep `json:"steps,omitempty"`
	Anything string        `json:"anything,omitempty"`
}

func TestCheckBody(t *testing.T) {
	yes, day := true, "2026-02-30"
	good := checkedBody{Title: "Hello", IDs: []uuid.UUID{uuid.New()}, Seen: &yes, Minutes: 5, Person: uuid.New()}
	if got := CheckBody(&good); len(got) != 0 {
		t.Fatalf("a good body has problems: %v", got)
	}
	bad := checkedBody{Title: "Too long", Note: "four", Minutes: 61, Kind: "c", Day: &day,
		Steps: []checkedStep{{Title: "ok"}, {}}, Anything: "a\x00b"}
	want := []FieldError{
		{"#/title", "Use at most 5 characters."},
		{"#/note", "Use at most 3 characters."},
		{"#/ids", "Give at least 1."},
		{"#/seen", "Give this."},
		{"#/minutes", "Use a number from 1 to 60."},
		{"#/kind", "Use one of: a, b."},
		{"#/day", "Use a date such as 2026-12-31."},
		{"#/person", "Give this."},
		{"#/steps/1/title", "Give this."},
		{"#/anything", "This can't hold a null character."},
	}
	if got := CheckBody(&bad); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
}
