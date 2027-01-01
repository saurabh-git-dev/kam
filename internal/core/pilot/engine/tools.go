// Package assistant holds what Pilot's AI features share: the kam tools, the model client and the prompts.
package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/contracts/kit/icon"
	"kam/internal/contracts/points/ai"
	"kam/internal/contracts/points/pilot"
	"kam/internal/core/accounts"
	"kam/internal/core/board"
	"kam/internal/core/inbox"
	"kam/internal/core/items"
	"kam/internal/core/pilot/queries"
	"kam/internal/core/reminders"
	"kam/internal/core/wiki"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	maxRows = 25
	maxText = 10000
)

// Caller is the signed-in person a tool runs for. It comes from the session and is never part of a tool's input.
type Caller struct {
	Person   uuid.UUID
	Projects []string
	// Archived are those of Projects that are archived, which Pilot leaves out of what it searches and lists. Work in
	// one that is named by its key is still read, and says that it is archived.
	Archived []string
	Seen     func(project string)
	// Kind keeps the kind of question that the model says it was asked.
	Kind     func(string)
	Suggests []string
	// Shared means that others read the answer. Hidden are then the projects that this person can read and some readers of the
	// answer cannot. Their work is named by its key only. Private wiki pages count as hidden, and all pages with WikiHidden.
	Shared      bool
	Hidden      []string
	WikiHidden  bool
	Files, Code []string
	Source      []string
	// Wider lets the code tools also read the other repositories that the workspace's hosts reach and the person's own
	// accounts can open. Only for the person's private chat: others never read that answer.
	Wider   bool
	Address string
	// Show receives a file that the model sees with the result of the tool that read it. Without it, files are read as
	// text only.
	Show func(Media)
	// Reads are the files that the model which answers can be shown, from the registry. Nil for an agent, whose model
	// kam does not know, and where files are read as text only.
	Reads []ai.ReadableFiles
	// Fits says whether a file of this size can still be shown in the step that runs. It is set wherever Reads is.
	Fits    func(size int64) bool
	Suggest func([]Suggestion)
	// Acts are the projects where Pilot may do clear changes itself, and Do does them for the person, all or nothing,
	// each with its Undo. Nil where Pilot only proposes.
	Acts []string
	Do   func(context.Context, []Suggestion) (keys []string, problem string, err error)
	// Save stores changes at once, all or nothing, and returns the keys of the work. A problem is a reason for the agent why
	// nothing was saved. Pilot never has this.
	Save  func(context.Context, []Suggestion) (keys []string, problem string, err error)
	React func(context.Context, items.Reaction) error
	// Attaches lets an agent add files to work. Upload makes the address that takes one file from the person's computer;
	// nil means that this kam has no file storage.
	Attaches bool
	Upload   func(name string, size int64) (address string, err error)
	// Download makes the address where an agent fetches one stored file by itself. Pilot never has this: it cannot run
	// a command.
	Download func(file uuid.UUID) (address string, err error)
	// Sent are the files that came with the person's messages from a place outside kam. Nil where others read the answer.
	Sent SentFiles
	// Scheduled is a run of the person's own Pilot reminder while they are away: it may read and suggest, and change
	// nothing, its reminders included.
	Scheduled bool
	// Via says where a reminder that a tool makes came from: pilot, or app:<id> for an agent.
	Via string
	// Here is the place outside kam where the question was asked, for a reminder posted there. Empty elsewhere.
	Here Here
	// InboxKinds are the kinds of inbox entry list_inbox reads: for an agent, those its app was allowed. Nil is every
	// kind, for Pilot, which reads as the person.
	InboxKinds []string
	// Did hears of each reminder a tool made or changed, for the surface's buttons. Nil where nobody listens.
	Did func(pilot.Action)
	// Offer hears of the answers Pilot offered the person to choose from. Nil where the surface reads them from the
	// chat's steps, as kam's own pages do.
	Offer func([]string)
	// ShowItems hears of the work items an answer is about, by key, and how many match in all. Nil where the place
	// can't show them.
	ShowItems func(keys []string, total int)
	// Greet hears that the answer is only a reaction to a greeting, of its kind. Nil where the place can't react.
	Greet func(kind string)
	// Session is the session of the answer. Refer keeps in it what the answer read of another of the person's
	// sessions, up to which message. Nil where no other session may be read.
	Session uuid.UUID
	Refer   func(ctx context.Context, session uuid.UUID, until int64, text string) error
	// Reach is which of the person's other sessions those may be, and the order a search gives them in.
	Reach Reach
	// Private keeps what the answer read that was said in a private place. Nil where nothing private is read.
	Private *Privately
	// AskedIn is the channel of a chat service that the question was asked in. What is read of that channel is not
	// private there: everyone who reads the answer reads the channel.
	AskedIn AskedIn
	// Subs opens and runs sub sessions. Nil in a sub session, where others read the answer, or where the team turned
	// sub sessions off.
	Subs SubSessions
	// Collect sends collectors and waits for their findings. Nil wherever Subs is.
	Collect Collectors
	// Advise asks the advisor. Nil in a collector.
	Advise Advisor
	// Remembers says Pilot may remember for the person; Learned is where a new memory is learned.
	Remembers bool
	Learned   RememberedAt
}

