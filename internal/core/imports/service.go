// Package imports brings work items from another tracker into a project. An importer of internal/imports reads the
// tracker; this area runs the import: statuses, people, creating and updating the items, and its progress.
package imports

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"kam/internal/contracts/points/ai"
	"kam/internal/contracts/points/importer"
	"kam/internal/core/app"
	"kam/internal/core/imports/queries"
	"kam/internal/core/items"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	app     *app.App
	queries *queries.Queries
	// Beat is how often a running import says it is alive and reads whether to stop. Tests make it short.
	Beat time.Duration
	Wait time.Duration
	// Ask makes one model call that the admin asked for, as pilot.Service.AskOnce does.
	Ask func(ctx context.Context, person, project uuid.UUID, feature string, request ai.Request) (string, error)
}

// waitingBeat is how often a run that waits for the admin reads what they chose, which its page shows right after.
const waitingBeat = 500 * time.Millisecond

func NewService(a *app.App) Service {
	return Service{app: a, queries: queries.New(a.DB), Beat: 2 * time.Second, Wait: time.Hour}
}

var (
	// ErrNotAllowed means the project does not exist, is archived, or the person may not manage it.
	ErrNotAllowed = errors.New("not allowed")
	ErrRunning    = errors.New("an import is running")
)

// ImportedAuthor writes the comments whose author is not in kam. Nobody signs in as it, so nobody edits them as
// their own.
var ImportedAuthor = uuid.MustParse("00000000-0000-4000-8000-000000000002")

// trackerName is what people call the tracker of an importer, such as Jira.
func trackerName(kind string) string {
	one, _ := importer.Lookup(kind)
	return one.Name
}

// accounts is the kind of code host whose linked accounts match the logins of an importer's people, or "".
func accounts(kind string) string {
	one, _ := importer.Lookup(kind)
	return one.Accounts
}

// Begin records a run and starts it in the background. The source holds the token; it stays in this process only.
// done, when given, is called when the run has ended (tests wait for it).
func (s Service) Begin(ctx context.Context, key string, actor uuid.UUID, src importer.Source, inputs Inputs, done func()) (uuid.UUID, error) {
	project, err := s.queries.ImportProject(ctx, queries.ImportProjectParams{Key: key, Actor: actor})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotAllowed
	}
	if err != nil {
		return uuid.Nil, err
	}
	if err := s.queries.SettleStaleImports(ctx, project.ID); err != nil {
		return uuid.Nil, err
	}
	typed, _ := json.Marshal(inputs)
	id, err := s.queries.StartImport(ctx, queries.StartImportParams{ProjectID: project.ID, Actor: actor, Source: src.Name(), Label: trackerName(src.Name()), Inputs: typed})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return uuid.Nil, ErrRunning
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotAllowed
	}
	if err != nil {
		return uuid.Nil, err
	}
	r := &run{Service: s, id: id, project: project.ID, actor: actor, source: src, skipped: []importer.Skip{}}
	go func() {
		if done != nil {
			defer done()
		}
		r.work()
	}()
	return id, nil
}

type run struct {
	Service
	id, project, actor uuid.UUID
	source             importer.Source
	found, done        atomic.Int32
	created, updated   atomic.Int32
	mu                 sync.Mutex
	skipped            []importer.Skip
	undated            map[string]int
	stop               context.CancelFunc
	answers            chan answer
	// waiting means that the run waits for the admin, who should see a change soon.
	waiting atomic.Bool
}

func (r *run) skip(key, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.skipped) < 1000 {
		r.skipped = append(r.skipped, importer.Skip{Key: key, Reason: reason})
	}
}

func (r *run) work() {
	ctx, cancel := context.WithCancel(context.Background())
	r.stop = cancel
	defer cancel()
	r.answers = make(chan answer, 1)
	beat := make(chan struct{})
	go r.heartbeat(ctx, beat)
	defer close(beat)

	phase, message := "done", ""
	if err := r.carry(ctx); err != nil {
		phase, message = "failed", err.Error()
		var p importer.Problem
		switch {
		case ctx.Err() != nil:
			phase, message = "stopped", "Stopped. Items brought over before that stay, and running it again goes on from them."
		case errors.As(err, &p):
			message = string(p)
		default:
			log.Printf("Import %s failed: %v", r.id, err)
			message = "The import stopped because of an error in " + product.Name + ". Items brought over before that stay; try it again."
		}
	}
	finish := queries.FinishItemImportParams{ID: r.id, Phase: phase, Error: message, Skipped: r.skippedJSON(),
		Done: r.done.Load(), Created: r.created.Load(), Updated: r.updated.Load()}
	if err := r.queries.FinishItemImport(context.Background(), finish); err != nil {
		log.Printf("Import %s could not be finished: %v", r.id, err)
	}
}

