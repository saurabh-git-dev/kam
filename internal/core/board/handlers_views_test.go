package board

import (
	"testing"

	"github.com/google/uuid"
)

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

func TestViewColumnDefaultIsOneOfItsStatuses(t *testing.T) {
	doing, review, done := uuid.New(), uuid.New(), uuid.New()
	column := ViewColumn{ID: "working", Name: "Working", States: []uuid.UUID{doing, review}, DefaultState: &review}
	if wrong := (viewDisplay{Columns: []ViewColumn{column}}).problems(); len(wrong) != 0 {
		t.Fatalf("a status of the column is a fine default, got %v", wrong)
	}
	column.DefaultState = &done
	wrong := (viewDisplay{Columns: []ViewColumn{column}}).problems()
	if len(wrong) != 1 || wrong[0].Pointer != "#/display/columns/0/defaultState" {
		t.Fatalf("a default outside the column is named, got %v", wrong)
	}
}
