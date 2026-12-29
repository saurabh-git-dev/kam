package pilot

import (
	"cmp"
	"context"
	"errors"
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

// ReminderChannels is what a private question's context says of the channels this person's reminders can go to, or
// "" when Pilot can't change their reminders.
func (s Service) ReminderChannels(ctx context.Context, person uuid.UUID) (string, error) {
	if s.Reminders == nil {
		return "", nil
	}
	if may, err := s.Reminders.May(ctx, person, "reminders.write"); err != nil || !may {
		return "", err
	}
	list, err := s.Reminders.Channels(ctx, person)
	if err != nil {
		return "", err
	}
	return assistant.ReminderChannels(list), nil
}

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
		if p.Archived {
			who.Archived = append(who.Archived, p.Key)
		} else {
			names = append(names, p.Name+" ("+p.Key+")")
		}
		ids = append(ids, p.ID)
		scope = append(scope, p.Key)
		if (p.Allowed == "propose" || p.Allowed == "act") && p.CanEdit {
			who.Suggests = append(who.Suggests, p.Key)
		}
	}
	if len(turn.Projects) > 0 && len(ids) == 0 {
		return answer, reminders.Skipped{Reason: "You can't open the projects of this reminder any more, or Pilot is off in them."}
	}
	if answer.Chat == uuid.Nil {
		// The chat is kept with the archived ones, as the inbox already tells of each run.
		params := queries.CreateAIChatParams{Actor: turn.Person, Surface: ReminderCategory, Archived: true}
		if len(turn.Projects) > 0 {
			params.Scope = ids
		}
		if answer.Chat, err = s.Queries.CreateAIChat(ctx, params); err != nil {
			return answer, err
		}
	} else if err := s.Queries.DismissOpenActions(ctx, answer.Chat); err != nil {
		return answer, err
	}
	if err := s.Queries.TouchAIChat(ctx, queries.TouchAIChatParams{ID: answer.Chat, Title: ChatTitle(cmp.Or(turn.Title, turn.Prompt))}); err != nil {
		return answer, err
	}
	who.Reach = reachOf(ReminderCategory, "")
	a := &Answer{Service: s, Who: who, Chat: answer.Chat, Sources: &Sources{Service: s, Person: app.Person{ID: turn.Person, Name: turn.Name}},
		Emit: func(any) {}, Outside: s.noOutside(turn.Person)}
	memory, err := s.remember(ctx, &a.Who, assistant.RememberedAt{Surface: ReminderCategory})
	if err != nil {
		return answer, err
	}
	a.History = []assistant.Message{assistant.Question(turn.Prompt, s.Today(ctx, turn.Person), turn.Name, names, who.Suggests, nil,
		reminderPlace(turn, scope)+memory, nil)}
	ctx, cancel := context.WithTimeout(ctx, s.answerTime(ctx, false, false))
	defer cancel()
	err = a.Once(ctx, ReminderCategory)
	if a.Asking != nil {
		request := a.Asking.Number
		answer.Request = &request
		late, done := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer done()
		if id, err := s.Queries.RequestAnswer(late, queries.RequestAnswerParams{SessionID: a.Chat, RequestID: request}); err == nil && id > 0 {
			answer.Message = &id
		}
	}
	if err != nil {
		return answer, reminderFailure(err)
	}
	answer.Notice = notice(a.Final)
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

// reminderFormat is how a reminder's answer reads: short enough for a notice, unless the prompt asks for another
// form. The team's instructions for Pilot still apply on top.
const reminderFormat = `Answer in this form, which their notice shows whole. If the prompt asks for a form or a length of its own, such as one line, a table or a full report, do as the prompt says instead.
- One short headline line first.
- Then bullet points, one line each and about 7 at most. Give each work item its key and its link.
- When the answer is not a list, two or three short sentences instead of the bullets.
- No greeting, no "here is your reminder", no closing offer, and no headings or tables unless the prompt asks for them.
- When there is nothing to report, say so in one line, such as "Nothing due today."
`

func reminderPlace(turn reminders.PilotTurn, scope []string) string {
	var b strings.Builder
	b.WriteString("This is the person's own reminder \"" + turn.Title + "\", which runs on a schedule while they are away.\n")
	b.WriteString(reminderFormat)
	b.WriteString("Suggest changes to work items only when the prompt asks for them; they show as cards, so don't repeat them in the text, and the person applies or dismisses them later. ")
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

// noticeLength keeps even a full report whole. Only a longer answer is cut at a line and points to the chat, which
// each channel links to.
const noticeLength = 5000

// notice is the answer as its notice shows it: whole, unless it is unusually long.
func notice(text string) string {
	text = strings.TrimSpace(postable(text))
	runes := []rune(text)
	if len(runes) <= noticeLength {
		return text
	}
	cut := string(runes[:noticeLength])
	if line := strings.LastIndex(cut, "\n"); line > noticeLength/2 {
		cut = cut[:line]
	}
	return strings.TrimSpace(cut) + "\n\n… _The rest is in the chat._"
}
