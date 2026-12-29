package assistant

import "testing"

func TestEndResult(t *testing.T) {
	found := SubResult("Count the bugs", "Three are open.", false)
	stopped := SubResult("Count the late items", "Its time ran out.", true)
	if text, failed := EndResult([]SubEnd{{"Count the bugs", found}}); text != "Three are open." || failed {
		t.Fatalf("one result should be its text alone: %q %v", text, failed)
	}
	if text, failed := EndResult([]SubEnd{{"Count the late items", stopped}}); text != "Its time ran out." || !failed {
		t.Fatalf("one without a result should say why, as failed: %q %v", text, failed)
	}
	text, failed := EndResult([]SubEnd{{"Count the bugs", found}, {"Count the late items", stopped}})
	want := "**Count the bugs**\n\nThree are open.\n\n**Count the late items**\n\nThis part has no result. Its time ran out."
	if text != want || failed {
		t.Fatalf("several should come each under its task: %q %v", text, failed)
	}
	gone := SubResult("Count the old items", StoppedByPerson+"\n\nNotes: two read.", true)
	if ResultOf(gone) != "\n\nNotes: two read." {
		t.Fatalf("a stopped one should keep its notes: %q", gone)
	}
	if text, failed := EndResult([]SubEnd{{"Count the old items", gone}}); text != "" || failed {
		t.Fatalf("one the person stopped should post nothing: %q %v", text, failed)
	}
	if text, failed := EndResult([]SubEnd{{"Count the bugs", found}, {"Count the old items", gone}}); text != "Three are open." || failed {
		t.Fatalf("one the person stopped should be left out: %q %v", text, failed)
	}
}
