package backups

import (
	"encoding/json"
	"testing"
)

// Backups from when kam had workspaces name the workspace where the name of the kam is now.
func TestSummaryOfEarlierBackups(t *testing.T) {
	for raw, want := range map[string]string{
		`{"workspace":"Our team","people":3}`:                    "Our team",
		`{"instance":"Our team","people":3}`:                     "Our team",
		`{"instance":"Our team","workspace":"Older","people":3}`: "Our team",
	} {
		var s Summary
		if err := json.Unmarshal([]byte(raw), &s); err != nil || s.Instance != want || s.People != 3 {
			t.Errorf("%s read as %+v %v", raw, s, err)
		}
	}
	out, _ := json.Marshal(Summary{Instance: "Our team"})
	if string(out) != `{"instance":"Our team","people":0,"projects":0,"items":0,"wikiPages":0,"files":0}` {
		t.Error("written as", string(out))
	}
}