func (r *run) skippedJSON() []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	skipped := make([]importer.Skip, len(r.skipped))
	for i, one := range r.skipped {
		skipped[i] = importer.Skip{Key: excerpt(one.Key, 250), Reason: excerpt(one.Reason, 500)}
	}
	written, _ := json.Marshal(skipped)
	return written
}

func (r *run) heartbeat(ctx context.Context, end chan struct{}) {
	last := time.Now()
	tick := time.NewTicker(min(r.Beat, waitingBeat))
	defer tick.Stop()
	for {
		select {
		case <-end:
			return
		case <-tick.C:
		}
		if !r.waiting.Load() && time.Since(last) < r.Beat {
			continue
		}
		last = time.Now()
		now, err := r.queries.ImportAlive(ctx, queries.ImportAliveParams{ID: r.id, Found: r.found.Load(), Done: r.done.Load(), Created: r.created.Load(), Updated: r.updated.Load()})
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("Import %s could not report: %v", r.id, err)
			}
			continue
		}
		if now.StopAsked {
			r.stop()
			return
		}
		if len(now.Mapping) > 0 {
			next := answer{confirmed: now.Phase == "importing"}
			if err := json.Unmarshal(now.Mapping, &next.choices); err != nil {
				log.Printf("Import %s could not read what was chosen: %v", r.id, err)
				continue
			}
			// The same answer comes with every beat, so one that finds the run busy is not lost.
			select {
			case r.answers <- next:
			default:
			}
		}
	}
}

var labelColors = []string{"#2563eb", "#16a34a", "#d97706", "#dc2626", "#7c3aed", "#0891b2", "#db2777", "#65a30d", "#64748b"}

// write brings the items in, each in its own transaction, then links parents once every item exists.
func (r *run) write(ctx context.Context, batch importer.Batch, choices Choices, project projectNow) error {
	states, match := project.states, choices.person(project.match)
	q := r.queries
	source := r.source.Name()
	tracker := trackerName(source)
	known := map[string]uuid.UUID{}
	rows, err := q.ImportedItems(ctx, queries.ImportedItemsParams{ProjectID: r.project, Source: source, Site: batch.Site, Actor: r.actor})
	if err != nil {
		return err
	}
	for _, row := range rows {
		known[row.SourceKey] = row.ItemID
	}
	labels, modules, cycles := map[string]uuid.UUID{}, map[string]uuid.UUID{}, map[string]pgtype.UUID{}
	r.undated = map[string]int{}
	defer func() {
		names := slices.Sorted(maps.Keys(r.undated))
		for _, name := range names {
			r.skip(name, fmt.Sprintf("this cycle has no dates in the source, so its %d item(s) are in no cycle. Add the cycle in "+product.Name+" with the same name and run the import again.", r.undated[name]))
		}
	}()
	// Oldest first, so the numbers in kam follow the order of the source. GitHub lists the newest first.
	slices.SortStableFunc(batch.Items, func(a, b importer.Item) int {
		if a.CreatedAt.IsZero() || b.CreatedAt.IsZero() {
			return 0
		}
		return a.CreatedAt.Compare(b.CreatedAt)
	})
	for _, item := range batch.Items {
		if err := ctx.Err(); err != nil {
			return err
		}
		state, ok := choices.Statuses[item.Status.Name]
		if !ok {
			state, _ = suggestState(item.Status, states)
		}
		err := r.app.Tx(ctx, func(tx pgx.Tx) error {
			tq := r.queries.WithTx(tx)
			return r.one(ctx, tx, tq, item, batch.Site, tracker, state, known, labels, modules, cycles, match)
		})
		if err != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		r.done.Add(1)
		if err != nil {
			log.Printf("Import %s could not save %s: %v", r.id, item.Key, err)
			r.skip(importer.ShownKey(item.Key), "could not be saved")
		}
	}
	for _, item := range batch.Items {
		if item.ParentKey == "" {
			continue
		}
		child, parent := known[item.Key], known[item.ParentKey]
		if child == uuid.Nil {
			continue
		}
		if parent == uuid.Nil {
			r.skip(importer.ShownKey(item.Key), "its parent "+item.ParentKey+" was not brought over, so it has no parent")
			continue
		}
		if _, err := q.SetImportedParent(ctx, queries.SetImportedParentParams{Child: child, Parent: parent, Actor: r.actor}); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			r.skip(importer.ShownKey(item.Key), "its parent "+item.ParentKey+" would make a loop, so it has no parent")
		}
	}
	return nil
}

func day(v string) pgtype.Date {
	if !items.ValidDay(&v) || v == "" {
		return pgtype.Date{}
	}
	t, _ := time.Parse(time.DateOnly, v)
	return pgtype.Date{Time: t, Valid: true}
}

