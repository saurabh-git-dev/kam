package notifications

import (
	"testing"
	"time"

	"kam/internal/core/notifications/channels/say"
	"kam/internal/core/notifications/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Email, Slack and web push all send what inRuns gives: one notice for a run of changes of one field.
func TestInRuns(t *testing.T) {
	person, item := uuid.New(), uuid.New()
	at := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	row := func(id int64, field, old, next string) queries.ChannelNoticesRow {
		r := queries.ChannelNoticesRow{ActivityID: id, ItemID: item, ProjectKey: "KAM", Number: 7, Title: "Fix login", Field: field,
			ActorName: "Dana", At: pgtype.Timestamptz{Time: at.Add(time.Duration(id) * time.Minute), Valid: true},
			ActivityField: field, ActivityOld: old, ActivityNew: next}
		if field == "priority" {
			r.PriorPriority, r.NextPriority = old, next
		}
		if field == "state" {
			r.ChangedState = next
		}
		return r
	}
	notices := inRuns([]queries.ChannelNoticesRow{
		row(3, "priority", "medium", "high"), row(1, "priority", "low", "medium"), row(2, "state", "Todo", "Done"),
		row(4, "state", "Done", "Review"), row(5, "priority", "high", "low"),
	}, person)
	var lines []string
	for _, n := range notices {
		lines = append(lines, say.What(n))
	}
	want := []string{"Dana changed the priority of KAM-7 to high", "KAM-7 was marked Review", "Dana changed the priority of KAM-7 to low"}
	if len(notices) != 3 || notices[0].PriorPriority != "low" || notices[1].ChangedState != "Review" || notices[2].PriorPriority != "high" {
		t.Fatalf("runs: %+v", notices)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Errorf("line %d: got %q, want %q", i, lines[i], want[i])
		}
	}
	mention := row(7, "description", "a", "b")
	mention.Mentioned = true
	if got := inRuns([]queries.ChannelNoticesRow{row(6, "description", "", "a"), mention}, person); len(got) != 2 {
		t.Errorf("a mention never folds: %d notices", len(got))
	}
}
