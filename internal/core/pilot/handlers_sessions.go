package pilot

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/ai"
	"kam/internal/core/base"
	"kam/internal/core/items"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s Handlers) ListSessions(c *gin.Context) {
	person := base.Me(c)
	search := strings.TrimSpace(c.Query("q"))
	if utf8.RuneCountInString(search) > 120 || !utf8.ValidString(search) || strings.ContainsRune(search, 0) {
		base.Problem(c, base.BadRequest, "")
		return
	}
	var page pgtype.UUID
	if value := c.Query("page"); value != "" && page.Scan(value) != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	usedBefore, after, ok := base.TimeCursor(c)
	if !ok {
		return
	}
	rows, err := s.Queries.Sessions(c.Request.Context(), queries.SessionsParams{Actor: person.ID, Search: search, PageID: page, UsedBefore: usedBefore, AfterID: after,
		Archived: c.Query("archived") == "true", Sessions: c.Query("sessions") == "true", Web: WebChats, Surface: c.Query("surface"), Attention: c.Query("attention") == "true"})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	next := ""
	if len(rows) == 200 {
		next = base.NextTime(true, rows[len(rows)-1].UsedAt, rows[len(rows)-1].ID)
	}
	listed := make([]SessionRow, len(rows))
	for i, row := range rows {
		listed[i] = SessionRow{ID: row.ID, Title: row.Title, UsedAt: row.UsedAt.Time, Archived: row.Archived, Surface: row.Surface, Working: row.Working,
			Unread: row.Unread, State: row.State, Kind: "session", Place: placeLabel(row.Surface)}
		listed[i].PlaceName, _ = placeOf(row.Surface, row.Origin)
		if row.ParentID.Valid {
			parent := uuid.UUID(row.ParentID.Bytes)
			listed[i].ParentID, listed[i].Kind = &parent, "sub"
		}
		if row.Collector {
			listed[i].Kind = "collector"
		}
	}
	base.List(c, listed, next)
}

// SessionRow is a chat or session in the person's list, with the name of the place it is in and how it stands.
type SessionRow struct {
	ID       uuid.UUID  `json:"id"`
	Title    string     `json:"title"`
	UsedAt   time.Time  `json:"usedAt"`
	Archived bool       `json:"archived"`
	Surface  string     `json:"surface"`
	ParentID *uuid.UUID `json:"parentId" nullable:"true"`
	Working  bool       `json:"working"`
	Unread   bool       `json:"unread"`
	State    string     `json:"state" enum:"working,done,empty,failed,stopped,timed_out,interrupted"`
	Kind     string     `json:"kind" enum:"session,sub,collector"`
	Place    string     `json:"place"`
	// PlaceName says where in the place it was asked, in the place's own words. Empty where the place can't say.
	PlaceName string `json:"placeName"`
}

// SessionFilters says what the person's chat list can show besides the chats in use: Archived and Pilot Sessions.
func (s Handlers) SessionFilters(c *gin.Context) {
	filters, err := s.Queries.SessionFilters(c.Request.Context(), queries.SessionFiltersParams{Actor: base.Me(c).ID, Web: WebChats})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer := SessionFiltersAnswer{Archived: filters.Archived, Sessions: filters.Sessions, Places: []SessionPlace{}}
	for _, kind := range filters.Places {
		answer.Places = append(answer.Places, SessionPlace{Surface: kind, Place: placeLabel(kind)})
	}
	c.JSON(200, answer)
}

// SessionStatus says whether Pilot is working on any of the person's chats, and whether any has an answer they have not seen.
func (s Handlers) SessionStatus(c *gin.Context) {
	status, err := s.Queries.SessionStatus(c.Request.Context(), base.Me(c).ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, SessionStatusAnswer{Working: status.Working, Unread: status.Unread})
}

// sessionScope turns project keys into a scope. No keys means every project the person can read, also later ones.
func (s Handlers) sessionScope(c *gin.Context, keys []string) ([]uuid.UUID, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	person := base.Me(c)
	projects, err := s.Queries.ProjectSettings(c.Request.Context(), person.ID)
	if err != nil {
		return nil, err
	}
	scope := make([]uuid.UUID, 0, len(keys))
	for _, key := range keys {
		i := slices.IndexFunc(projects, func(p queries.ProjectSettingsRow) bool { return p.Key == key })
		if i < 0 {
			return nil, pgx.ErrNoRows
		}
		scope = append(scope, projects[i].ID)
	}
	return scope, nil
}

