package imports

import (
	"encoding/json"
	"strings"
	"testing"

	"kam/internal/contracts/points/importer"
	"kam/internal/core/imports/queries"

	"github.com/google/uuid"
)

func TestMatchQuestion(t *testing.T) {
	done, ada, known := uuid.New(), uuid.New(), uuid.New()
	shown := Preview{
		Statuses: []StatusChoice{{Name: "Fertig", Guessed: true}, {Name: "Done"}},
		People:   []PersonChoice{{Name: "abyron"}, {Name: "Sam", Member: &known}},
		Table: &importer.Table{DatesOpen: true, Columns: []importer.Column{
			{Name: "Titel", Field: "title"},
			{Name: "Wer", Samples: []string{"kim"}, Frequent: []importer.Value{{Text: "lee", Count: 2}}},
			{Name: "Stand", Samples: []string{"Offen"}},
		}},
	}
	q := newMatchQuestion(shown, []queries.ImportStatesRow{{ID: done, Name: "Done", StateGroup: "completed"}}, []queries.ImportPeopleRow{{ID: ada, Name: "Ada Byron", Email: "ada@example.com"}})
	body, err := json.Marshal(q)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"Fertig", "abyron", "Ada Byron", "Wer", "Offen", `"datesOpen":true`} {
		if !strings.Contains(string(body), part) {
			t.Errorf("%q is not asked: %s", part, body)
		}
	}
	for _, part := range []string{"Titel", "Sam", "ada@example.com", ada.String(), `"title"`} {
		if strings.Contains(string(body), part) {
			t.Errorf("%q is sent: %s", part, body)
		}
	}
	var answer matchAnswer
	if err := json.Unmarshal([]byte(`{"columns":[{"field":"assignees","column":"Wer"},{"field":"status","column":"Wer"},{"field":"title","column":"Stand"},{"field":"labels","column":"Nope"}],
		"statuses":[{"name":"Fertig","state":"s1"},{"name":"Done","state":"s1"},{"name":"Offen","state":"s1"},{"name":"Fertig","state":"s9"}],
		"people":[{"name":"abyron","member":"m1"},{"name":"lee","member":"m1"},{"name":"kim","member":"s1"},{"name":"Sam","member":"m1"}],"dates":"month_first"}`), &answer); err != nil {
		t.Fatal(err)
	}
	got := q.accept(answer)
	if len(got.Columns) != 1 || got.Columns["assignees"] != "Wer" || len(got.Statuses) != 1 || got.Statuses["Fertig"] != done ||
		len(got.People) != 2 || got.People["abyron"] != ada || got.People["lee"] != ada || got.DayFirst == nil || *got.DayFirst {
		t.Fatalf("%+v", got)
	}
	if !newMatchQuestion(Preview{Statuses: []StatusChoice{{Name: "Done"}}}, nil, nil).empty() {
		t.Error("something is asked when all is matched")
	}
}