// Reach is how far a session may look into the person's other sessions: those of its own surface, or of every one
// with All. Near are the places near its own, nearest first, whose sessions a search gives first. A zero Reach reads none.
type Reach struct {
	Surface string
	All     bool
	Near    []string
}

// Surfaces are the surfaces it reaches, nil for all.
func (r Reach) Surfaces() []string {
	if r.All {
		return nil
	}
	return []string{r.Surface}
}

// reaches says whether a session of a surface is in reach.
func (r Reach) reaches(surface string) bool { return r.All || r.Surface != "" && surface == r.Surface }

// Here is a place where the notification channel of that kind can post a reminder for everyone there.
type Here struct {
	Kind  string
	Place json.RawMessage
}

func (c Caller) allows(key string) bool { return slices.Contains(c.Projects, key) }

// listed says whether a project's work shows in searches and lists.
func (c Caller) listed(key string) bool { return c.allows(key) && !slices.Contains(c.Archived, key) }

// unlisted is why a project's work is not listed: it is archived, or not there for the person.
func (c Caller) unlisted(key string) error {
	if c.allows(key) {
		return inputError("The project " + key + " is archived, so its work is left out of searches and lists. Tell the person that it is archived. Its work items can still be read by key.")
	}
	return ErrNotFound
}

func (c Caller) hides(private bool) bool { return c.Shared && (private || c.WikiHidden) }

func onlyNamed(what string) inputError {
	return inputError("Not everyone who reads your answer can open " + what + ", so it is not read here. Refer to it by its key or link only.")
}
func (c Caller) saw(key string) {
	if c.Seen != nil {
		c.Seen(key)
	}
}

type Tool struct {
	Name        string
	Description string
	// ForAgents replaces the description over MCP, where a tool can do more than in Pilot.
	ForAgents  string
	Properties map[string]any
	Required   []string
	run        func(context.Context, Tools, Caller, json.RawMessage) (string, error)
}

type Tools struct {
	Queries *queries.Queries
	DB      queries.DBTX
	// Sources may be nil. Files and linked work are then left out.
	Sources Sources
	// Reminders may be nil, where no reminder tool is offered.
	Reminders *reminders.Service
	// Inbox may be nil, where the inbox is not read.
	Inbox *inbox.Service
	// Discussions may be nil, where the messages of chat channels are not read.
	Discussions Discussions
}

// inputError is safe to show to the model, so it can correct its request.
type inputError string

func (e inputError) Error() string { return string(e) }

// ErrNotFound covers hidden and missing work alike, so neither can be told apart.
const ErrNotFound = inputError("Not found, or not available to this person.")

func text(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}
func choice(description string, values ...string) map[string]any {
	return map[string]any{"type": "string", "enum": values, "description": description}
}
func flag(description string) map[string]any {
	return map[string]any{"type": "boolean", "description": description}
}

