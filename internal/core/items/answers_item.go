package items

import (
	"strconv"
	"time"

	"kam/internal/core/items/queries"

	"github.com/google/uuid"
)

// ItemAnswer is an item as its page shows it, with its own fields at the top, and without its comments and its
// activities, which are read apart.
type ItemAnswer struct {
	ItemInfo
	Attachments Attachments    `json:"attachments"`
	Relations   []RelationInfo `json:"relations"`
	Counts      ItemTabCounts  `json:"counts"`
	Can         ItemRights     `json:"can"`
}

type ItemInfo struct {
	ID       uuid.UUID `json:"id"`
	Key      string    `json:"key"`
	Number   int64     `json:"number"`
	Title    string    `json:"title"`
	StateID  uuid.UUID `json:"stateId"`
	Priority string    `json:"priority"`
	// StartDate and DueDate are days, such as 2026-05-01.
	StartDate    *string    `json:"startDate"`
	DueDate      *string    `json:"dueDate"`
	SnoozedUntil *time.Time `json:"snoozedUntil"`
	CreatedAt    time.Time  `json:"createdAt"`
	CreatedBy    Person     `json:"createdBy"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	ArchivedAt   *time.Time `json:"archivedAt"`
	Assignees    []Person   `json:"assignees"`
	Watchers     []Person   `json:"watchers"`
	// Watching says whether the reader hears of the item's changes.
	Watching    bool        `json:"watching"`
	Labels      []uuid.UUID `json:"labels"`
	Description Description `json:"description"`
}

type Description struct {
	Text string `json:"text"`
	// Versions is how many versions the text has: more than 1 when it was edited.
	Versions int `json:"versions"`
}

// Attachments are the item's own files and its links. A comment's files come with the comment.
type Attachments struct {
	// Enabled says whether this server keeps files.
	Enabled bool       `json:"enabled"`
	Files   []ItemFile `json:"files"`
	Links   []Link     `json:"links"`
}

// ItemFile is a file of the item. Inline says the description shows it, or showed it, so the list of files leaves it
// out.
type ItemFile struct {
	File
	Inline bool `json:"inline"`
}

type Link struct {
	ID      uuid.UUID `json:"id"`
	URL     string    `json:"url"`
	Name    *string   `json:"name"`
	AddedBy Person    `json:"addedBy"`
	AddedAt time.Time `json:"addedAt"`
}

// RelationInfo is a link to another item that the reader may see. Outgoing says this item is the relation's source;
// Directed that the kind reads differently from each side. Locked: a duplicate of a cancelled item stays as it is.
type RelationInfo struct {
	ID       uuid.UUID   `json:"id"`
	Kind     string      `json:"kind" enum:"blocks,implements,related,duplicate"`
	Outgoing bool        `json:"outgoing"`
	Directed bool        `json:"directed"`
	Locked   bool        `json:"locked"`
	Item     RelatedItem `json:"item"`
	// CanEdit says whether the reader may change the other item.
	CanEdit bool `json:"canEdit"`
}

type RelatedItem struct {
	ID     uuid.UUID `json:"id"`
	Key    string    `json:"key"`
	Number int64     `json:"number"`
	Title  string    `json:"title"`
}

// ItemTabCounts is what the item's tabs count.
type ItemTabCounts struct {
	Comments    int64 `json:"comments"`
	Activities  int64 `json:"activities"`
	Relations   int   `json:"relations"`
	Attachments int   `json:"attachments"`
}

type ItemRights struct {
	Edit    bool `json:"edit"`
	Comment bool `json:"comment"`
	Manage  bool `json:"manage"`
}

func itemAnswer(key string, item queries.ItemDetailsRow, labels []uuid.UUID, files []queries.ListAttachmentsRow,
	links []queries.ListItemLinksRow, relations []queries.ListItemRelationsRow, counts queries.ItemCountsRow, enabled bool) ItemAnswer {
	info := ItemInfo{ID: item.ID, Key: key + "-" + strconv.FormatInt(item.Number, 10), Number: item.Number, Title: item.Title,
		StateID: item.StateID, Priority: item.Priority, StartDate: optional(item.StartDate), DueDate: optional(item.DueDate),
		CreatedAt: item.CreatedAt.Time, CreatedBy: Person{item.CreatedByID, item.CreatedBy}, UpdatedAt: item.UpdatedAt.Time,
		Assignees: []Person{}, Watchers: []Person{}, Watching: item.Watching, Labels: labels,
		Description: Description{Text: item.Description, Versions: int(item.DescriptionVersions)}}
	if info.Labels == nil {
		info.Labels = []uuid.UUID{}
	}
	if item.SnoozedUntil.Valid {
		info.SnoozedUntil = &item.SnoozedUntil.Time
	}
	if item.ArchivedAt.Valid {
		info.ArchivedAt = &item.ArchivedAt.Time
	}
	for i, id := range item.AssigneeIds {
		info.Assignees = append(info.Assignees, Person{id, item.AssigneeNames[i]})
	}
	for i, id := range item.WatcherIds {
		info.Watchers = append(info.Watchers, Person{id, item.Watchers[i]})
	}
	answer := ItemAnswer{ItemInfo: info, Attachments: Attachments{Enabled: enabled, Files: []ItemFile{}, Links: []Link{}},
		Relations: []RelationInfo{}, Can: ItemRights{Edit: item.CanEdit, Comment: item.CanComment, Manage: item.CanManage}}
	for _, f := range files {
		if f.CommentID == 0 {
			answer.Attachments.Files = append(answer.Attachments.Files, ItemFile{File: fileOf(f), Inline: !f.Standalone})
		}
	}
	for _, l := range links {
		answer.Attachments.Links = append(answer.Attachments.Links, Link{ID: l.ID, URL: l.Url, Name: l.Title,
			AddedBy: Person{l.AddedByID, l.AddedBy}, AddedAt: l.CreatedAt.Time})
	}
	for _, r := range relations {
		answer.Relations = append(answer.Relations, RelationInfo{ID: r.ID, Kind: r.Kind, Outgoing: r.Outgoing, Directed: r.Directed,
			Locked: r.Locked, CanEdit: r.CanEditOther,
			Item: RelatedItem{ID: r.OtherID, Key: r.OtherKey + "-" + strconv.FormatInt(r.Number, 10), Number: r.Number, Title: r.Title}})
	}
	shown := len(answer.Attachments.Links)
	for _, f := range answer.Attachments.Files {
		if !f.Inline {
			shown++
		}
	}
	answer.Counts = ItemTabCounts{Comments: counts.Comments, Activities: counts.Activities, Relations: len(answer.Relations), Attachments: shown}
	return answer
}
