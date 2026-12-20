package items

import (
	"strconv"
	"time"

	"kam/internal/core/items/queries"

	"github.com/google/uuid"
)

// Person is someone an answer names.
type Person struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// ActivityEntry is one line of an item's log: who did what, and when. From and To are the old and new value of a plain
// change, as names. The other fields are there only for the kinds that need them.
type ActivityEntry struct {
	ID         int64     `json:"id"`
	At         time.Time `json:"at"`
	Actor      Person    `json:"actor"`
	Via        string    `json:"via"`
	OnBehalfOf *Person   `json:"onBehalfOf"`
	Kind       string    `json:"kind"`
	From       *string   `json:"from"`
	To         *string   `json:"to"`
	// People are who an assignee change added and removed.
	People *PeopleChange `json:"people,omitempty"`
	// Comment is the comment that was written, edited or deleted: the Comments tab has its text.
	Comment *CommentRef `json:"comment,omitempty"`
	// Description is a change of the description, whose text …/activity/:entry reads.
	Description *DescriptionRef `json:"description,omitempty"`
	// Code is a link to code. Its title and address come from the Development panel, which checks the repository.
	Code *CodeRef `json:"code,omitempty"`
}

type PeopleChange struct {
	Added   []Person `json:"added"`
	Removed []Person `json:"removed"`
}

type CommentRef struct {
	ID      int64  `json:"id"`
	ReplyTo *int64 `json:"replyTo"`
	// Deleted is true when the comment is deleted, or deleted for good.
	Deleted bool `json:"deleted"`
}

type DescriptionRef struct {
	// Version is the description's version after the change, 0 for one older than versions.
	Version int    `json:"version"`
	Change  string `json:"change" enum:"added,edited,removed"`
}

type CodeRef struct {
	Kind   string `json:"kind"`
	Change string `json:"change" enum:"linked,unlinked,completed"`
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// activityEntry is a row of the log as the Activity tab reads it. live has the comments that are there.
func activityEntry(row queries.ItemHistoryRow, live map[int64]bool) ActivityEntry {
	entry := ActivityEntry{ID: row.ID, At: row.At.Time, Actor: Person{row.ActorID, row.Name}, Via: row.Via, Kind: row.Field}
	if row.OnBehalfOfID.Valid {
		entry.OnBehalfOf = &Person{row.OnBehalfOfID.Bytes, row.OnBehalfOf}
	}
	switch row.Field {
	case "assignee", "also assigned":
		entry.People = &PeopleChange{Added: []Person{}, Removed: []Person{}}
		if id, err := uuid.Parse(row.NewPerson); err == nil {
			entry.People.Added = append(entry.People.Added, Person{id, row.NewValue})
		}
		if id, err := uuid.Parse(row.OldPerson); err == nil {
			entry.People.Removed = append(entry.People.Removed, Person{id, row.OldValue})
		}
	case "comment", "comment deleted", "comment edited":
		id := row.ID
		if row.Field != "comment" {
			id, _ = strconv.ParseInt(row.NewValue, 10, 64)
		}
		entry.Comment = &CommentRef{ID: id, ReplyTo: row.ReplyTo, Deleted: !live[id]}
	case "description":
		entry.Description = &DescriptionRef{Version: int(row.DescriptionVersion), Change: row.TextChange}
	case "code":
		entry.Code = &CodeRef{Kind: row.OldValue, Change: row.NewValue}
	default:
		entry.From, entry.To = optional(row.OldValue), optional(row.NewValue)
	}
	return entry
}