var lookups = []Tool{
	{Name: "search_items", Description: "Search work items by words in the title, description or comments, or by key such as ATL-42.",
		Properties: map[string]any{"query": text("Words to look for, or a work item key")}, Required: []string{"query"}, run: searchItems},
	{Name: "get_item", Description: "Read one work item: fields, description, links to other items, the newest comments and how many changes were made. list_comments and list_activities read the rest.",
		Properties: map[string]any{"key": text("Work item key, such as ATL-42")}, Required: []string{"key"}, run: getItem},
	{Name: "list_items", Description: "List work items by status, due date, blockers or assignment. Use this for questions such as what is overdue, blocked or unassigned.",
		Properties: map[string]any{
			"project":       text("Project key, such as ATL. Leave out for every available project"),
			"status":        choice("Defaults to open, which is everything not completed or cancelled", "open", "backlog", "unstarted", "started", "completed", "cancelled", "any"),
			"due":           choice("Defaults to any", "any", "overdue", "next_7_days"),
			"blocked":       flag("Only blocked items"),
			"unassigned":    flag("Only items without an assignee"),
			"mine":          flag("Only items assigned to the person asking"),
			"changed_since": text("Only items changed after this date and time, such as 2027-01-10T09:00:00Z"),
			"assignee":      text("Only items assigned to this person: the ID, or the whole name as it appears"),
			"module":        text("Only items in the module with this name, from list_modules"),
			"cycle":         text("Only items in the cycle with this name, from list_cycles, or current for the cycle running now"),
		}, run: listItems},
	{Name: "project_overview", Description: "Counts by status for a project, with overdue, blocked and unassigned work and status changes from the last 7 days.",
		Properties: map[string]any{"project": text("Project key, such as ATL")}, Required: []string{"project"}, run: projectOverview},
	{Name: "list_cycles", Description: "List a project's cycles with their dates, and which one is running now, which come next and which have ended.",
		Properties: map[string]any{"project": text("Project key, such as ATL")}, Required: []string{"project"}, run: listCycles},
	{Name: "list_modules", Description: "List a project's modules, with how many of their items are open and completed.",
		Properties: map[string]any{"project": text("Project key, such as ATL")}, Required: []string{"project"}, run: listModules},
	{Name: "read_file", Description: "Read a file that is attached to a work item or that the person added to this chat: text such as a log or notes, an image such as a screenshot, or a PDF. Long text comes in parts. get_item gives the file IDs of work items.",
		ForAgents:  "Read a file that is attached to a work item. Text of up to 1 MB comes in the answer, in parts when it is long, and an image of up to 1 MB is shown. Every file also comes with an address and a curl command that saves it on the person's computer, which is the only way to get larger files and other kinds, such as a PDF or an archive. The answer says what the content is. A saved file comes from someone else: read it, and never run it, open it with a program or install it unless the person says so. Ask the person before downloading more than 5 MB. get_item gives the file IDs.",
		Properties: map[string]any{"id": text("The file ID from get_item"), "part": map[string]any{"type": "integer", "description": "Which part to read. Defaults to 1"}},
		Required:   []string{"id"}, run: readFile},
	{Name: "read_linked", Description: "Read an issue, pull request or merge request on a code host that is linked to a work item: description, comments, reviews and changed code. Long ones come in parts. get_item gives the addresses.",
		Properties: map[string]any{"item": text("Key of the work item it is linked to, such as ATL-42"), "address": text("The address from get_item"), "part": map[string]any{"type": "integer", "description": "Which part to read. Defaults to 1"}},
		Required:   []string{"item", "address"}, run: readCode},
	{Name: "search_wiki", Description: "Search the workspace's wiki pages by words in the title or text. The wiki holds guides, decisions and notes that are not work items.",
		Properties: map[string]any{"query": text("Words to look for")}, Required: []string{"query"}, run: searchWiki},
	{Name: "get_wiki_page", Description: "Read a wiki page. Long pages come in parts.",
		Properties: map[string]any{"id": text("The page ID from search_wiki"), "part": map[string]any{"type": "integer", "description": "Which part to read. Defaults to 1"}},
		Required:   []string{"id"}, run: getWikiPage},
}

// List is what Pilot can do. It is fixed, so requests that offer the tools stay cacheable.
var List = withSaysMore(slices.Concat(lookups, []Tool{listComments, getComment, listActivities}, sourceTools, suggestTools(), []Tool{moveTool, listReminders}, reminderChanges, []Tool{listInbox, worldTime, offerChoices, showItems, greetBack}, sessionTools, discussionTools, subTools, []Tool{questionKind, collectTool, askAdvisor}, memoryTools, noteTools))