func (r *run) one(ctx context.Context, tx pgx.Tx, q *queries.Queries, item importer.Item, site, tracker string, state uuid.UUID, known, labels, modules map[string]uuid.UUID,
	cycles map[string]pgtype.UUID, match func(importer.Person) (uuid.UUID, bool)) (failed error) {
	if err := q.MarkImportSource(ctx); err != nil {
		return err
	}
	key := importer.ShownKey(item.Key)
	var module, cycle pgtype.UUID
	if name := limitName(item.Module); name != "" {
		id, ok := modules[strings.ToLower(name)]
		if !ok {
			made, err := q.EnsureImportModule(ctx, queries.EnsureImportModuleParams{ProjectID: r.project, Name: name, Actor: r.actor})
			if err != nil {
				return err
			}
			id = made
		}
		module = pgtype.UUID{Bytes: id, Valid: true}
	}
	if item.Cycle != nil {
		name := limitName(item.Cycle.Name)
		c, ok := cycles[strings.ToLower(name)]
		if !ok && name != "" {
			found, err := q.FindImportCycle(ctx, queries.FindImportCycleParams{ProjectID: r.project, Name: name, Actor: r.actor})
			switch {
			case err == nil:
				c = pgtype.UUID{Bytes: found, Valid: true}
			case !errors.Is(err, pgx.ErrNoRows):
				return err
			default:
				starts, ends := day(item.Cycle.StartsOn), day(item.Cycle.EndsOn)
				if starts.Valid && ends.Valid && !ends.Time.Before(starts.Time) {
					made, err := q.CreateImportCycle(ctx, queries.CreateImportCycleParams{ProjectID: r.project, Name: name, StartsOn: starts, EndsOn: ends, Actor: r.actor})
					if err != nil {
						return err
					}
					c = pgtype.UUID{Bytes: made, Valid: true}
				}
			}
		}
		if !c.Valid {
			r.mu.Lock()
			r.undated[name]++
			r.mu.Unlock()
		}
		cycle = c
	}
	start, due := day(item.StartDate), day(item.DueDate)
	if start.Valid && due.Valid && due.Time.Before(start.Time) {
		start = pgtype.Date{}
	}
	priority := item.Priority
	if !items.ValidPriority(priority) {
		priority = "none"
	}
	title, description := cleanTitle(item.Title), cleanText(item.Description, item.URL)
	id, existed := known[item.Key]
	if existed {
		changed, err := q.UpdateImportedItem(ctx, queries.UpdateImportedItemParams{ItemID: id, ProjectID: r.project, StateID: state, Actor: r.actor,
			Title: title, Description: description, Priority: priority, StartDate: start, DueDate: due, CycleID: cycle, ModuleID: module})
		if err != nil {
			return err
		}
		if changed > 0 {
			defer func() {
				if failed == nil {
					r.updated.Add(1)
				}
			}()
		}
	} else {
		created := pgtype.Timestamptz{}
		if !item.CreatedAt.IsZero() {
			created = pgtype.Timestamptz{Time: item.CreatedAt, Valid: true}
		}
		made, err := q.CreateImportedItem(ctx, queries.CreateImportedItemParams{ProjectID: r.project, StateID: state, Actor: r.actor,
			Title: title, Description: description, Priority: priority, StartDate: start, DueDate: due, CycleID: cycle, ModuleID: module,
			CreatedAt: created, Source: r.source.Name(), Site: site, SourceKey: item.Key})
		if err != nil {
			return err
		}
		id = made
		defer func() {
			if failed == nil {
				known[item.Key] = id
				r.created.Add(1)
			}
		}()
	}
	if err := items.SaveTextVersion(ctx, tx, id, nil, r.actor); err != nil {
		return err
	}
	var labelIDs []uuid.UUID
	newLabels := map[string]uuid.UUID{}
	for _, name := range item.Labels {
		name = limitName(name)
		if name == "" {
			continue
		}
		lid, ok := labels[strings.ToLower(name)]
		if !ok {
			made, err := q.EnsureImportLabel(ctx, queries.EnsureImportLabelParams{ProjectID: r.project, Name: name, Color: labelColors[len(labels)%len(labelColors)], Actor: r.actor})
			if err != nil {
				return err
			}
			lid = made
			newLabels[strings.ToLower(name)] = made
		}
		labelIDs = append(labelIDs, lid)
	}
	if len(labelIDs) > 0 {
		if err := q.AddImportedLabels(ctx, queries.AddImportedLabelsParams{ItemID: id, LabelIds: labelIDs, Actor: r.actor}); err != nil {
			return err
		}
	}
	var people []uuid.UUID
	for _, p := range item.Assignees {
		if pid, ok := match(p); ok {
			people = append(people, pid)
		}
	}
	if len(people) > 0 {
		if err := q.AddImportedAssignees(ctx, queries.AddImportedAssigneesParams{ItemID: id, People: people, Actor: r.actor}); err != nil {
			return err
		}
	}
	if link := sourceLink(item.URL); link != "" {
		if err := q.AddImportedLink(ctx, queries.AddImportedLinkParams{ItemID: id, Title: limitName(key + " in " + tracker), Url: link, Actor: r.actor}); err != nil {
			return err
		}
	}
	if err := r.comments(ctx, tx, q, id, item, tracker, match); err != nil {
		return err
	}
	// Caches change only once the transaction may commit.
	maps.Copy(labels, newLabels)
	if module.Valid {
		modules[strings.ToLower(limitName(item.Module))] = module.Bytes
	}
	if item.Cycle != nil && cycle.Valid {
		cycles[strings.ToLower(limitName(item.Cycle.Name))] = cycle
	}
	return nil
}

