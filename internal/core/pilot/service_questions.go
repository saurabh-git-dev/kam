package pilot

import (
	"context"
	"errors"
	"log"
	"slices"
	"strings"
	"time"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/access"
	"kam/internal/core/app"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Pilot as a service of the rest of kam, such as a chat bot that asks it about a message its rules could not read.

var _ pilotpoint.Service = Service{}

func (s Service) Ready(ctx context.Context, tx pgx.Tx) (bool, error) {
	q := s.Queries
	if tx != nil {
		q = q.WithTx(tx)
	}
	settings, err := q.Settings(ctx)
	return err == nil && settings.Enabled && settings.HasProvider, err
}

// Ask keeps a message handed over by a surface in the session of its place, where it waits for an answer. The answer
// takes every message that waits there, and goes through the surface.
func (s Service) Ask(ctx context.Context, message pilotpoint.Message) (func(context.Context), error) {
	answer, err := s.ask(ctx, message)
	if refusal, ok := errors.AsType[Refusal](err); ok {
		return nil, pilotpoint.Refusal{Message: refusal.Message}
	}
	return answer, err
}

func (s Service) ask(ctx context.Context, message pilotpoint.Message) (func(context.Context), error) {
	if _, known := pilotpoint.Lookup(message.Surface); !known {
		return nil, errors.New("pilot: no surface " + message.Surface)
	}
	if err := s.requirePilotUse(ctx, message.Asker.ID); err != nil {
		return nil, err
	}
	if ready, err := s.Ready(ctx, nil); err != nil || !ready {
		if err == nil {
			err = Refusal{Status: 409, Message: "AI is turned off in this " + product.Name + "."}
		}
		return nil, err
	}
	if off, err := s.PlaceTurnedOff(ctx, message.Surface); err != nil || off {
		if err == nil {
			err = Refusal{Status: 409, Message: "Pilot is turned off here."}
		}
		return nil, err
	}
	person, session, trigger := message.Asker.ID, message.Session, "message"
	if session != uuid.Nil {
		trigger = "choice"
		about, err := s.Queries.Session(ctx, queries.SessionParams{ID: session, Actor: person})
		if errors.Is(err, pgx.ErrNoRows) || err == nil && about.Locked {
			return nil, Refusal{Status: 404, Message: "That session is no longer there. Ask again."}
		}
		if err != nil {
			return nil, err
		}
	} else {
		var err error
		session, err = s.Queries.SessionAt(ctx, queries.SessionAtParams{Actor: person, Surface: message.Surface, PlaceKey: message.PlaceKey, Ongoing: message.Ongoing})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	// A conversation that goes on and fills its share of the model's window goes on in a new session, which takes
	// along the end of the old one and its notes.
	var from uuid.UUID
	var carried string
	if session != uuid.Nil && message.Session == uuid.Nil && message.Ongoing {
		var err error
		if carried, err = s.carryOver(ctx, person, session); err != nil {
			return nil, err
		}
		if carried != "" {
			from, session = session, uuid.Nil
		}
	}
	files, err := s.filesToKeep(message.Files)
	if err != nil {
		return nil, err
	}
	var added int64
	err = s.Tx(ctx, func(tx pgx.Tx) (err error) {
		q := s.Queries.WithTx(tx)
		if session == uuid.Nil {
			session, err = q.CreateSession(ctx, queries.CreateSessionParams{Actor: person, Surface: message.Surface, Archived: true,
				PlaceKey: message.PlaceKey, Place: message.Place})
			if err != nil {
				return err
			}
			if err := q.TouchSession(ctx, queries.TouchSessionParams{ID: session, Title: SessionTitle(message.Text)}); err != nil {
				return err
			}
		} else if message.Ongoing {
			if err := q.SetSessionPlace(ctx, queries.SetSessionPlaceParams{ID: session, Place: message.Place}); err != nil {
				return err
			}
		}
		if from != uuid.Nil {
			if err := q.AddSubResult(ctx, queries.AddSubResultParams{SessionID: session, Content: engine.Said(carried).Content, Text: carried, Refers: from}); err != nil {
				return err
			}
		}
		// What others read at the place is public; what stays among few, or with the asker, is private.
		audience := "private"
		if message.Shared && !message.Private {
			audience = "public"
		}
		added, err = q.AddWaitingMessage(ctx, queries.AddWaitingMessageParams{SessionID: session, Content: engine.Said(message.Text).Content, Audience: audience,
			Text: message.Text, Origin: message.Origin, Files: files})
		if errors.Is(err, pgx.ErrNoRows) {
			return Refusal{Status: 429, Message: "Too many of your messages wait for Pilot here. Wait for its answer."}
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context) {
		if s.answerSession(ctx, session, trigger) {
			return
		}
		// Nothing taken: an answer runs there, which takes it next, unless one took it already.
		if waits, err := s.Queries.StillWaiting(ctx, added); err == nil && waits {
			s.mark(ctx, message.Surface, message.Origin, Waiting)
		}
	}, nil
}

// Answering says whether an answer runs now in the person's session at the message's place.
func (s Service) Answering(ctx context.Context, message pilotpoint.Message) (bool, error) {
	session := message.Session
	if session == uuid.Nil {
		var err error
		session, err = s.Queries.SessionAt(ctx, queries.SessionAtParams{Actor: message.Asker.ID, Surface: message.Surface, PlaceKey: message.PlaceKey, Ongoing: message.Ongoing})
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
	}
	return s.Queries.SessionAnswering(ctx, queries.SessionAnsweringParams{ID: session, Actor: message.Asker.ID})
}

// Talking says whether the person has a session at the message's place that their next message there goes on in.
func (s Service) Talking(ctx context.Context, tx pgx.Tx, message pilotpoint.Message) (bool, error) {
	q := s.Queries
	if tx != nil {
		q = q.WithTx(tx)
	}
	_, err := q.SessionAt(ctx, queries.SessionAtParams{Actor: message.Asker.ID, Surface: message.Surface, PlaceKey: message.PlaceKey, Ongoing: message.Ongoing})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// Waiting and taken are the marks a surface shows on a message that waits for an earlier answer, and once an answer
// takes it.
const (
	Waiting = "waiting"
	Taken   = "taken"
)

// mark shows on a message where it stands, where its surface can. Only the person sees it, so a failure is only logged.
func (s Service) mark(ctx context.Context, kind string, origin []byte, mark string) {
	surface, ok := pilotpoint.Lookup(kind)
	if !ok || surface.Mark == nil || len(origin) == 0 {
		return
	}
	if err := surface.Mark(s.PlugOn(pilotpoint.Surfaces.Name, kind, s.Core(kind)))(ctx, origin, mark); err != nil {
		log.Printf("A message to Pilot could not be marked %s: %v", mark, err)
	}
}

// RunAgain answers the messages held in one of the person's sessions.
func (s Service) RunAgain(ctx context.Context, person, session uuid.UUID) (func(context.Context), error) {
	if err := s.requirePilotUse(ctx, person); err != nil {
		if refusal, ok := errors.AsType[Refusal](err); ok {
			err = pilotpoint.Refusal{Message: refusal.Message}
		}
		return nil, err
	}
	n, err := s.Queries.RunHeldAgain(ctx, queries.RunHeldAgainParams{ID: session, Actor: person})
	if err == nil && n == 0 {
		err = pgx.ErrNoRows
	}
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context) { s.answerSession(ctx, session, "again") }, nil
}

func (s Service) RemoveHeldMessages(ctx context.Context, person, session uuid.UUID) error {
	n, err := s.Queries.RemoveHeld(ctx, queries.RemoveHeldParams{ID: session, Actor: person})
	if err == nil && n == 0 {
		err = pgx.ErrNoRows
	}
	return err
}

// answerSession answers what waits in a session, one answer at a time, until nothing waits. While an answer runs
// there, it leaves the messages to that answer, which looks again when it ends. It says whether it took any at first:
// none means they wait for that answer. Messages it takes after its first answer waited for it, and are marked taken.
func (s Service) answerSession(ctx context.Context, session uuid.UUID, trigger string) bool {
	for first := true; ; first = false {
		taken, err := s.Queries.ClaimSession(ctx, session)
		if err != nil {
			log.Printf("Pilot could not take the messages of a session: %v", err)
			return !first
		}
		if len(taken) == 0 {
			return !first
		}
		if !first {
			if about, err := s.Queries.AnsweringSession(ctx, session); err == nil {
				for _, one := range taken {
					s.mark(ctx, about.Surface, one.Origin, Taken)
				}
			}
		}
		s.answerTaken(ctx, session, taken, trigger)
		trigger = "message"
	}
}

// answerTaken writes one answer to the messages it took, and posts it under the last of them. One that can't be
// written holds them, and the person is told so where they asked. A sub session's answer goes to its parent.
func (s Service) answerTaken(ctx context.Context, id uuid.UUID, taken []queries.ClaimSessionRow, trigger string) {
	// What is saved and posted after the answer has a little time of its own, also when the answer ran out of time.
	after := func() (context.Context, context.CancelFunc) {
		return context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	}
	defer func() {
		late, done := after()
		defer done()
		if err := s.Queries.ReleaseSession(late, id); err != nil {
			log.Printf("A session of Pilot could not be freed: %v", err)
		}
	}()
	session, err := s.Queries.AnsweringSession(ctx, id)
	if err != nil {
		log.Printf("Pilot could not read a session: %v", err)
		return
	}
	limits, err := s.Queries.SubSettings(ctx)
	if err != nil {
		log.Printf("Pilot's limits for sub sessions could not be read: %v", err)
	}
	ctx, cancel := context.WithTimeout(ctx, s.answerTime(ctx, session.ParentID.Valid, false))
	defer cancel()
	go s.renewSessionLease(ctx, id, cancel)
	if session.ParentID.Valid && limits.ProgressMinutes > 0 {
		go s.progress(ctx, session, time.Duration(limits.ProgressMinutes)*time.Minute)
	}
	texts := make([]string, len(taken))
	for i, one := range taken {
		texts[i] = one.Text
	}
	answer := pilotpoint.Answer{Session: id, Asked: strings.Join(texts, "\n\n")}
	var a *Answer
	if err = s.takeFiles(ctx, session, taken); err == nil {
		a, err = s.prepareAnswer(ctx, session, taken, trigger, &answer)
	}
	if err == nil {
		defer a.Outside.Close()
		err = a.Once(ctx, session.Surface)
		answer.Text = shownText(session.Surface, a.Final, a.Calls)
		answer.Private = a.Who.Private.Used()
	}
	late, done := after()
	defer done()
	var request int64
	if a != nil && a.Asking != nil {
		request = a.Asking.Number
	}
	origin := taken[len(taken)-1].Origin
	if request != 0 && answer.Private {
		if err := s.Queries.MarkPrivateContext(late, request); err != nil {
			log.Printf("That an answer used private context could not be kept: %v", err)
		}
	}
	if request != 0 {
		answer.Number = request
		plan, err := s.Plan(late, session.PersonID, request)
		if err != nil {
			log.Printf("The plan of an answer could not be read: %v", err)
		}
		answer.Plan = plan
	}
	if surface, _ := pilotpoint.Lookup(session.Surface); err != nil && surface.Post == nil && !session.ParentID.Valid {
		s.failedHere(late, id, request, taken, err)
		return
	}
	var stopped bool
	if err != nil {
		ending := endingOf(err)
		// A sub session the person stopped did not fail: nothing is logged, and no place hears of it.
		if stopped = session.ParentID.Valid && ending == "stopped"; stopped {
			answer.Text = engine.StoppedByPerson
		} else {
			answer.Text = WhyNoAnswer(err, session.Surface)
		}
		answer.Failed, answer.Held = true, true
		answer.Actions, answer.Choices = nil, nil
		// A sub session that ran out of time or failed hands its parent what it noted on the way.
		if session.ParentID.Valid {
			if notes, err := s.Queries.SessionNotes(late, id); err == nil && len(notes) > 0 {
				answer.Text += "\n\n" + NotesAnswer(notes)
			}
		}
		if request != 0 {
			if err := s.Queries.FailRequest(late, queries.FailRequestParams{ID: request, Failure: answer.Text}); err != nil {
				log.Print("Why an answer failed could not be kept")
			}
		}
		held, err := s.Queries.HoldMessages(late, queries.HoldMessagesParams{SessionID: id, RequestID: request})
		if err != nil {
			log.Printf("The messages of a failed answer could not be held: %v", err)
		}
		if len(held) > 0 {
			origin = held[len(held)-1].Origin
		}
		// The session's page says how it ended, not that it was interrupted. After the hold, which takes back what the answer wrote.
		if session.ParentID.Valid || ending == "empty" {
			var asking *int64
			if request != 0 {
				asking = &request
			}
			if err := s.Queries.AddMessage(late, queries.AddMessageParams{SessionID: id, Role: "assistant", Content: engine.PartialAnswer("").Content,
				Ending: ending, RequestID: asking}); err != nil {
				log.Print("How an answer ended could not be saved")
			}
		}
	}
	if session.ParentID.Valid {
		s.subFinished(late, session, answer, stopped)
		return
	}
	post := pilotpoint.Post{Session: id, Person: session.PersonID, Origin: origin, Place: session.Place, Answer: answer}
	for _, one := range taken[:len(taken)-1] {
		if len(one.Origin) > 0 {
			post.Taken = append(post.Taken, one.Origin)
		}
	}
	s.Post(late, session.Surface, request, post)
	if surface, _ := pilotpoint.Lookup(session.Surface); !surface.Shows.Workings {
		s.postEndResult(late, session, uuid.Nil, origin)
	}
}

// endingOf is how an answer that failed with err ended, as its session's page says it.
func endingOf(err error) string {
	switch {
	case errors.Is(err, ErrEmpty):
		return "empty"
	case errors.Is(err, context.Canceled) || errors.Is(err, ErrStopped):
		return "stopped"
	case errors.Is(err, context.DeadlineExceeded):
		return "limit"
	}
	return "failed"
}

// failedHere ends an answer that failed in one of core's own places, where the person reads the session itself: the
// messages it took stay asked, and the session says that the answer failed, so the person can try again there.
func (s Service) failedHere(ctx context.Context, session uuid.UUID, request int64, taken []queries.ClaimSessionRow, failure error) {
	log.Printf("AI request failed (session, %s)", engine.Reason(failure))
	ids := make([]int64, len(taken))
	for i, one := range taken {
		ids[i] = one.ID
	}
	var asking *int64
	if request != 0 {
		asking = &request
	}
	// Not yet taken when the answer failed before it began.
	if _, err := s.Queries.TakeMessages(ctx, queries.TakeMessagesParams{Ids: ids, RequestID: asking}); err != nil {
		log.Printf("The messages of a failed answer could not be kept: %v", err)
	}
	if err := s.Queries.AddMessage(ctx, queries.AddMessageParams{SessionID: session, Role: "assistant", Content: engine.PartialAnswer("").Content,
		Ending: "failed", RequestID: asking}); err != nil {
		log.Print("A failed answer could not be saved")
	}
}

// renewSessionLease says that an answer runs in the session until ctx ends. A session that stops saying so lost its answer
// with its app, and Interrupted finds it. When the person stopped it, the answer stops.
func (s Service) renewSessionLease(ctx context.Context, session uuid.UUID, stop context.CancelFunc) {
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			kept, err := s.Queries.RenewSessionLease(ctx, session)
			if err != nil && ctx.Err() == nil {
				log.Printf("A session of Pilot could not say it is working: %v", err)
			}
			if err == nil && kept == 0 {
				stop()
				return
			}
		}
	}
}

// Interrupted finds the answers that stopped with their app. One that stopped a short while ago runs again by
// itself, once, with the messages that waited behind it; any other holds its messages for the person, who is told so
// where they asked. Answers of core's own surfaces only end.
func (s Service) Interrupted(ctx context.Context) error {
	stopped, err := s.Queries.InterruptRequests(ctx)
	if err != nil {
		return err
	}
	for _, one := range stopped {
		surface, _ := pilotpoint.Lookup(one.Surface)
		// Only an answer runs again; a summary or a question to the advisor ends with the answer it was for.
		if surface.Post == nil || one.Kind != KindAnswer {
			continue
		}
		if one.Recent && one.Trigger != "again" {
			if _, err := s.Queries.ReopenRequest(ctx, one.ID); err != nil {
				return err
			}
			s.answerSession(ctx, one.SessionID, "again")
			continue
		}
		held, err := s.Queries.HoldMessages(ctx, queries.HoldMessagesParams{SessionID: one.SessionID, RequestID: one.ID})
		if err != nil {
			return err
		}
		if len(held) == 0 {
			continue
		}
		session, err := s.Queries.AnsweringSession(ctx, one.SessionID)
		if err != nil {
			return err
		}
		answer := pilotpoint.Answer{Session: one.SessionID, Text: "Pilot stopped before it answered.", Failed: true, Held: true}
		s.Post(ctx, one.Surface, one.ID, pilotpoint.Post{Session: one.SessionID, Person: session.PersonID, Origin: held[len(held)-1].Origin, Place: session.Place, Answer: answer})
	}
	return nil
}

// prepareAnswer is what an answer in a session reads: the person as they are now, the projects they may read, and
// the messages it took after those before them. The last carries what kam tells the model with it.
func (s Service) prepareAnswer(ctx context.Context, session queries.AnsweringSessionRow, taken []queries.ClaimSessionRow, trigger string,
	answer *pilotpoint.Answer) (*Answer, error) {
	surface, _ := pilotpoint.Lookup(session.Surface)
	asker, err := s.Queries.Asker(ctx, session.PersonID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, Refusal{Status: 403, Message: "You can no longer use Pilot."}
	}
	if err != nil {
		return nil, err
	}
	person := app.Person{ID: asker.ID, Email: asker.Email, Name: asker.Name, Role: asker.Role, Permissions: asker.Permissions}
	who := engine.Caller{Person: person.ID}
	// A reminder asked for "here" is posted for everyone at the session's place; a surface gives one only where it can.
	if len(session.Place) > 0 {
		who.Here = engine.Here{Kind: session.Surface, Place: session.Place}
	}
	projects, err := s.Queries.ProjectSettings(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	// A sub session of a chat about some projects reads only those.
	if session.Scope != nil {
		projects = slices.DeleteFunc(projects, func(p queries.ProjectSettingsRow) bool { return !slices.Contains(session.Scope, p.ID) })
	}
	AllowProjects(&who, projects)
	LeaveOutArchived(&who, projects)
	var names []string
	for _, p := range projects {
		if p.Mode != "off" && !p.Archived {
			names = append(names, p.Name+" ("+p.Key+")")
		}
		// Changes are shown as a plan with buttons, so only a place with buttons gets them.
		if p.Mode != "off" && surface.Shows.Buttons && !session.ReadOnly {
			AllowChanges(&who, p)
		}
	}
	who.Reach = reachOf(session.Surface, session.PlaceKey)
	asking := make([]string, len(taken))
	for i, one := range taken {
		asking[i] = one.Text
	}
	who.Private = &engine.Privately{Asked: strings.Join(asking, "\n")}
	if who.AskedIn, err = s.askedIn(ctx, session); err != nil {
		return nil, err
	}
	a := &Answer{Service: s, Who: who, Chat: session.ID, Sources: &Sources{Service: s, Person: person}, Emit: func(any) {},
		Origin: taken[len(taken)-1].Origin, Trigger: trigger, Sub: session.ParentID.Valid}
	if session.ModelID.Valid {
		a.Model = &Chosen{Model: session.ModelID.Bytes, Effort: session.Effort}
	}
	a.Did = func(action pilotpoint.Action) { answer.Actions = append(answer.Actions, action) }
	a.Offer = func(offered []string) { answer.Choices = offered }
	a.Items = func(keys []string, total int) { answer.Items, answer.Total = keys, total }
	if surface.Shows.Reacts {
		a.Greet = func(kind string) { answer.Greeting = kind }
	}
	for _, one := range taken {
		a.Taken = append(a.Taken, one.ID)
	}
	if a.Web, err = s.Web(ctx); err != nil {
		return nil, err
	}
	files := make([][]engine.MessageFile, len(taken))
	for i, one := range taken {
		if files[i], err = filesOf(one.Files); err != nil {
			return nil, err
		}
	}
	if a.Outside, err = s.OutsideFor(ctx, who, false, nil); err != nil {
		return nil, err
	}
	listing := fileListing{place: surface.Label}
	if listing.reads, err = s.firstReads(ctx, a.Model); err != nil {
		a.Outside.Close()
		return nil, err
	}
	history, _, _, err := s.SessionHistory(ctx, session.ID, person.ID, false, false, &listing)
	if err == nil {
		var channels, memory string
		if channels, err = s.ReminderChannels(ctx, person.ID); err == nil {
			memory, err = s.remember(ctx, &a.Who, engine.RememberedAt{Surface: session.Surface, Source: a.Origin})
		}
		var near string
		if err == nil {
			near, err = s.nearby(ctx, session, who.Private)
		}
		if err == nil {
			place := engine.Elsewhere(surface.Label, surface.Shows) + a.Web.Context() + a.Outside.Context() + channels + memory + near
			for i, one := range taken {
				message := engine.Said(one.Text)
				if i == len(taken)-1 {
					message = engine.Question(one.Text, s.Today(ctx, person.ID), person.Name, names, who.Suggests, who.Acts, place, nil)
				}
				history = append(history, engine.WithMessageFiles(message, files[i], listing.place, listing.reads))
			}
			a.History = history
		}
	}
	if err != nil {
		a.Outside.Close()
		return nil, err
	}
	return a, nil
}

// Post shows an answer through its surface, and keeps what the surface posted for the request. A place that refuses
// is tried again in the background, after 15 seconds and then every minute, for the team's post_retry_minutes; then
// the answer stays in the session, marked as not posted.
func (s Service) Post(ctx context.Context, kind string, request int64, post pilotpoint.Post) {
	surface, ok := pilotpoint.Lookup(kind)
	if !ok || surface.Post == nil {
		return
	}
	send := func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		delivered, err := surface.Post(s.PlugOn(pilotpoint.Surfaces.Name, kind, s.Core(kind)))(ctx, post)
		if err == nil && request != 0 && len(delivered) > 0 {
			if err := s.Queries.Delivered(ctx, queries.DeliveredParams{ID: request, Delivered: delivered}); err != nil {
				log.Printf("What was posted for an answer could not be kept: %v", err)
			}
		}
		return err
	}
	err := send(ctx)
	if err == nil {
		return
	}
	go func(ctx context.Context) {
		minutes, read := s.Queries.PostRetryMinutes(ctx)
		if read != nil {
			log.Printf("How long to try posting an answer again could not be read: %v", read)
		}
		until, wait := time.Now().Add(time.Duration(minutes)*time.Minute), 15*time.Second
		for !time.Now().Add(wait).After(until) {
			time.Sleep(wait)
			if err = send(ctx); err == nil {
				return
			}
			wait = time.Minute
		}
		s.SaveIntegrationError(ctx, kind, "posting an answer of Pilot", err)
		if request != 0 {
			if err := s.Queries.NotPosted(ctx, queries.NotPostedParams{ID: request, Failure: "The answer could not be posted there."}); err != nil {
				log.Printf("An answer that was not posted could not be marked: %v", err)
			}
		}
	}(context.WithoutCancel(ctx))
}

// goOnIn is what came before in one of the person's chats, to go on in it: only one they may still open, whose last
// answer is finished.
func (s Service) goOnIn(ctx context.Context, session, person uuid.UUID) ([]engine.Message, error) {
	gone := Refusal{Status: 404, Message: "That chat is no longer there. Ask again."}
	about, err := s.Queries.Session(ctx, queries.SessionParams{ID: session, Actor: person})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && about.Locked {
		return nil, gone
	}
	if err != nil {
		return nil, err
	}
	history, last, _, err := s.SessionHistory(ctx, session, person, false, false, nil)
	if err != nil {
		return nil, err
	}
	if last != "assistant" {
		return nil, Refusal{Status: 409, Message: "Pilot is still answering there. Wait for it, then choose."}
	}
	return history, nil
}

// LastAnswer is the text of Pilot's last answer in one of the person's chats, as they read it in kam.
func (s Service) LastAnswer(ctx context.Context, person, session uuid.UUID) (string, error) {
	about, err := s.Queries.Session(ctx, queries.SessionParams{ID: session, Actor: person})
	if err != nil {
		return "", err
	}
	if about.Locked {
		return "", pgx.ErrNoRows
	}
	rows, err := s.Queries.Messages(ctx, queries.MessagesParams{SessionID: session, Actor: person})
	if err != nil {
		return "", err
	}
	messages, endings, times := make([]engine.Message, len(rows)), make([]string, len(rows)), make([]time.Time, len(rows))
	for i, row := range rows {
		messages[i], endings[i], times[i] = engine.Message{Role: row.Role, Content: row.Content}, row.Ending, row.CreatedAt.Time
	}
	entries, err := engine.Show(messages, endings, times, nil)
	if err != nil {
		return "", err
	}
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].Role != "assistant" {
			continue
		}
		var parts []string
		for _, piece := range entries[i].Parts {
			if piece.Text != "" {
				parts = append(parts, piece.Text)
			}
		}
		return strings.Join(parts, "\n\n"), nil
	}
	return "", pgx.ErrNoRows
}