// MentionablePeople lists who a question can point to: those this person already sees in projects and the wiki.
func (s Handlers) MentionablePeople(c *gin.Context) {
	person := base.Me(c)
	people, err := s.Queries.People(c.Request.Context(), person.ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.List(c, people, "")
}

func (s Handlers) NewSession(c *gin.Context) {
	var input NewSessionInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.Start != "" && input.Item == "" {
		problems = append(problems, base.FieldError{Pointer: "#/item", Detail: "A search for a cause or a plan needs a work item."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	person := base.Me(c)
	scope, err := s.sessionScope(c, input.Projects)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	var item pgtype.UUID
	if input.Item != "" {
		found, err := items.ItemReferences(ctx, s.DB, items.ItemReferencesParams{Actor: person.ID, Ids: []uuid.UUID{}, Keys: []string{input.Item}})
		// A chat is only about work that its person can open.
		if err == nil && (len(found) == 0 || found[0].Restricted) {
			err = pgx.ErrNoRows
		}
		if err != nil {
			base.ItemError(c, err)
			return
		}
		item = pgtype.UUID{Bytes: uuid.MustParse(found[0].ID), Valid: true}
	}
	var page pgtype.UUID
	if input.Page != nil {
		page = pgtype.UUID{Bytes: *input.Page, Valid: true}
	}
	id, err := s.Queries.CreateSession(ctx, queries.CreateSessionParams{Actor: person.ID, Scope: scope, ItemID: item, ReadOnly: input.ReadOnly, PageID: page,
		Surface: cmp.Or(input.Start, ChatSurface), Research: input.Start != ""})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.Created(c, "/api/v1/pilot/sessions/"+id.String(), NewSessionAnswer{ID: id})
}

func sessionPage(session queries.SessionRow) *SessionPage {
	if !session.PageID.Valid {
		return nil
	}
	return &SessionPage{ID: uuid.UUID(session.PageID.Bytes), Title: session.PageTitle}
}

func (s Handlers) ownSession(c *gin.Context) (queries.SessionRow, error) {
	person := base.Me(c)
	id, err := uuid.Parse(c.Param("session"))
	if err != nil {
		return queries.SessionRow{}, pgx.ErrNoRows
	}
	return s.Queries.Session(c.Request.Context(), queries.SessionParams{ID: id, Actor: person.ID})
}

func (s Handlers) ShowSession(c *gin.Context) {
	ctx := c.Request.Context()
	person := base.Me(c)
	session, err := s.ownSession(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if err := s.Queries.OpenedSession(ctx, queries.OpenedSessionParams{ID: session.ID, Actor: person.ID}); err != nil {
		base.ItemError(c, err)
		return
	}
	entries := []engine.Entry{}
	var filled int32
	estimated := true
	if !session.Locked {
		rows, err := s.Queries.Messages(ctx, queries.MessagesParams{SessionID: session.ID, Actor: person.ID})
		if err != nil {
			base.ItemError(c, err)
			return
		}
		var messages []engine.Message
		var endings []string
		var times []time.Time
		var files [][]engine.MessageFile
		// What waits for an answer is shown after everything else, where its answer will follow.
		var waiting []queries.MessagesRow
		rows = slices.DeleteFunc(rows, func(row queries.MessagesRow) bool {
			if row.State == "" {
				return false
			}
			waiting = append(waiting, row)
			return true
		})
		for _, row := range rows {
			list, err := filesOf(row.Files)
			if err != nil {
				base.ItemError(c, err)
				return
			}
			files = append(files, list)
			messages, endings, times = append(messages, engine.Message{Role: row.Role, Content: row.Content}), append(endings, row.Ending), append(times, row.CreatedAt.Time)
		}
		if entries, err = engine.Show(messages, endings, times, files); err != nil {
			base.ItemError(c, err)
			return
		}
		used, err := s.Queries.SessionRequestUsage(ctx, session.ID)
		if err != nil {
			base.ItemError(c, err)
			return
		}
		for i := range entries {
			if entries[i].Role != "assistant" {
				continue
			}
			row := rows[entries[i].Last]
			if row.Sub != "" {
				entries[i].Sub, entries[i].Parts = row.Sub, []engine.Piece{{Text: engine.ResultOf(entries[i].Parts[0].Text)}}
			}
			if entries[i].ID = row.ID; row.Good != nil {
				entries[i].Rating = &engine.Rating{Good: *row.Good, Reason: row.Reason, Note: row.Note}
			}
			if at := slices.IndexFunc(used, func(u queries.SessionRequestUsageRow) bool {
				return row.RequestID != nil && u.RequestID == *row.RequestID
			}); at >= 0 {
				entries[i].Used = &engine.Used{Tokens: used[at].Tokens, Cost: used[at].Cost, Model: used[at].Model, DurationMs: used[at].DurationMs}
			}
		}
		filled, estimated = ContextOf(session.ContextTokens, rows)
		for _, row := range waiting {
			text := engine.TextOf(engine.Message{Role: row.Role, Content: row.Content})
			list, err := filesOf(row.Files)
			if err != nil {
				base.ItemError(c, err)
				return
			}
			entries = append(entries, engine.Entry{Role: "user", At: row.CreatedAt.Time, Waiting: true, Parts: []engine.Piece{{Text: text}}, Files: engine.ShownFiles(list)})
		}
		if err := s.Service.markMissing(ctx, entries); err != nil {
			base.ItemError(c, err)
			return
		}
	}
	projects, err := s.Queries.ProjectSettings(ctx, person.ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	scope := []string{}
	for _, p := range projects {
		if slices.Contains(session.Scope, p.ID) {
			scope = append(scope, p.Key)
		}
	}
	answer := ShowSessionAnswer{ID: session.ID, Title: session.Title, Place: placeLabel(session.Surface), Item: session.Item, Page: sessionPage(session), Locked: session.Locked, Everything: session.Scope == nil, ReadOnly: session.ReadOnly, Projects: scope, Messages: entries, Research: session.Research, Web: session.Web, Working: session.Working, SubWorking: session.SubWorking,
		Surface: session.Surface, Archived: session.Archived, Model: modelOf(session.ModelID), Effort: session.Effort, ContextTokens: filled,
		ContextEstimated: estimated, Notes: []string{}}
	facts, err := s.Queries.SessionFacts(ctx, queries.SessionFactsParams{Actor: person.ID, Ids: []uuid.UUID{session.ID}})
	if err != nil || len(facts) != 1 {
		base.ItemError(c, cmp.Or(err, pgx.ErrNoRows))
		return
	}
	answer.About = factsOf(facts[0], session.ParentID.Valid)
	// A locked chat shows nothing of what it read.
	if session.Locked {
		answer.About.ResultStart, answer.About.LastStep, answer.About.Failure = "", "", ""
	}
	answer.PlaceName, answer.PlaceLink = placeOf(session.Surface, facts[0].Origin)
	if surface, ok := pilotpoint.Lookup(session.Surface); ok {
		answer.Elsewhere = surface.Post != nil
	}
	if session.ParentID.Valid {
		answer.Parent = &SessionParent{ID: session.ParentID.Bytes, Title: session.ParentTitle}
		if !session.Locked {
			answer.Task = facts[0].Task
		}
	}
	if !session.Locked && facts[0].Notes > 0 {
		if answer.Notes, err = s.Queries.SessionNotes(ctx, session.ID); err != nil {
			base.ItemError(c, err)
			return
		}
	}
	c.JSON(200, answer)
}

func modelOf(id pgtype.UUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	model := uuid.UUID(id.Bytes)
	return &model
}

// CompactSession summarises the chat so far, so that the model reads the summary in place of the messages before it.
func (s Handlers) CompactSession(c *gin.Context) {
	session, err := s.ownSession(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if session.Working {
		aiError(c, Refusal{Status: 409, Message: "Pilot is still working on this. Wait until it finishes, or stop it."})
		return
	}
	if session.Locked {
		aiError(c, Refusal{Status: 409, Message: "This chat is locked, because you no longer have access to a project it has read. Start a new chat."})
		return
	}
	if off, err := s.Service.PlaceTurnedOff(c.Request.Context(), session.Surface); err != nil || off {
		if err == nil {
			err = Refusal{Status: 409, Message: "An admin turned Pilot off here."}
		}
		aiError(c, err)
		return
	}
	who, _, err := s.aiProjects(c)
	if err != nil {
		aiError(c, err)
		return
	}
	// It keeps going when the person closes the page, because the call is billed either way.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), aiTimeout)
	defer cancel()
	writer := http.NewResponseController(c.Writer)
	_ = writer.SetReadDeadline(time.Now().Add(aiTimeout + 15*time.Second))
	_ = writer.SetWriteDeadline(time.Now().Add(aiTimeout + 15*time.Second))
	if err := s.Service.CompactSession(ctx, who, session.ID); err != nil {
		aiError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) ChangeSession(c *gin.Context) {
	person := base.Me(c)
	id, err := uuid.Parse(c.Param("session"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	var input ChangeSessionInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	change := queries.ChangeSessionParams{ID: id, Actor: person.ID, ReadOnly: input.ReadOnly, Archived: input.Archived}
	if input.Title != nil {
		title := strings.Join(strings.Fields(*input.Title), " ")
		if !support.ValidName(title) {
			problems = append(problems, base.FieldError{Pointer: "#/title", Detail: "Give it a title of up to 120 characters."})
		}
		change.Title = &title
	}
	if base.Refuse(c, problems...) {
		return
	}
	if input.Projects != nil {
		change.SetScope = true
		if change.Scope, err = s.sessionScope(c, *input.Projects); err != nil {
			base.ItemError(c, err)
			return
		}
	}
	count, err := s.Queries.ChangeSession(c.Request.Context(), change)
	if err == nil && count == 0 {
		err = pgx.ErrNoRows
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) RemoveSession(c *gin.Context) {
	person := base.Me(c)
	id, err := uuid.Parse(c.Param("session"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	count, err := s.Queries.DeleteSession(c.Request.Context(), queries.DeleteSessionParams{ID: id, Actor: person.ID})
	if err == nil && count == 0 {
		err = pgx.ErrNoRows
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// Ask answers one message. The reply is a line of JSON for each piece of text and each lookup.
// The answer goes on when the connection closes, and ends when the person presses Stop.
func (s Handlers) Ask(c *gin.Context) {
	var input AskInput
	problems, ok := base.Read(c, &input, 65536)
	if !ok {
		return
	}
	input.Text = strings.TrimSpace(input.Text)
	again := input.Retry || input.Continue
	if input.Text == "" && !again {
		problems = append(problems, base.FieldError{Pointer: "#/text", Detail: "Write a question."})
	} else if input.Text != "" && again {
		problems = append(problems, base.FieldError{Pointer: "#/text", Detail: "Leave the text out to try again or continue."})
	}
	if input.Retry && input.Continue {
		problems = append(problems, base.FieldError{Pointer: "#/continue", Detail: "Either try again or continue."})
	}
	pointed, ok := engine.PointedTo(input.Sources)
	if !ok {
		problems = append(problems, base.FieldError{Pointer: "#/sources", Detail: "Point to work items by their keys, and to pages and people by their ids."})
	}
	var page string
	if input.Writing != nil {
		var err error
		if page, err = engine.InPage(input.Writing.Passage); err != nil {
			problems = append(problems, base.FieldError{Pointer: "#/writing/selected", Detail: "The selected text seems to hold a password or a key, so it was not sent. Select the text without it."})
		}
	}
	if slices.ContainsFunc(input.Repositories, func(name string) bool { return name == "" || len(name) > 300 }) {
		problems = append(problems, base.FieldError{Pointer: "#/repositories", Detail: "Name each repository, in at most 300 characters."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	session, err := s.ownSession(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	place := engine.FromItem(session.Item)
	if input.Writing != nil {
		place = page
		session.ReadOnly = true
	}
	research, web := session.Research, session.Web
	if input.Research != nil {
		research = *input.Research
	}
	if input.Web != nil {
		web = *input.Web
	}
	// A search for a cause or a plan is about the chat's item, and its first question says which.
	start := ""
	if session.Surface == "cause" || session.Surface == "plan" {
		start = session.Surface
	}
	if session.Working {
		aiError(c, Refusal{Status: 409, Message: "Pilot is still working on this. Wait until it finishes, or stop it."})
		return
	}
	if session.Locked {
		aiError(c, Refusal{Status: 409, Message: "This chat is locked, because you no longer have access to a project it has read. Start a new chat."})
		return
	}
	if off, err := s.Service.PlaceTurnedOff(c.Request.Context(), session.Surface); err != nil || off {
		if err == nil {
			err = Refusal{Status: 409, Message: "An admin turned Pilot off here."}
		}
		aiError(c, err)
		return
	}
	who, projects, err := s.aiProjects(c)
	if err != nil {
		aiError(c, err)
		return
	}
	// Only the person reads a private chat, so it may read whatever repositories their own accounts open.
	who.Wider = true
	for _, key := range session.ReadProjects {
		if !slices.Contains(who.Projects, key) {
			aiError(c, Refusal{Status: 409, Message: "AI is now turned off in " + key + ", which this chat has read. Start a new chat."})
			return
		}
	}
	person := base.Me(c)
	ctx := c.Request.Context()
	var names []string
	who.Projects = slices.DeleteFunc(who.Projects, func(key string) bool {
		i := slices.IndexFunc(projects, func(p queries.ProjectSettingsRow) bool { return p.Key == key })
		if session.Scope != nil && !slices.Contains(session.Scope, projects[i].ID) {
			return true
		}
		if !projects[i].Archived {
			names = append(names, projects[i].Name+" ("+key+")")
		}
		if !session.ReadOnly {
			AllowChanges(&who, projects[i])
		}
		return false
	})
	who.Reach = reachOf(session.Surface, "")
	who.Private = &engine.Privately{Asked: input.Text}
	a := Answer{Service: s.Service, Who: who, Chat: session.ID, Research: research, Thoughts: input.Writing == nil, NoLookups: input.Writing != nil && !input.Writing.Look, Sources: &Sources{Service: s.Service, Person: person}}
	if a.Web, err = s.Service.Web(ctx); err != nil {
		base.ItemError(c, err)
		return
	}
	a.Web.On = a.Web.On && web
	if a.Outside, err = s.Service.OutsideFor(ctx, who, false, session.ReadProjects); err != nil {
		base.ItemError(c, err)
		return
	}
	defer a.Outside.Close()
	own, effort := session.ModelID, session.Effort
	if input.Model != nil {
		own, effort = pgtype.UUID{Bytes: *input.Model, Valid: true}, input.Effort
	}
	choice, err := s.Service.SessionModel(ctx, own, effort)
	if err != nil {
		aiError(c, err)
		return
	}
	models, _, err := s.Service.SessionChoices(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	at := slices.IndexFunc(models, func(m ai.Available) bool { return m.ID == choice.Model })
	listing := fileListing{place: placeLabel(session.Surface)}
	if at >= 0 {
		listing.reads = models[at].Reads
	}
	if at >= 0 && models[at].ContextWindow != nil {
		a.Window = *models[at].ContextWindow
	}
	if at >= 0 {
		a.CompactAt = models[at].CompactAt
	}
	// A model without web tools answers without the web. The chat says so beside its web button.
	a.Web.On = a.Web.On && at >= 0 && len(models[at].Web) > 0
	if a.Web.On {
		a.Web.Tools = models[at].Web
	}
	// A chat that fills most of its model's window is summarised before the next question.
	if !again && Full(session.ContextTokens, a.CompactAt) {
		if err := s.Service.CompactSession(ctx, who, session.ID); err != nil {
			aiError(c, err)
			return
		}
	}
	var last string
	var drop int64
	var attached []byte
	if a.History, last, drop, err = s.Service.SessionHistory(ctx, session.ID, person.ID, input.Retry, input.Continue, &listing); err != nil {
		aiError(c, err)
		return
	}
	switch {
	case input.Retry:
		if last != "user" {
			aiError(c, Refusal{Status: 409, Message: "There is nothing to try again."})
			return
		}
	case input.Continue:
		if drop == 0 {
			a.History = append(a.History, engine.GoOn())
		}
	default:
		if len(a.History) == 0 && start != "" && session.Item != "" {
			place += engine.Researching(start, session.Item, input.Repositories)
		}
		earlier, err := s.Service.EarlierActions(ctx, session.ID)
		if err != nil {
			base.ItemError(c, err)
			return
		}
		if input.Writing == nil {
			channels, err := s.Service.ReminderChannels(ctx, person.ID)
			if err != nil {
				base.ItemError(c, err)
				return
			}
			place += channels
		}
		added, err := s.Queries.SessionFiles(ctx, queries.SessionFilesParams{Ids: input.Files, SessionID: session.ID, Actor: person.ID})
		if err != nil {
			base.ItemError(c, err)
			return
		}
		if len(added) != len(slices.Compact(slices.Clone(input.Files))) {
			base.Refuse(c, base.FieldError{Pointer: "#/files", Detail: "A file is no longer in this chat. Add it again."})
			return
		}
		files := make([]engine.SessionFile, 0, len(added))
		for _, file := range added {
			files = append(files, engine.SessionFile{ID: file.ID, Name: file.FileName, MediaType: file.MediaType, Size: file.SizeBytes})
		}
		memory, err := s.Service.remember(ctx, &a.Who, engine.RememberedAt{Surface: session.Surface})
		if err != nil {
			base.ItemError(c, err)
			return
		}
		question := engine.Question(input.Text, s.Service.Today(ctx, person.ID), person.Name, names, who.Suggests, who.Acts, place+pointed+a.Web.Context()+a.Outside.Context()+memory, earlier)
		a.History = append(a.History, engine.WithFiles(question, files, listing.reads))
		if attached, err = uploadedFiles(files); err != nil {
			base.ItemError(c, err)
			return
		}
	}
	// The server's normal deadlines are shorter than an answer. A passed read deadline would also cancel the request.
	longest := s.Service.answerTime(ctx, false, research)
	writer := http.NewResponseController(c.Writer)
	_ = writer.SetReadDeadline(time.Now().Add(longest + 15*time.Second))
	_ = writer.SetWriteDeadline(time.Now().Add(longest + 15*time.Second))
	if a.Providers, err = s.Service.SessionProviders(ctx, choice.Model, choice.Effort); err == nil {
		a.Asking, err = s.Service.Begin(ctx, &a.Providers, who, Request{Kind: KindAnswer, Research: research, Chat: session.ID})
	}
	if err != nil {
		aiError(c, err)
		return
	}
	title := SessionTitle(input.Text)
	if start != "" && session.Item != "" {
		title = engine.ResearchTitle(start, session.Item)
	}
	settle := func(status string) { a.Asking.End(ctx, status) }
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if input.Retry || drop != 0 {
			if err := q.DropUnfinishedAnswer(ctx, queries.DropUnfinishedAnswerParams{SessionID: session.ID, First: drop}); err != nil {
				return err
			}
		} else if err := q.AddMessage(ctx, queries.AddMessageParams{SessionID: session.ID, Role: "user", Content: a.History[len(a.History)-1].Content, Files: attached, Text: input.Text}); err != nil {
			return err
		}
		if input.Model != nil {
			if err := q.SetSessionModel(ctx, queries.SetSessionModelParams{ModelID: *input.Model, Effort: input.Effort, ID: session.ID}); err != nil {
				return err
			}
		}
		if research != session.Research {
			if err := q.SetSessionResearch(ctx, queries.SetSessionResearchParams{Research: research, ID: session.ID}); err != nil {
				return err
			}
		}
		if web != session.Web {
			if err := q.SetSessionWeb(ctx, queries.SetSessionWebParams{Web: web, ID: session.ID}); err != nil {
				return err
			}
		}
		if err := q.StartWorking(ctx, queries.StartWorkingParams{Usage: a.Asking.Number, ID: session.ID}); err != nil {
			return err
		}
		// Writing restores an archived chat, but a reminder's stays archived until the person restores it.
		return q.TouchSession(ctx, queries.TouchSessionParams{ID: session.ID, Title: title, Restore: session.Surface != ReminderSurface})
	})
	if err != nil {
		settle("failed")
		base.ItemError(c, err)
		return
	}

	c.Header("Content-Type", "application/x-ndjson")
	// A proxy that compresses the answer could hold its lines back.
	c.Header("Cache-Control", "no-store, no-transform")
	c.Header("X-Accel-Buffering", "no")
	c.Status(200)
	var mu sync.Mutex
	encoder := json.NewEncoder(c.Writer)
	a.Emit = func(v any) {
		mu.Lock()
		defer mu.Unlock()
		// The request context reports a closed connection, so a failed write needs no handling.
		if encoder.Encode(v) == nil {
			c.Writer.Flush()
		}
	}
	// It goes on when the person closes the page, and ends when they press Stop.
	work, stop := context.WithCancelCause(context.WithoutCancel(ctx))
	defer stop(nil)
	run, cancel := context.WithTimeout(work, longest)
	defer cancel()
	ended := s.Service.RenewAnswerLease(work, session.ID, a.Asking.Number, func() { stop(ErrStopped) })
	// Empty pieces keep proxies from closing a quiet connection while the model thinks.
	a.Emit(SessionQuiet{})
	quiet := make(chan struct{})
	var pinging sync.WaitGroup
	pinging.Go(func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-quiet:
				return
			case <-ticker.C:
				a.Emit(SessionQuiet{})
			}
		}
	})
	ending, message := "", ""
	defer func() {
		close(quiet)
		pinging.Wait()
		// Before the last line, because the next question may follow it at once.
		ended()
		// What the person wrote meanwhile waits in the chat, and is answered next.
		go s.Service.answerSession(context.WithoutCancel(ctx), session.ID, "message")
		// An answer that was cut off, declined or limited was still answered.
		switch ending {
		case "stopped", "failed":
			settle(ending)
		case "empty":
			settle("failed")
		default:
			settle("done")
		}
		a.Emit(SessionEnd{End: true, Ending: ending, Message: message})
	}()

	partial, err := a.Run(run)
	if err == nil {
		return
	}
	var refusal Refusal
	switch {
	case errors.Is(context.Cause(work), ErrStopped):
		ending = "stopped"
	case errors.Is(run.Err(), context.DeadlineExceeded):
		ending, message = "limit", "This took too long."
	case errors.As(err, &refusal):
		ending, message = "limit", refusal.Message
	case errors.Is(err, ErrEmpty):
		ending = "empty"
	case errors.Is(err, engine.ErrDeclined):
		// What a declined answer said so far is not meant to be read.
		ending, partial = "declined", ""
	case errors.Is(err, engine.ErrCutOff):
		ending = "cut_off"
	case errors.Is(err, engine.ErrKey):
		ending, message = "failed", KeyProblem
	default:
		if ending = "failed"; engine.Failure(err) == "balance" {
			message = BalanceProblem
		}
		log.Printf("AI request failed (chat, %s)", engine.Reason(err))
	}
	save, done := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer done()
	// The chat may have been deleted meanwhile.
	if err := s.Queries.AddMessage(save, queries.AddMessageParams{SessionID: session.ID, Role: "assistant", Content: engine.PartialAnswer(partial).Content, Ending: ending, RequestID: a.Asking.Request()}); err != nil {
		log.Print("A chat answer could not be saved")
	}
}

func (s Handlers) StopAnswer(c *gin.Context) {
	id, err := uuid.Parse(c.Param("session"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	count, err := s.Queries.StopAnswer(c.Request.Context(), queries.StopAnswerParams{ID: id, Actor: base.Me(c).ID})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if count == 0 {
		base.Problem(c, base.NotFound, "")
		return
	}
	c.Status(204)
}

func (s Handlers) Repositories(c *gin.Context) {
	who, projects, err := s.aiProjects(c)
	if err != nil {
		aiError(c, err)
		return
	}
	places, found, missing := []ResearchProject{}, []ResearchRepository{}, false
	asked := c.QueryArray("project")
	for _, p := range projects {
		if slices.Contains(who.Projects, p.Key) && (len(asked) == 0 || slices.Contains(asked, p.Key)) {
			places = append(places, ResearchProject{p.Key, p.ReadSource, p.CanManage})
		}
	}
	who.Source = slices.DeleteFunc(who.Source, func(key string) bool { return len(asked) > 0 && !slices.Contains(asked, key) })
	if len(who.Source) > 0 {
		sources := &Sources{Service: s.Service, Person: base.Me(c)}
		all, gone, err := sources.Repositories(c.Request.Context(), who)
		if err != nil {
			base.ItemError(c, err)
			return
		}
		missing = gone
		for _, one := range all {
			found = append(found, ResearchRepository{one.Name, one.Projects, one.Broken})
		}
	}
	c.JSON(200, RepositoriesAnswer{Projects: places, Missing: missing, Repositories: found})
}

type ListSessionsQuery struct {
	base.Paging
	Page string `json:"page,omitempty" format:"uuid"`
	Q    string `json:"q,omitempty"`
	// Archived lists only archived chats; without it, only the others.
	Archived bool `json:"archived,omitempty"`
	// Sessions lists the sessions of every other place instead of the web chats, archived or not.
	Sessions bool `json:"sessions,omitempty"`
	// Surface narrows the list to the sessions of one surface.
	Surface string `json:"surface,omitempty"`
	// Attention lists only what ended badly, or has a sub session that did: failed, without an answer, out of time or
	// interrupted.
	Attention bool `json:"attention,omitempty"`
}

type SessionFiltersAnswer struct {
	Archived bool `json:"archived"`
	// Sessions says the person has sessions in places other than Pilot Chat, which Pilot Sessions lists.
	Sessions bool `json:"sessions"`
	// Places are the surfaces those sessions are in.
	Places []SessionPlace `json:"places"`
}

// SessionPlace is a surface that sessions are in, with the place people know it as, such as Slack.
type SessionPlace struct {
	Surface string `json:"surface"`
	Place   string `json:"place"`
}

// SessionParent is the session that opened a sub session.
type SessionParent struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
}

type SessionStatusAnswer struct {
	Working bool `json:"working"`
	Unread  bool `json:"unread"`
}

type NewSessionInput struct {
	Projects []string   `json:"projects,omitempty" check:"max=1000" doc:"Project keys; none means every project."`
	Item     string     `json:"item,omitempty" check:"max=4000" doc:"The key of a work item."`
	ReadOnly bool       `json:"readOnly,omitempty"`
	Page     *uuid.UUID `json:"page,omitempty"`
	// Start begins the chat as a search for a cause or a plan for its item, in research mode.
	Start string `json:"start,omitempty" enum:",cause,plan" doc:"Needs an item."`
}

type ChangeSessionInput struct {
	Title    *string   `json:"title,omitempty" check:"max=4000" doc:"Up to 120 characters once spaces are tidied."`
	Projects *[]string `json:"projects,omitempty" check:"max=1000"`
	ReadOnly *bool     `json:"readOnly,omitempty"`
	// Archived puts the chat away or brings it back.
	Archived *bool `json:"archived,omitempty"`
}

type AskInput struct {
	Text  string `json:"text,omitempty" check:"max=10000" doc:"Needed unless retry or continue, and left out with them."`
	Retry bool   `json:"retry,omitempty"`
	// Continue goes on with an answer that was cut off, and keeps what it has.
	Continue bool `json:"continue,omitempty"`
	// Files were added to the chat for this question. Not with retry or continue.
	Files        []uuid.UUID     `json:"files,omitempty" check:"max=10"`
	Sources      []engine.Source `json:"sources,omitempty" check:"max=20"`
	Repositories []string        `json:"repositories,omitempty" check:"max=20" doc:"Each of 1 to 300 bytes."`
	// Writing asks for text for a wiki page. Without Look, Pilot only works with the text it gets.
	Writing *AskWriting `json:"writing,omitempty"`
	// Model is the model to ask from now on, which the chat keeps, with how hard it thinks. Left out, the chat's own
	// model is asked, else the one set for chats.
	Model  *uuid.UUID `json:"model,omitempty"`
	Effort string     `json:"effort,omitempty" enum:",none,minimal,low,medium,high,xhigh,max" doc:"Empty is the model's own."`
	// Research looks up more, for longer, for this question, and the chat keeps the choice. Left out, the chat's
	// last choice.
	Research *bool `json:"research,omitempty"`
	// Web lets the chat read the web, where the workspace allows it, and the chat keeps the choice. Left out, the
	// chat's last choice.
	Web *bool `json:"web,omitempty"`
}

type AskWriting struct {
	engine.Passage
	Look bool `json:"look,omitempty"`
}

type ResearchProject struct {
	Key       string `json:"key"`
	Allowed   bool   `json:"allowed"`
	CanManage bool   `json:"canManage"`
}

type ResearchRepository struct {
	Name     string   `json:"name"`
	Projects []string `json:"projects"`
	Problem  string   `json:"problem"`
}

type RepositoriesQuery struct {
	Project []string `json:"project,omitempty"`
}

type NewSessionAnswer struct {
	ID uuid.UUID `json:"id"`
}

type RepositoriesAnswer struct {
	Projects     []ResearchProject    `json:"projects"`
	Missing      bool                 `json:"missing"`
	Repositories []ResearchRepository `json:"repositories"`
}

type SessionPage struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
}

// ShowSessionAnswer is a chat with its messages. A locked chat shows none.
type ShowSessionAnswer struct {
	ID         uuid.UUID      `json:"id"`
	Title      string         `json:"title"`
	Item       string         `json:"item"`
	Page       *SessionPage   `json:"page"`
	Locked     bool           `json:"locked"`
	Everything bool           `json:"everything"`
	ReadOnly   bool           `json:"readOnly"`
	Projects   []string       `json:"projects"`
	Messages   []engine.Entry `json:"messages"`
	// Surface is how the chat started, and Place names where it is, such as Pilot Chat or Slack.
	Surface string `json:"surface" doc:"Such as chat, summary, cause, plan or comment."`
	Place   string `json:"place"`
	// Research is the chat's last choice of research mode, which its next message starts with.
	Research bool `json:"research"`
	// Web is whether the chat may read the web, where the workspace allows it.
	Web     bool `json:"web"`
	Working bool `json:"working"`
	// SubWorking says that a sub session of the chat still works. Its result is added to the chat when it ends.
	SubWorking bool `json:"subWorking"`
	Archived   bool `json:"archived"`
	// Model is the model the chat asks, null when it has none of its own yet.
	Model  *uuid.UUID `json:"model" nullable:"true"`
	Effort string     `json:"effort"`
	// ContextTokens is how much of the model's window the chat fills; estimated before an answer counted it.
	ContextTokens    int32 `json:"contextTokens"`
	ContextEstimated bool  `json:"contextEstimated"`
	// About is how the session stands and what its last answer used.
	About SessionFacts `json:"about"`
	// PlaceName says where in its place it was asked, in the place's own words, and PlaceLink leads there. Both are
	// empty where the place can't say.
	PlaceName string `json:"placeName"`
	PlaceLink string `json:"placeLink"`
	// Elsewhere says the session's place posts its answers outside kam, so it is continued there and read only here.
	Elsewhere bool `json:"elsewhere"`
	// Parent is the session that opened it, and Task what it was told to do, when it is a sub session.
	Parent *SessionParent `json:"parent" nullable:"true"`
	Task   string         `json:"task"`
	// Notes are the working notes it kept, oldest first.
	Notes []string `json:"notes"`
}
