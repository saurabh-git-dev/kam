package items

import (
	"context"
	"strings"

	"kam/internal/core/app"
	"kam/internal/core/base"
	"kam/internal/core/items/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s Handlers) ItemDetails(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	item, err := s.Queries.ItemDetails(c.Request.Context(), queries.ItemDetailsParams(scope))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	history, err := s.Queries.ItemHistory(c.Request.Context(), queries.ItemHistoryParams(scope))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	assigned, err := s.Queries.AssignedLabels(c.Request.Context(), queries.AssignedLabelsParams{Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	relations, err := s.Queries.ListItemRelations(c.Request.Context(), queries.ListItemRelationsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	attachments, err := s.Queries.ListAttachments(c.Request.Context(), queries.ListAttachmentsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	links, err := s.Queries.ListItemLinks(c.Request.Context(), queries.ListItemLinksParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	edits, err := s.Queries.CommentEdits(c.Request.Context(), queries.CommentEditsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	history = withCommentEdits(history, edits)
	revised, err := s.Queries.RevisedTexts(c.Request.Context(), queries.RevisedTextsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	deleted, err := s.Queries.DeletedComments(c.Request.Context(), queries.DeletedCommentsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	replies, err := s.Queries.PilotReplies(c.Request.Context(), queries.PilotRepliesParams(scope))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	reactions, err := CommentReactions(c.Request.Context(), s.DB, scope.Actor, scope.Key, scope.ItemID, 0)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	shownRelations := make([]Relation, len(relations))
	for i, one := range relations {
		shownRelations[i] = Relation(one)
	}
	shownReplies := make([]PilotReply, len(replies))
	for i, one := range replies {
		shownReplies[i] = PilotReply(one)
	}
	c.JSON(200, ItemDetailsAnswer{Pilot: shownReplies, Links: links, AttachmentsEnabled: s.Attachments != nil, Attachments: attachments, Relations: shownRelations, Assigned: assigned, Item: item, History: history, Reactions: reactions, DeletedComments: deleted, Revised: revised})
}

func (s Handlers) BulkEditProperties(c *gin.Context) {
	var input BulkEditPropertiesInput
	problems, ok := base.Read(c, &input, 65536)
	if !ok {
		return
	}
	problems = append(problems, bulkIDs("#/itemIds", input.ItemIDs)...)
	problems = append(problems, badDays(map[string]*string{"dueDate": input.DueDate})...)
	if input.Priority == "" && input.Assignee == nil && input.DueDate == nil {
		problems = append(problems, base.FieldError{Pointer: "#", Detail: "Give a priority, an assignee or a due date to change."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	email := ""
	if input.Assignee != nil {
		email = strings.ToLower(strings.TrimSpace(*input.Assignee))
	}
	person := base.Me(c)
	count, err := s.Queries.BulkEditItemProperties(c.Request.Context(), queries.BulkEditItemPropertiesParams{
		Key: c.Param("key"), Actor: person.ID,
		ItemIds: input.ItemIDs, Priority: input.Priority, SetAssignee: input.Assignee != nil, Email: email, DueDate: input.DueDate,
	})
	if err != nil {
		itemEditError(c, err)
		return
	}
	if int(count) != len(input.ItemIDs) {
		base.Problem(c, base.NotFound, "")
		return
	}
	c.Status(204)
}

func (s Handlers) EditItem(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input EditItemInput
	problems, ok := base.Read(c, &input, 65536)
	if !ok {
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		problems = append(problems, base.FieldError{Pointer: "#/title", Detail: "Give this."})
	}
	problems = append(problems, badDays(map[string]*string{"startDate": input.StartDate, "dueDate": input.DueDate})...)
	if base.Refuse(c, problems...) {
		return
	}
	_, err := EditItem(c.Request.Context(), s.DB, queries.EditItemParams{Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID, Title: input.Title, Description: input.Description, Email: strings.ToLower(strings.TrimSpace(input.Assignee)), Priority: input.Priority, StartDate: input.StartDate, DueDate: input.DueDate})
	if err != nil {
		itemEditError(c, err)
		return
	}
	c.Status(204)
}

// badDays finds a day that the date format allows but items do not: one before 2000 or after 2199.
func badDays(days map[string]*string) []base.FieldError {
	var problems []base.FieldError
	for _, name := range []string{"startDate", "dueDate"} {
		if day, given := days[name]; given && !ValidDay(day) {
			problems = append(problems, base.FieldError{Pointer: "#/" + name, Detail: "Use a day from 2000 to 2199."})
		}
	}
	return problems
}

func (s Handlers) SaveDescription(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input SaveDescriptionInput
	if !base.BindUpTo(c, &input, 2*65536) {
		return
	}
	row, err := s.Queries.SaveDescription(c.Request.Context(), queries.SaveDescriptionParams{Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID, Description: input.Description, Was: input.Was, Files: input.Files})
	if err != nil {
		itemEditError(c, err)
		return
	}
	if !row.Saved {
		base.Problem(c, base.Conflict, "", base.Extra{"current": row.Current})
		return
	}
	if err := SaveTextVersion(c.Request.Context(), s.DB, scope.ItemID, nil, scope.Actor); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) Comment(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input CommentInput
	problems, ok := base.Read(c, &input, 65536)
	if !ok {
		return
	}
	input.Body = strings.TrimSpace(input.Body)
	if input.Body == "" {
		input.Body = CommentFilesText(len(input.Files))
	}
	if len(input.Files) > 0 {
		problems = append(problems, bulkIDs("#/files", input.Files)...)
	}
	if !ValidComment(input.Body) {
		problems = append(problems, base.FieldError{Pointer: "#/body", Detail: "Write a comment or attach a file."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	id, err := CommentItem(ctx, tx, CommentItemParams{Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID, Body: input.Body, ReplyTo: input.ReplyTo})
	if err == nil && len(input.Files) > 0 {
		var linked int64
		linked, err = LinkCommentFiles(ctx, tx, queries.LinkCommentFilesParams{CommentID: id, Files: input.Files})
		if err == nil && int(linked) != len(input.Files) {
			err = pgx.ErrNoRows
		}
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if MentionsPilot(input.Body) {
		s.Pilot.AskPilot(ctx, base.Me(c), queries.ItemDetailsParams(scope), id, input.Body)
	}
	// A comment has no address of its own; it is read with its item.
	base.Created(c, "/api/v1/projects/"+scope.Key+"/items/"+scope.ItemID.String(), nil)
}

func (s Handlers) ViewItem(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	if err := s.Queries.ViewItem(c.Request.Context(), queries.ViewItemParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor}); err != nil {
		base.ItemError(c, err)
		return
	}
	s.Announce(c.Request.Context(), app.PersonChannel(scope.Actor))
	c.Status(204)
}

// BulkEditPropertiesInput is what BulkEditProperties reads.
type BulkEditPropertiesInput struct {
	ItemIDs  []uuid.UUID `json:"itemIds,omitempty" check:"required,max=1680"`
	Priority string      `json:"priority,omitempty" enum:"none,low,medium,high,urgent"`
	// An email address; empty text unassigns.
	Assignee *string `json:"assignee,omitempty" check:"max=65536"`
	// A day such as 2026-12-31; empty text clears it.
	DueDate *string `json:"dueDate,omitempty" format:"date"`
}

// EditItemInput is what EditItem reads.
type EditItemInput struct {
	Title    string `json:"title,omitempty" check:"required,max=250"`
	Priority string `json:"priority,omitempty" check:"required" enum:"none,low,medium,high,urgent"`
	// An email address; empty text unassigns.
	Assignee string `json:"assignee,omitempty" check:"max=65536"`
	// What is left out stays as it is.
	Description *string `json:"description,omitempty" check:"max=10000"`
	// Days such as 2026-12-31; empty text clears one.
	StartDate *string `json:"startDate,omitempty" format:"date"`
	DueDate   *string `json:"dueDate,omitempty" format:"date"`
}

// SaveDescriptionInput is what SaveDescription reads.
type SaveDescriptionInput struct {
	Description string `json:"description,omitempty" check:"max=10000"`
	// Was is the description this one replaces, as the editor last read it.
	Was string `json:"was,omitempty" check:"max=131072"`
	// Files are the person's uploads that the text shows; they are kept with it. Files the text shows are kept anyway.
	Files []uuid.UUID `json:"files,omitempty" check:"max=50"`
}

// CommentInput is what Comment reads.
type CommentInput struct {
	// Body may be empty when files come with it.
	Body    string      `json:"body,omitempty" check:"max=10000"`
	Files   []uuid.UUID `json:"files,omitempty" check:"max=20"`
	ReplyTo *int64      `json:"replyTo,omitempty"`
}

// ItemDetailsAnswer is what ItemDetails answers.
type ItemDetailsAnswer struct {
	Pilot              []PilotReply                 `json:"pilot"`
	Links              []queries.ListItemLinksRow   `json:"links"`
	AttachmentsEnabled bool                         `json:"attachmentsEnabled"`
	Attachments        []queries.ListAttachmentsRow `json:"attachments"`
	Relations          []Relation                   `json:"relations"`
	Assigned           []uuid.UUID                  `json:"assigned"`
	Item               queries.ItemDetailsRow       `json:"item"`
	History            []queries.ItemHistoryRow     `json:"history"`
	// Revised names the texts with more than one version: 0 for the description, else a comment.
	Revised []int64 `json:"revised"`
	// Reactions to its comments, oldest first.
	Reactions []queries.CommentReactionsRow `json:"reactions"`
	// Deleted comments, which stand in their place as one line until they are deleted for good.
	DeletedComments []queries.DeletedCommentsRow `json:"deletedComments"`
}

// Relation is a link to another item. The database keeps its kind as text.
type Relation struct {
	ID           uuid.UUID `json:"id"`
	Kind         string    `json:"kind" enum:"blocks,implements,related,duplicate"`
	Outgoing     bool      `json:"outgoing"`
	Directed     bool      `json:"directed"`
	Locked       bool      `json:"locked"`
	OtherID      uuid.UUID `json:"otherId"`
	Number       int64     `json:"number"`
	Title        string    `json:"title"`
	OtherKey     string    `json:"otherKey"`
	CanEditOther bool      `json:"canEditOther"`
}

// PilotReply is Pilot's answer to a question in a comment. The database keeps its status as text.
//
// message, chat and suggests are only there for the person who asked. privateAnswer is an answer that read a project
// which keeps Pilot's findings out of other projects' comments: it is only for the person who asked, and is no comment.
type PilotReply struct {
	QuestionID    int64     `json:"questionId"`
	AnswerID      *int64    `json:"answerId"`
	PersonID      uuid.UUID `json:"personId"`
	Person        string    `json:"person"`
	Status        string    `json:"status" enum:"running,done,failed"`
	Message       string    `json:"message"`
	Chat          string    `json:"chat"`
	Suggests      bool      `json:"suggests"`
	PrivateAnswer string    `json:"privateAnswer"`
}
