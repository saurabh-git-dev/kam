package items

import (
	"time"

	"kam/internal/core/items/queries"
)

// File is a file of the item, of its description or of a comment.
type File struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Type    string    `json:"type"`
	Size    int64     `json:"size"`
	Sha256  string    `json:"sha256"`
	AddedBy Person    `json:"addedBy"`
	AddedAt time.Time `json:"addedAt"`
	// ModifiedMs is when the file was last changed on the uploader's computer, in milliseconds, or 0.
	ModifiedMs int64 `json:"modifiedMs"`
	// Missing says the file is not in the store any more.
	Missing bool `json:"missing"`
}

func fileOf(row queries.ListAttachmentsRow) File {
	return File{ID: row.ID.String(), Name: row.FileName, Type: row.MediaType, Size: row.SizeBytes, Sha256: row.Sha256,
		AddedBy: Person{row.UploadedBy, row.Uploader}, AddedAt: row.CreatedAt.Time, ModifiedMs: row.ModifiedMs, Missing: row.Missing}
}

// Comment is one comment with all that belongs to it. A deleted one keeps its place in its thread without its text.
type Comment struct {
	ID      int64   `json:"id"`
	Author  Person  `json:"author"`
	Body    *string `json:"body"`
	ReplyTo *int64  `json:"replyTo"`
	// Answers is the comment of the thread that this reply answers.
	Answers *int64 `json:"answers"`
	// FromPilot says Pilot wrote it, as an answer to the comment it answers.
	FromPilot  bool       `json:"fromPilot"`
	Via        string     `json:"via"`
	OnBehalfOf *Person    `json:"onBehalfOf"`
	CreatedAt  time.Time  `json:"createdAt"`
	EditedAt   *time.Time `json:"editedAt"`
	// Versions is how many versions its text has: more than 1 when it was edited.
	Versions  int               `json:"versions"`
	Deleted   *Deletion         `json:"deleted"`
	Reactions []CommentReaction `json:"reactions"`
	Files     []File            `json:"files"`
	Pilot     *PilotState       `json:"pilot"`
	Can       CommentRights     `json:"can"`
}

type Deletion struct {
	At time.Time `json:"at"`
	By *Person   `json:"by"`
}

// CommentReaction is one emoji on a comment, with who put it there in the order they did.
type CommentReaction struct {
	Emoji  string   `json:"emoji"`
	Count  int      `json:"count"`
	Mine   bool     `json:"mine"`
	People []Person `json:"people"`
}

// PilotState is Pilot's answer to a comment that asked it. Message, Chat, Suggests and PrivateAnswer are only for the
// person who asked.
type PilotState struct {
	Status        string  `json:"status" enum:"running,done,failed"`
	AnswerID      *int64  `json:"answerId"`
	AskedBy       Person  `json:"askedBy"`
	Message       *string `json:"message"`
	Chat          *string `json:"chat"`
	Suggests      bool    `json:"suggests"`
	PrivateAnswer *string `json:"privateAnswer"`
}

type CommentRights struct {
	Edit    bool `json:"edit"`
	Remove  bool `json:"remove"`
	Restore bool `json:"restore"`
	Purge   bool `json:"purge"`
}

// ItemCommentsAnswer is a page of threads, each with all its comments, oldest first. Next, when there are older
// threads, is what the next page is before.
type ItemCommentsAnswer struct {
	Comments []Comment `json:"comments"`
	Next     *int64    `json:"next"`
}

func timeOf(value interface{ Time() time.Time }) {}

// commentOf builds a comment from its row and what the page read beside it.
func commentOf(row queries.ThreadCommentsRow, reactions []queries.CommentReactionsRow, files []queries.ListAttachmentsRow, pilot *queries.PilotRepliesRow) Comment {
	one := Comment{ID: row.ID, Author: Person{row.AuthorID, row.Author}, ReplyTo: row.ReplyTo, Answers: row.Answers, FromPilot: row.FromPilot, Via: row.Via, CreatedAt: row.CreatedAt.Time,
		Versions: int(row.Versions), Reactions: []CommentReaction{}, Files: []File{}}
	if row.OnBehalfOfID.Valid {
		one.OnBehalfOf = &Person{row.OnBehalfOfID.Bytes, row.OnBehalfOf}
	}
	if row.EditedAt.Valid {
		one.EditedAt = &row.EditedAt.Time
	}
	deleted := row.DeletedAt.Valid
	if deleted {
		one.Deleted = &Deletion{At: row.DeletedAt.Time}
		if row.DeletedByID.Valid {
			one.Deleted.By = &Person{row.DeletedByID.Bytes, row.DeletedBy}
		}
	} else {
		one.Body = &row.Body
	}
	one.Can = CommentRights{Edit: !deleted && row.Own, Remove: !deleted && (row.Own || row.Manage),
		Restore: deleted && (row.Own || row.Manage), Purge: deleted && row.Manage}
	for _, r := range reactions {
		if r.CommentID != row.ID {
			continue
		}
		at := len(one.Reactions)
		for i, g := range one.Reactions {
			if g.Emoji == r.Emoji {
				at = i
			}
		}
		if at == len(one.Reactions) {
			one.Reactions = append(one.Reactions, CommentReaction{Emoji: r.Emoji, People: []Person{}})
		}
		g := &one.Reactions[at]
		g.Count++
		g.Mine = g.Mine || r.Mine
		g.People = append(g.People, Person{r.PersonID, r.Name})
	}
	for _, f := range files {
		if f.CommentID == row.ID {
			one.Files = append(one.Files, fileOf(f))
		}
	}
	if pilot != nil {
		one.Pilot = &PilotState{Status: pilot.Status, AnswerID: pilot.AnswerID, AskedBy: Person{pilot.PersonID, pilot.Person},
			Message: optional(pilot.Message), Chat: optional(pilot.Chat), Suggests: pilot.Suggests, PrivateAnswer: optional(pilot.PrivateAnswer)}
	}
	return one
}
