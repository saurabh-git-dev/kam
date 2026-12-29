package codehosts

import (
	"slices"
	"testing"

	"kam/internal/contracts/points/codehost"
)

func TestSubjectMentions(t *testing.T) {
	subject := codehost.Subject{Title: "ATL-1 ATL-2: fix", Body: "Closes atl-1, see XATLONG-3, ATL-0 and ATL-12a", Branch: "feature_atl-42_panel"}
	refs, numbers := subjectMentions(subject)
	if !slices.Equal(refs, []string{"ATL-1", "ATL-2", "ATL-42"}) || !slices.Equal(numbers, []int64{1, 2, 42}) {
		t.Fatalf("unexpected mentions %v %v", refs, numbers)
	}
}