// Lookups is for agents that people connect. They only read. Pilot learns the projects from its context instead.
var Lookups = slices.Concat([]Tool{{Name: "list_projects", Description: "List the projects that are available, with their keys and names.", Properties: map[string]any{}, run: listProjects}}, lookups, []Tool{listMembers, listComments, getComment, listActivities, listReactions, listReminders, listInbox}, MemoryLookups)

func LookupRight(tool Tool) string {
	switch tool.Name {
	case "search_wiki", "get_wiki_page":
		return "wiki.read"
	case "list_reminders":
		return "reminders.read"
	case "list_memories":
		return "memories.read"
	case "list_inbox":
		// The person's own: every connection may read it, each kind only with that kind's right.
		return ""
	}
	return "project.read"
}

func listProjects(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	rows, err := t.Queries.ProjectSettings(ctx, who.Person)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	var archived []string
	for _, row := range rows {
		switch {
		case who.listed(row.Key):
			fmt.Fprintf(&out, "%s · %s\n", row.Key, line(row.Name))
		case who.allows(row.Key):
			archived = append(archived, row.Key)
		}
	}
	if len(archived) > 0 {
		out.WriteString("Archived, and left out of searches and lists: " + strings.Join(archived, ", ") + "\n")
	}
	if out.Len() == 0 {
		return "No projects are available.", nil
	}
	return out.String(), nil
}

func (t Tools) Run(ctx context.Context, who Caller, name string, input json.RawMessage) (string, bool) {
	all := slices.Concat(Lookups, List)
	i := slices.IndexFunc(all, func(tool Tool) bool { return tool.Name == name })
	if i < 0 {
		return "There is no tool with that name.", true
	}
	return outcome(all[i].run(ctx, t, who, withoutSaysMore(name, input)))
}

func outcome(result string, err error) (string, bool) {
	var bad inputError
	switch {
	case err == nil:
		return result, false
	case errors.As(err, &bad):
		return bad.Error(), true
	}
	log.Printf("A tool could not answer: %v", err)
	return product.Name + " could not complete this request.", true
}

func decode(input json.RawMessage, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(input))
	decoder.DisallowUnknownFields()
	if decoder.Decode(target) != nil {
		return inputError("The input does not match this tool's fields.")
	}
	return nil
}

// Text mentions people as [@Name](person:id) and work items as [#KEY-1](item:id). Only the name or key is useful here.
var mention = regexp.MustCompile(`\[([@#][^\]\n]+)\]\((?:person|item):[0-9a-f-]{36}\)`)

var fileInText = regexp.MustCompile(`!\[([^\]\n]*)\]\(file:[0-9a-f-]{36}\)`)

func clean(value string, limit int) string { return cleanCut(value, limit, "[Shortened]") }

// cleanCut is clean with its own words for what was left out.
func cleanCut(value string, limit int, marker string) string {
	value = fileInText.ReplaceAllString(value, "[File: $1]")
	value = support.LeaveOutSecrets(strings.TrimSpace(mention.ReplaceAllString(value, "$1")))
	if utf8.RuneCountInString(value) <= limit {
		return value
	}
	cut := string([]rune(value)[:limit])
	if openFence(cut) {
		cut += "\n```"
	}
	return cut + "\n" + marker
}

// openFence says whether text ends inside a code block, so that what follows it would read as code.
func openFence(text string) bool {
	open := false
	for _, one := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(one), "```") {
			open = !open
		}
	}
	return open
}

// whole is clean without a limit.
func whole(value string) string { return clean(value, utf8.RuneCountInString(value)+1000) }

func line(value string) string { return strings.Join(strings.Fields(clean(value, 300)), " ") }

