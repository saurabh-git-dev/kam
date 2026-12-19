package board

import "testing"

func TestViewDisplayLabelsAndAssignees(t *testing.T) {
	id := "6f1c2a7e-4b8d-4e2a-9c1d-2b3e4f5a6b7c"
	good := viewDisplay{Labels: []string{id, "none"}, Assignees: []string{"none", id}}
	if wrong := good.problems(); len(wrong) != 0 {
		t.Fatalf("ids and none are fine, got %v", wrong)
	}
	bad := viewDisplay{Labels: []string{id, "bug"}, Assignees: []string{"someone"}}
	wrong := bad.problems()
	if len(wrong) != 2 || wrong[0].Pointer != "#/display/labels/1" || wrong[1].Pointer != "#/display/assignees/0" {
		t.Fatalf("each wrong id is named, got %v", wrong)
	}
}
