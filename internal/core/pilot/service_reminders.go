package pilot

import (
	"context"
	"errors"
	"log"
	"slices"
	"strings"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
	"kam/internal/core/reminders"
	"kam/internal/platform/outside"

	"github.com/google/uuid"
)

// ReminderCategory is the category of a Pilot reminder's chat and of its requests.
const ReminderCategory = "reminder"

// RunReminder runs a person's own Pilot reminder: a fresh turn in the reminder's chat, made on its first run, with
// the person's access as it is now. The model reads the prompt, not earlier runs. It may read and suggest, never
// change anything: the person applies what it suggests. It is billed to the person like a chat.
func (s Service) RunReminder(ctx context.Context, turn reminders.PilotTurn) (reminders.PilotAnswer, error) {
	answer := reminders.PilotAnswer{Chat: turn.Chat}
	if ready, err := s.Ready(ctx, nil); err != nil || !ready {
		if err == nil {
			err = reminders.Skipped{Reason: "AI is turned off."}
		}
		return answer, err
	}
	projects, err := s.Queries.AIProjects(ctx, turn.Person)
	if err != nil {
		return answer, err
	}
	who := assistant.Caller{Person: turn.Person, Scheduled: true}
	var names, scope []string
	var ids []uuid.UUID
	for _, p := range projects {
		if p.Mode == "off" || len(turn.Projects) > 0 && !slices.Contains(turn.Projects, p.ID) {
			continue
		}
		who.Projects = append(who.Projects, p.Key)
		names = append(names, p.Name+" ("+p.Key+")")
		ids = append(ids, p.ID)
		scope = append(scope, p.Key)
		if p.Mode == "propose" && p.CanEdit {
			who.Suggests = append(who.Suggests, p.Key)
		}
	}
	if len(turn.Projects) > 0 && len(ids) == 0 {
		return answer, reminders.Skipped{Reason: "You can't open the projects of this reminder any more, or Pilot is off in them."}
	}
	if answer.Chat == uuid.Nil {
		params := queries.CreateAIChatParams{Actor: turn.Person, Category: ReminderCategory}
		if len(turn.Projects) > 0 {
			params.Scope = ids
		}
		if answer.Chat, err = s.Queries.CreateAIChat(ctx, params); err != nil {
			return answer, err
		}
	} else if err := s.Queries.DismissOpenSuggestions(ctx, answer.Chat); err != nil {
		return answer, err
	}
	a := &Answer{Service: s, Who: who, Chat: answer.Chat, Sources: &Sources{Service: s, Person: app.Person{ID: turn.Person, Name: turn.Name}},
		Emit: func(any) {}, Outside: s.noOutside(turn.Person)}
	a.History = []assistant.Message{assistant.Question(turn.Prompt, s.Today(ctx, turn.Person), turn.Name, names, who.Suggests,
		reminderPlace(turn, scope), nil)}
	ctx, cancel := context.WithTimeout(ctx, AnswerTimeout)
	defer cancel()
	err = a.Once(ctx, ReminderCategory)
	if a.Asking != nil {
		request := a.Asking.Number
		answer.Request = &request
		late, done := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer done()
		if id, err := s.Queries.RequestAnswer(late, queries.RequestAnswerParams{ChatID: a.Chat, RequestID: request}); err == nil && id > 0 {
			answer.Message = &id
		}
	}
	if err != nil {
		return answer, reminderFailure(err)
	}
	answer.Summary = summary(a.Final)
	return answer, nil
}

// reminderFailure tells a run that did not happen, such as with AI off or the allowance used up, from one that failed.
func reminderFailure(err error) error {
	var refusal Refusal
	if errors.As(err, &refusal) || errors.Is(err, assistant.ErrKey) || assistant.Failure(err) == "balance" {
		return reminders.Skipped{Reason: WhyNoAnswer(err, ReminderCategory)}
	}
	return errors.New(WhyNoAnswer(err, ReminderCategory))
}

// noOutside offers no outside connections: a scheduled run never acts in another service.
func (s Service) noOutside(person uuid.UUID) *pilotOutside {
	return &pilotOutside{s: s, person: person, tools: map[string]outsideTool{}, open: map[uuid.UUID]*outside.Session{}, failed: map[uuid.UUID]string{}}
}

func reminderPlace(turn reminders.PilotTurn, scope []string) string {
	var b strings.Builder
	b.WriteString("This is the person's own reminder \"" + turn.Title + "\", which runs on a schedule while they are away. ")
	b.WriteString("Start with a short summary of a few lines, which their notice shows; details can follow. ")
	b.WriteString("Suggest changes to work items only where the prompt asks for them; the person applies or dismisses them later. ")
	if turn.LastRun != nil {
		b.WriteString("It last ran at " + turn.LastRun.UTC().Format(time.RFC3339) + "; for what changed since, list items changed since then. ")
	} else {
		b.WriteString("This is its first run. ")
	}
	if len(scope) > 0 {
		b.WriteString("It is about these projects only: " + strings.Join(scope, ", ") + ". ")
	}
	return b.String() + "\n"
}

// summary is the start of the answer, for the notice: its first paragraph, cut short.
func summary(text string) string {
	text = strings.TrimSpace(postable(text))
	if first, _, found := strings.Cut(text, "\n\n"); found {
		text = first
	}
	if runes := []rune(text); len(runes) > 600 {
		text = strings.TrimSpace(string(runes[:599])) + "…"
	}
	return text
}

// ReminderCap is how many Pilot reminders each person may have running, as Pilot's settings say.
func (s Service) ReminderCap(ctx context.Context) int {
	settings, err := s.Queries.AISettings(ctx)
	if err != nil {
		log.Printf("Pilot's settings could not be read: %v", err)
		return reminders.DefaultPilotCap
	}
	return int(settings.ReminderCap)
}