// carryOver is what a session that goes on takes along from the person's session at the place, when that one fills
// its share of the window of the model that answers there: the end of what was said and its notes. It is empty while
// the session has room.
func (s Service) carryOver(ctx context.Context, person, session uuid.UUID) (string, error) {
	about, err := s.Queries.Session(ctx, queries.SessionParams{ID: session, Actor: person})
	if err != nil {
		return "", err
	}
	models, err := s.TaskModels(ctx, TaskMain)
	if err != nil || len(models) == 0 || !Full(about.ContextTokens, models[0].CompactAt) {
		return "", err
	}
	history, _, _, err := s.SessionHistory(ctx, session, person, false, false, nil)
	if err != nil {
		return "", err
	}
	notes, err := s.Queries.SessionNotes(ctx, session)
	if err != nil {
		return "", err
	}
	return engine.CarriedOver(session, engine.Transcript(history), notes), nil
}

// requirePilotUse refuses someone whose role does not include Pilot, whatever the surface that asks for them knows.
func (s Service) requirePilotUse(ctx context.Context, person uuid.UUID) error {
	asker, err := s.Queries.Asker(ctx, person)
	if err != nil {
		return err
	}
	if !access.Can(asker.Permissions, "pilot.use") {
		return Refusal{Status: 403, Message: "Your role in " + product.Name + " does not include Pilot AI. Ask an admin for it."}
	}
	return nil
}