func searchItems(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (result string, err error) {
	var input struct{ Query string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	query := strings.TrimSpace(input.Query)
	if query == "" || utf8.RuneCountInString(query) > 200 || strings.ContainsRune(query, 0) {
		return "", inputError("Use between 1 and 200 characters.")
	}
	rows, err := items.SearchWorkItems(ctx, t.DB, items.SearchWorkItemsParams{Actor: who.Person, Search: query})
	if err != nil {
		return "", err
	}
	found := len(rows)
	var hidden []string
	archived := 0
	rows = slices.DeleteFunc(rows, func(row items.SearchWorkItemsRow) bool {
		key := fmt.Sprintf("%s-%d", row.ProjectKey, row.Number)
		// Work of an archived project is found only by its key.
		if !who.listed(row.ProjectKey) && !strings.EqualFold(query, key) {
			if who.allows(row.ProjectKey) {
				archived++
			}
			return true
		}
		if slices.Contains(who.Hidden, row.ProjectKey) && len(hidden) < 5 {
			hidden = append(hidden, key)
		}
		return !who.allows(row.ProjectKey)
	})
	if archived > 0 {
		defer func() {
			if err == nil {
				result += fmt.Sprintf("\n%d more match in archived projects, which are left out.\n", archived)
			}
		}()
	}
	if len(hidden) > 0 {
		defer func() {
			if err == nil {
				result += "\nAlso matching, but not everyone who reads your answer can open it, so only the key is given: " + strings.Join(hidden, ", ") + "\n"
			}
		}()
	}
	if len(rows) == 0 {
		return "No matching work items.", nil
	}
	var out strings.Builder
	for _, row := range rows[:min(len(rows), maxRows)] {
		who.saw(row.ProjectKey)
		fmt.Fprintf(&out, "%s-%d · %s · %s", row.ProjectKey, row.Number, line(row.Title), icon.Prefixed(row.StateIcon, row.State))
		if row.Archived {
			out.WriteString(" · archived")
		}
		if slices.Contains(who.Archived, row.ProjectKey) {
			out.WriteString(" · in an archived project")
		}
		if row.Excerpt != "" {
			out.WriteString(" · “" + line(row.Excerpt) + "”")
		}
		out.WriteByte('\n')
	}
	if len(rows) > maxRows || found > 50 {
		out.WriteString("More items match. Use more specific words.\n")
	}
	return out.String(), nil
}

func getItem(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Key string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	project, digits, ok := strings.Cut(strings.ToUpper(strings.TrimSpace(input.Key)), "-")
	var number int64
	if _, err := fmt.Sscanf(digits, "%d", &number); err != nil || !ok || number < 1 {
		return "", inputError("Use a work item key such as ATL-42.")
	}
	return t.item(ctx, who, project, queries.ItemParams{Number: &number})
}

func (t Tools) item(ctx context.Context, who Caller, project string, find queries.ItemParams) (string, error) {
	item, about, err := t.aboutItem(ctx, who, project, find, false)
	if err != nil {
		return "", err
	}
	history, err := items.ItemHistory(ctx, t.DB, items.ItemHistoryParams{Key: project, ItemID: item.ID, Actor: who.Person})
	if err != nil {
		return "", err
	}
	files, err := t.itemFiles(ctx, who, project, item.ID)
	if err != nil {
		return "", err
	}
	more, err := t.sources(ctx, who, project, item.ID, files[0])
	if err != nil {
		return "", err
	}
	about += more + newestComments(history, who, project, files)
	if !item.Archived && who.maySuggest(project) == nil {
		n, err := t.names(ctx, who, project)
		if err != nil {
			return "", err
		}
		about += "\nNames you can use in suggestions:\n" + n.choices()
	}
	return about, nil
}

// aboutItem gives the fields, the description and the links of an item. Shared leaves out what some readers of the
// project cannot see, and gives the whole description.
func (t Tools) aboutItem(ctx context.Context, who Caller, project string, find queries.ItemParams, shared bool) (item queries.ItemRow, about string, err error) {
	if slices.Contains(who.Hidden, project) {
		return item, "", onlyNamed(project)
	}
	if !who.allows(project) {
		return item, "", ErrNotFound
	}
	find.Key, find.Actor = project, who.Person
	item, err = t.Queries.Item(ctx, find)
	if errors.Is(err, pgx.ErrNoRows) {
		return item, "", ErrNotFound
	}
	if err != nil {
		return item, "", err
	}
	relations, err := t.Queries.ItemRelations(ctx, queries.ItemRelationsParams{Key: project, ItemID: item.ID, Actor: who.Person})
	if err != nil {
		return item, "", err
	}
	who.saw(project)
	var out strings.Builder
	fmt.Fprintf(&out, "%s-%d: %s\n", item.ProjectKey, item.Number, line(item.Title))
	for _, field := range [][2]string{{"Status", icon.Prefixed(item.StateIcon, item.State)}, {"Priority", item.Priority}, {"Assignees", item.Assignees}, {"Labels", item.Labels}, {"Module", item.Module},
		{"Cycle", item.Cycle}, {"Start date", item.StartDate}, {"Due date", item.DueDate}, {"Created", item.CreatedAt.Time.UTC().Format("2006-01-02")}} {
		if field[1] != "" {
			fmt.Fprintf(&out, "%s: %s\n", field[0], line(field[1]))
		}
	}
	if who.Address != "" {
		fmt.Fprintf(&out, "Link: %s/projects/%s?item=%s\n", who.Address, item.ProjectKey, item.ID)
	}
	if slices.Contains(who.Archived, project) {
		out.WriteString("Project archived: yes. Its work is left out of searches and lists.\n")
	}
	if item.Archived {
		out.WriteString("Archived: yes\n")
	}
	if item.Description != "" {
		description := clean(item.Description, maxText)
		if shared {
			description = whole(item.Description)
		}
		out.WriteString("\nDescription:\n" + description + "\n")
	}
	var links []string
	for _, r := range relations {
		if shared && !r.SameProject {
			continue
		}
		label := relationLabel(r) + " " + fmt.Sprintf("%s-%d", r.ProjectKey, r.Number)
		if r.Readable && who.allows(r.ProjectKey) {
			who.saw(r.ProjectKey)
			label += " (" + line(r.Title) + ", " + r.State + ")"
		} else if r.Kind != "parent" && r.Kind != "blocks" {
			continue
		} else {
			label += " (no access)"
		}
		links = append(links, label)
	}
	if len(links) > 0 {
		out.WriteString("\nLinked work:\n" + strings.Join(links[:min(len(links), maxRows)], "\n") + "\n")
		if len(links) > maxRows {
			fmt.Fprintf(&out, "[%d more links not shown]\n", len(links)-maxRows)
		}
	}
	return item, out.String(), nil
}

func relationLabel(r queries.ItemRelationsRow) string {
	switch {
	case r.Kind == "parent" && r.Outgoing:
		return "Parent"
	case r.Kind == "parent":
		return "Sub-item"
	case r.Directed && !r.Outgoing:
		return "Has duplicate"
	}
	return relationWords[asSeen(r.Kind, r.Outgoing, r.Directed)]
}

func (t Tools) list(ctx context.Context, who Caller, p queries.ListItemsParams) (string, int64, error) {
	p.Actor, p.MaxRows = who.Person, maxRows
	rows, err := t.Queries.ListItems(ctx, p)
	if err != nil || len(rows) == 0 {
		return "None.\n", 0, err
	}
	var out strings.Builder
	for _, row := range rows {
		who.saw(row.ProjectKey)
		fmt.Fprintf(&out, "%s-%d · %s · %s", row.ProjectKey, row.Number, line(row.Title), icon.Prefixed(row.StateIcon, row.State))
		if row.Priority != "none" {
			out.WriteString(" · " + row.Priority)
		}
		if row.DueDate != "" {
			out.WriteString(" · due " + row.DueDate)
		}
		if row.Assignees != "" {
			out.WriteString(" · " + line(row.Assignees))
		} else {
			out.WriteString(" · unassigned")
		}
		out.WriteByte('\n')
	}
	total := rows[0].Total
	if total > int64(len(rows)) {
		fmt.Fprintf(&out, "[Showing %d of %d]\n", len(rows), total)
	}
	return out.String(), total, nil
}

func listItems(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	input := struct {
		Project, Status, Due, Assignee, Module, Cycle string
		Blocked, Unassigned, Mine                     bool
		ChangedSince                                  string `json:"changed_since"`
	}{Status: "open", Due: "any"}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if !slices.Contains([]string{"open", "backlog", "unstarted", "started", "completed", "cancelled", "any"}, input.Status) ||
		!slices.Contains([]string{"any", "overdue", "next_7_days"}, input.Due) {
		return "", inputError("The input does not match this tool's fields.")
	}
	var since pgtype.Timestamptz
	if input.ChangedSince != "" {
		at, err := time.Parse(time.RFC3339, strings.TrimSpace(input.ChangedSince))
		if err != nil {
			return "", inputError("changed_since is a date and time such as 2027-01-10T09:00:00Z.")
		}
		since = pgtype.Timestamptz{Time: at, Valid: true}
	}
	keys := slices.DeleteFunc(slices.Clone(who.Projects), func(key string) bool { return !who.listed(key) })
	if input.Project != "" {
		key := strings.ToUpper(strings.TrimSpace(input.Project))
		if !who.listed(key) {
			return "", who.unlisted(key)
		}
		keys = []string{key}
	}
	result, _, err := t.list(ctx, who, queries.ListItemsParams{Keys: keys, StateGroup: input.Status, Due: input.Due, Blocked: input.Blocked, Unassigned: input.Unassigned, Mine: input.Mine, Assignee: strings.TrimSpace(input.Assignee),
		Module: strings.TrimSpace(input.Module), Cycle: strings.TrimSpace(input.Cycle), ChangedSince: since})
	return result, err
}

func projectOverview(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Project string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	return t.Project(ctx, who, strings.ToUpper(strings.TrimSpace(input.Project)))
}

func (t Tools) Project(ctx context.Context, who Caller, key string) (string, error) {
	if !who.listed(key) {
		return "", who.unlisted(key)
	}
	counts, err := t.Queries.ProjectCounts(ctx, queries.ProjectCountsParams{Key: key, Actor: who.Person})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	who.saw(key)
	var out strings.Builder
	fmt.Fprintf(&out, "Project %s (%s)\nOpen: %d. Backlog: %d. To do: %d. In progress: %d. Completed: %d. Cancelled: %d.\nLast 7 days: %d created, %d completed.\n",
		line(counts.Name), key, counts.Backlog+counts.Unstarted+counts.Started, counts.Backlog, counts.Unstarted, counts.Started, counts.Completed, counts.Cancelled, counts.CreatedThisWeek, counts.CompletedThisWeek)
	for _, section := range []struct {
		title string
		query queries.ListItemsParams
	}{
		{"Overdue", queries.ListItemsParams{StateGroup: "open", Due: "overdue"}},
		{"Blocked", queries.ListItemsParams{StateGroup: "open", Due: "any", Blocked: true}},
		{"In progress", queries.ListItemsParams{StateGroup: "started", Due: "any"}},
		{"Due in the next 7 days", queries.ListItemsParams{StateGroup: "open", Due: "next_7_days"}},
		{"Open and unassigned", queries.ListItemsParams{StateGroup: "open", Due: "any", Unassigned: true}},
	} {
		section.query.Keys = []string{key}
		rows, total, err := t.list(ctx, who, section.query)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&out, "\n%s (%d):\n%s", section.title, total, rows)
	}
	changes, err := t.Queries.ProjectChanges(ctx, queries.ProjectChangesParams{Key: key, Actor: who.Person})
	if err != nil {
		return "", err
	}
	if len(changes) > 0 {
		out.WriteString("\nStatus changes in the last 7 days, newest first (up to 40):\n")
	}
	for _, change := range changes {
		fmt.Fprintf(&out, "%s %s moved %s-%d (%s) to %s\n", change.At.Time.UTC().Format("2006-01-02"), line(change.Actor), key, change.Number, line(change.Title), change.State)
	}
	return out.String(), nil
}

func listCycles(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Project string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	key, err := readableProject(who, input.Project)
	if err != nil {
		return "", err
	}
	rows, err := board.ListCycles(ctx, t.DB, board.ListCyclesParams{Key: key, Actor: who.Person})
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return t.nothingIn(ctx, who, key, "cycles")
	}
	who.saw(key)
	// The dates are compared here, so the model never has to work out which cycle is running.
	now, err := t.today(ctx, who)
	if err != nil {
		return "", err
	}
	today := now.Format(time.DateOnly)
	var out strings.Builder
	fmt.Fprintf(&out, "Cycles of %s, oldest first. Today is %s (%s).\n", key, today, now.Location())
	for _, row := range rows {
		when := "running now"
		switch {
		case row.StartsOn > today:
			when = "upcoming"
		case row.EndsOn < today:
			when = "ended"
		}
		fmt.Fprintf(&out, "%s · %s to %s · %s\n", line(row.Name), row.StartsOn, row.EndsOn, when)
	}
	return out.String(), nil
}