func (r *run) comments(ctx context.Context, tx pgx.Tx, q *queries.Queries, item uuid.UUID, from importer.Item, tracker string, match func(importer.Person) (uuid.UUID, bool)) error {
	if len(from.Comments) == 0 {
		return nil
	}
	if may, err := q.MayImportComments(ctx, queries.MayImportCommentsParams{ItemID: item, Actor: r.actor}); err != nil || !may {
		return cmp.Or(err, pgx.ErrNoRows)
	}
	had, err := q.ImportedComments(ctx, item)
	if err != nil {
		return err
	}
	before := map[string]queries.ImportedCommentsRow{}
	for _, c := range had {
		before[c.SourceID] = c
	}
	for _, c := range from.Comments {
		author, ok := match(c.Author)
		body := cleanText(c.Body, from.URL)
		if !ok {
			author = ImportedAuthor
			body = "**" + escapeMarkdown(orName(label(c.Author))) + "** wrote in " + tracker + ":\n\n" + body
		}
		body = limitText(body, from.URL)
		if strings.TrimSpace(c.Body) == "" {
			continue
		}
		if old, ok := before[c.ID]; ok {
			if old.Body != body {
				if err := items.EditComment(ctx, tx, item, items.EditCommentParams{ID: old.CommentID, Body: body}, r.actor); err != nil {
					return err
				}
			}
			continue
		}
		at := pgtype.Timestamptz{Time: c.At, Valid: !c.At.IsZero()}
		if !at.Valid {
			at = pgtype.Timestamptz{Time: time.Now(), Valid: true}
		}
		id, err := items.AddComment(ctx, tx, items.AddCommentParams{ItemID: item, Author: author, Body: body, At: at})
		if err != nil {
			return err
		}
		if err := q.RememberImportedComment(ctx, queries.RememberImportedCommentParams{ItemID: item, SourceID: c.ID, CommentID: id}); err != nil {
			return err
		}
	}
	return nil
}

func orName(name string) string {
	if strings.TrimSpace(name) == "" {
		return "Someone"
	}
	return name
}

// kam reads these links as mentions, item references and files. Text from elsewhere must not make them.
var kamLinks = strings.NewReplacer("](person:", `]\(person:`, "](item:", `]\(item:`, "](file:", `]\(file:`)

// cleanText scrubs credentials and kam references from text of the source, and keeps it within the item limit.
func cleanText(text, url string) string {
	text = kamLinks.Replace(support.ScrubSecrets(strings.ReplaceAll(text, "\r\n", "\n")))
	return limitText(text, url)
}

func limitText(text, url string) string {
	if utf8.RuneCountInString(text) <= items.ItemTextLimit {
		return text
	}
	more := "\n\n… The rest is too long for " + product.Name
	if url != "" {
		more += "; read it at " + url
	}
	more += "."
	return string([]rune(text)[:items.ItemTextLimit-utf8.RuneCountInString(more)]) + more
}

func cleanTitle(title string) string {
	title = strings.Join(strings.Fields(support.ScrubSecrets(title)), " ")
	if title == "" {
		return "(no title)"
	}
	if utf8.RuneCountInString(title) > 250 {
		return string([]rune(title)[:249]) + "…"
	}
	return title
}

func limitName(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	if utf8.RuneCountInString(name) > 120 {
		return string([]rune(name)[:119]) + "…"
	}
	return name
}

func escapeMarkdown(text string) string {
	return strings.NewReplacer("*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`, "<", `\<`, "`", "\\`").Replace(text)
}

// sourceLink keeps only web addresses, so an item link never runs anything.
func sourceLink(url string) string {
	if (strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "http://")) && len(url) <= 2048 && !strings.ContainsAny(url, " \n") {
		return url
	}
	return ""
}

// String keeps fmt from printing the token if a source is ever logged.
func (r *run) String() string { return fmt.Sprintf("import %s", r.id) }
