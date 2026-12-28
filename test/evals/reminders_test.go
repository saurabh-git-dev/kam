// Package evals asks the real model what Pilot would do with typical requests and checks its tool calls. They cost
// money, so they run only with a key: KAM_EVAL_ANTHROPIC_KEY, and KAM_EVAL_MODEL for another model than Pilot's.
// Run them before changing Pilot's prompt, its tools' descriptions or its model.
package evals

import (
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	contract "kam/internal/contracts/assistant"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/reminders"
	"kam/internal/integrations/all"
)

// reminderCall is what Pilot gave create_reminder, as far as the cases check it.
type reminderCall struct {
	PostHere bool     `json:"post_here"`
	InThread bool     `json:"in_thread"`
	OnlyMe   bool     `json:"only_me"`
	Mention  []string `json:"mention"`
	Channels []string `json:"channels"`
}

// asked is what Pilot did with one request: the reminder it made, and the choices it offered.
type asked struct {
	reminder *reminderCall
	choices  []string
	text     string
}

// channels are the person's reminder channels as the context gives them: Slack and web push reach them, email is
// not available in this server.
var channels = []reminders.Channel{
	{Key: "slack", Name: "Slack", Words: []string{"DM", "Slack message"}, Available: true, Default: true},
	{Key: "web", Name: "Web push", Words: []string{"push", "push notification", "browser"}, Available: true},
	{Key: "email", Name: "Email", Words: []string{"mail"}, Why: "Email is currently not available."},
}

// refuse answers create_reminder as the service would for a channel that can't reach the person, by key.
var refuse = map[string]string{
	"email": "Email is currently not available. Nothing was saved. It can go to Slack or Web push instead, or to the inbox alone.",
}

func providers(t *testing.T) assistant.Providers {
	key := os.Getenv("KAM_EVAL_ANTHROPIC_KEY")
	if key == "" {
		t.Skip("set KAM_EVAL_ANTHROPIC_KEY to run the evals against the real model")
	}
	if err := all.Register(); err != nil {
		t.Fatal(err)
	}
	model := os.Getenv("KAM_EVAL_MODEL")
	if model == "" {
		model = "claude-opus-5-5"
	}
	return assistant.Providers{HTTP: &http.Client{Timeout: 3 * time.Minute},
		List: []assistant.Provider{{Kind: "anthropic", Key: key, Model: model, Effort: "medium", MaxOutput: 16_000}}}
}

// ask asks Pilot as it is asked in a Slack channel, and answers its other lookups with nothing, for a few rounds.
func ask(t *testing.T, p assistant.Providers, request string) asked {
	t.Helper()
	place := assistant.Elsewhere("Slack", contract.Shows{Buttons: true}) + assistant.ReminderChannels(channels)
	history := []assistant.Message{assistant.Question(request, time.Date(2027, 1, 11, 9, 0, 0, 0, time.UTC), "Rae Owner", []string{"Kam (KAM)"}, nil, nil, place, nil)}
	var out asked
	for range 4 {
		reply, err := p.Chat(t.Context(), history, assistant.Web{}, nil, false, assistant.Hears{Said: func(string) {}, Looked: func(assistant.Step, bool) {}})
		if err != nil {
			t.Fatal(err)
		}
		out.text = reply.Final
		if len(reply.Calls) == 0 {
			return out
		}
		var results []assistant.Result
		for _, call := range reply.Calls {
			result := assistant.Result{Call: call, Text: "Nothing found."}
			switch call.Name {
			case "create_reminder":
				var made reminderCall
				if err := json.Unmarshal(call.Input, &made); err != nil {
					t.Fatal(err)
				}
				result.Text = "Saved. Next run: 2027-01-11 17:00 (in 8 h)."
				for _, channel := range made.Channels {
					if why, ok := refuse[channel]; ok {
						result.Text, result.Failed = why, true
					}
				}
				if !result.Failed {
					out.reminder = &made
				}
			case "offer_choices":
				var offered struct{ Choices []string }
				_ = json.Unmarshal(call.Input, &offered)
				out.choices = offered.Choices
				result.Text = "The person sees them as buttons under your answer. End it with your question and wait for their reply."
			case "world_time":
				result.Text = "2027-01-11 09:00 UTC, Monday."
			case "list_reminders":
				result.Text = "The person has no reminders."
			}
			results = append(results, result)
		}
		sent, _ := assistant.Results(results)
		history = append(history, assistant.Message{Role: "assistant", Content: reply.Content}, sent)
	}
	return out
}

// TestReminderPlaces checks that Pilot reads from the person's words where a reminder shows and for whom.
func TestReminderPlaces(t *testing.T) {
	p := providers(t)
	for _, c := range []struct {
		request                  string
		postHere, onlyMe, thread bool
		mention                  string
		channels                 []string
	}{
		{request: "remind me tomorrow at 9 to send the invoice"},
		{request: "remind us here on Friday at 10 to review the release", postHere: true},
		{request: "set a reminder here but only visible to me for 5pm to check the build", postHere: true, onlyMe: true},
		{request: "in this channel, just for me, remind me at 6pm to stretch", postHere: true, onlyMe: true},
		{request: "in this thread, remind us at 4pm to merge the fix", postHere: true, thread: true},
		{request: "remind Alex Guest and me here at 3pm to deploy", postHere: true, mention: "Alex Guest"},
		{request: "remind me by Slack DM every Monday at 9 to plan the week", channels: []string{"slack"}},
		{request: "remind me in push notification at 5pm to stretch", channels: []string{"web"}},
	} {
		t.Run(c.request, func(t *testing.T) {
			t.Parallel()
			got := ask(t, p, c.request)
			r := got.reminder
			switch {
			case r == nil:
				t.Fatalf("no reminder; Pilot said: %s", got.text)
			case r.PostHere != c.postHere || r.OnlyMe != c.onlyMe || r.InThread != c.thread:
				t.Errorf("post_here %v only_me %v in_thread %v, want %v %v %v", r.PostHere, r.OnlyMe, r.InThread, c.postHere, c.onlyMe, c.thread)
			case c.mention != "" && !slices.ContainsFunc(r.Mention, func(name string) bool { return strings.Contains(name, c.mention) }):
				t.Errorf("mentions %v, want %s", r.Mention, c.mention)
			case !slices.Equal(r.Channels, c.channels):
				t.Errorf("channels %v, want %v", r.Channels, c.channels)
			}
		})
	}
}

// TestReminderRefused checks that Pilot asks, with choices, when a channel can't reach the person, and saves nothing
// elsewhere unasked.
func TestReminderRefused(t *testing.T) {
	p := providers(t)
	got := ask(t, p, "remind me in email at 8pm to water the plants")
	if got.reminder != nil {
		t.Fatalf("Pilot saved it elsewhere unasked: %+v", got.reminder)
	}
	if len(got.choices) < 2 {
		t.Fatalf("Pilot offered no choices; it said: %s", got.text)
	}
	if !strings.Contains(got.text, "not available") || strings.Contains(got.text, "admin") || strings.Contains(got.text, "Settings") {
		t.Errorf("Pilot did not say plainly that email is not available: %s", got.text)
	}
}