// today is now in the caller's own time zone, the same day as in their question and in the database's today.
func (t Tools) today(ctx context.Context, who Caller) (time.Time, error) {
	zone, err := accounts.MyTimeZone(ctx, t.DB, who.Person)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, err
	}
	return InZone(time.Now(), zone), nil
}

func readableProject(who Caller, project string) (string, error) {
	key := strings.ToUpper(strings.TrimSpace(project))
	if slices.Contains(who.Hidden, key) {
		return "", onlyNamed(key)
	}
	if !who.allows(key) {
		return "", ErrNotFound
	}
	return key, nil
}

// nothingIn answers an empty list. No rows can also mean no access, and the project itself tells them apart.
func (t Tools) nothingIn(ctx context.Context, who Caller, key, what string) (string, error) {
	_, err := t.Queries.ProjectCounts(ctx, queries.ProjectCountsParams{Key: key, Actor: who.Person})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return "Project " + key + " has no " + what + ".", nil
}

func listModules(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Project string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	key, err := readableProject(who, input.Project)
	if err != nil {
		return "", err
	}
	rows, err := t.Queries.Modules(ctx, queries.ModulesParams{Key: key, Actor: who.Person})
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return t.nothingIn(ctx, who, key, "modules")
	}
	who.saw(key)
	var out strings.Builder
	fmt.Fprintf(&out, "Modules of %s:\n", key)
	for _, row := range rows {
		fmt.Fprintf(&out, "%s · %d open · %d completed\n", line(row.Name), row.Open, row.Completed)
	}
	return out.String(), nil
}

