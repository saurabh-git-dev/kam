package assistant

import "testing"

// A text for everyone carries private context when it repeats words of a private passage that the person did not
// write in the request.
func TestPrivatelyCarries(t *testing.T) {
	var none *Privately
	if none.Used() || none.Carries("anything at all here now") {
		t.Fatal("nothing private was read")
	}
	p := &Privately{Asked: "remind us to check the release on Friday"}
	p.Read("The person: the salary review for Dana is due next week")
	for text, want := range map[string]bool{
		"Check the release on Friday":                      false,
		"Reminder: the salary review for Dana is due soon": true,
		"Check the release, and the salary review":         false,
	} {
		if got := p.Carries(text); got != want {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
}
