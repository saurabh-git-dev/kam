package items

import (
	"time"

	"kam/internal/core/items/queries"

	"github.com/google/uuid"
)

type Person struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// Activity is one line of an item's log: who did what, and when. From and To are the old and new value of a plain
// change, as names. The other fields are there only for the kinds that need them.
type Activity struct {
	ID          int64           `json:"id"`
	At          time.Time       `json:"at"`
	Actor       Person          `json:"actor"`
	Via         string          `json:"via"`
	OnBehalfOf  *Person         `json:"onBehalfOf"`
	Kind        string          `json:"kind"`
	From        *string         `json:"from"`
	To          *string         `json:"to"`
	People      *PeopleChange   `json:"people,omitempty"`
	Comment     *CommentRef     `json:"comment,omitempty"`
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
	// Author is whose comment a reaction is on, for a reaction only.
	Author string `json:"author,omitempty"`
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

func activityOf(row queries.ItemHistoryRow, live map[int64]bool) Activity {
	entry := Activity{ID: row.ID, At: row.At.Time, Actor: Person{row.ActorID, row.Name}, Via: row.Via, Kind: row.Field}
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
	case "comment", "comment deleted", "comment edited", "comment restored":
		id := row.ID
		if row.CommentID != nil {
			id = *row.CommentID
		}
		entry.Comment = &CommentRef{ID: id, ReplyTo: row.ReplyTo, Deleted: !live[id]}
	case "reaction":
		// The emoji is the new value of a reaction and the old one of a reaction taken back.
		if row.CommentID != nil {
			entry.Comment = &CommentRef{ID: *row.CommentID, ReplyTo: row.ReplyTo, Deleted: !live[*row.CommentID], Author: row.CommentAuthor}
		}
		entry.From, entry.To = optional(row.OldValue), optional(row.NewValue)
	case "description":
		entry.Description = &DescriptionRef{Version: int(row.DescriptionVersion), Change: row.TextChange}
	case "code":
		entry.Code = &CodeRef{Kind: row.OldValue, Change: row.NewValue}
	default:
		entry.From, entry.To = optional(row.OldValue), optional(row.NewValue)
	}
	return entry
}