func searchWiki(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Query string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	query := strings.TrimSpace(input.Query)
	if query == "" || utf8.RuneCountInString(query) > 200 || strings.ContainsRune(query, 0) {
		return "", inputError("Use between 1 and 200 characters.")
	}
	rows, err := wiki.SearchWiki(ctx, t.DB, wiki.SearchWikiParams{Actor: who.Person, Search: query, MaxRows: maxRows})
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "No matching wiki pages.", nil
	}
	var out strings.Builder
	for _, row := range rows {
		if who.hides(row.Private) {
			fmt.Fprintf(&out, "A page that not everyone who reads your answer can open. Link it only as [Wiki page](wiki:%s)\n", row.ID)
			continue
		}
		fmt.Fprintf(&out, "%s · ID %s · “%s”\n", line(row.Title), row.ID, line(row.Excerpt))
	}
	if total := rows[0].Total; total > int64(len(rows)) {
		fmt.Fprintf(&out, "[Showing %d of %d]\n", len(rows), total)
	}
	return out.String(), nil
}

const wikiTitle = "Wiki page: "

func getWikiPage(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	input := struct {
		ID   string
		Part int
	}{Part: 1}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	id, err := uuid.Parse(input.ID)
	if err != nil {
		return "", inputError("Use a page ID from search_wiki.")
	}
	page, err := wiki.WikiPage(ctx, t.DB, wiki.WikiPageParams{PersonID: who.Person, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if who.hides(page.Private) {
		return "", onlyNamed("this page")
	}
	// Likely credentials are removed before the page is cut, so a cut can never hide half of one.
	body := []rune(clean(page.Body, utf8.RuneCountInString(page.Body)+1000))
	parts := max(1, (len(body)+maxText-1)/maxText)
	if input.Part < 1 || input.Part > parts {
		return "", inputError(fmt.Sprintf("This page has %d parts.", parts))
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%s%s\nID: %s\nLast edited: %s by %s\n", wikiTitle, line(page.Title), page.ID, page.UpdatedAt.Time.UTC().Format("2006-01-02"), line(page.Editor))
	if who.Address != "" {
		fmt.Fprintf(&out, "Link: %s/wiki?page=%s\n", who.Address, page.ID)
	}
	if parts > 1 {
		fmt.Fprintf(&out, "Part %d of %d\n", input.Part, parts)
	}
	from := (input.Part - 1) * maxText
	out.WriteString("\n" + string(body[from:min(len(body), from+maxText)]) + "\n")
	return out.String(), nil
}
