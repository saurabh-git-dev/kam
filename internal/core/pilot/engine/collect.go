package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// The main model sends collectors to gather facts for it: read-only sub sessions that run at once, while it waits,
// each on its own area, and return their findings with the sources. They change nothing.

// MaxCollectors is how many collectors one call sends.
const MaxCollectors = 5

// Brief is a collector's task, in four parts.
type Brief struct {
	// Question is what to find out, not an activity.
	Question string
	// Where names the places to look: projects, work items, folders or files.
	Where string
	// Returns says what to return: findings with their sources, and what was not checked.
	Returns string
	// Stop says when to stop.
	Stop string
}

// Collectors run the briefs at once and return what each found, in their order.
type Collectors interface {
	Collect(ctx context.Context, briefs []Brief) ([]Found, error)
}

// Found is what one collector returned, and the sub session it worked in. Private says it read what was said in a
// private place, so the answer that sent it did too.
type Found struct {
	Session uuid.UUID
	Text    string
	Private bool
}

// collectorID finds the sub session of each collector in the result of collect.
var collectorID = regexp.MustCompile(`(?m)^Collector \d+ · sub session ([0-9a-f-]{36}) · `)

var collectTool = Tool{Name: "collect", Description: "Send read-only collectors that gather facts for you, one to five at once, each on its own area: they run while you wait, and their findings come back here. Use it when the question needs much reading in several independent areas, such as many work items, history across items, wiki pages or code. First map the area yourself (a folder list, a search), then give each collector a brief of four parts. They only read: read an item again yourself before you change it. Never send the same brief twice; after a failed or empty one, narrow it.",
	Properties: map[string]any{"tasks": map[string]any{"type": "array", "minItems": 1, "maxItems": MaxCollectors, "description": "One brief for each collector",
		"items": map[string]any{"type": "object", "additionalProperties": false, "required": []string{"question", "where", "returns", "stop"},
			"properties": map[string]any{
				"question": text("The question to answer, not an activity: such as Which open items of ATL wait for a review?"),
				"where":    text("Where to look: named projects, work items, folders or files"),
				"returns":  text("What to return: findings with their work item key, or file and line, and what was not checked"),
				"stop":     text("When to stop: such as once every file named is read, or after the first ten matches"),
			}}}},
	Required: []string{"tasks"}, run: collect}

func collect(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Tasks []Brief }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if who.Collect == nil {
		return "", inputError("No collector can be sent from here. Read what you need yourself.")
	}
	if len(input.Tasks) == 0 || len(input.Tasks) > MaxCollectors {
		return "", inputError(fmt.Sprintf("Send 1 to %d collectors at once.", MaxCollectors))
	}
	seen := map[string]bool{}
	for i, brief := range input.Tasks {
		for _, part := range []*string{&brief.Question, &brief.Where, &brief.Returns, &brief.Stop} {
			*part = strings.TrimSpace(*part)
			if *part == "" || utf8.RuneCountInString(*part) > 1000 || strings.ContainsRune(*part, 0) {
				return "", inputError("Write each part of a brief in 1 to 1000 characters: question, where, returns and stop.")
			}
		}
		if seen[brief.Key()] {
			return "", inputError("Two briefs are the same. Give each collector its own area.")
		}
		seen[brief.Key()] = true
		input.Tasks[i] = brief
	}
	found, err := who.Collect.Collect(ctx, input.Tasks)
	if err != nil {
		return "", err
	}
	// Each gets its share of what a result may hold.
	share := maxResult/len(found) - 200
	var out strings.Builder
	for i, one := range found {
		text := one.Text
		if one.Private {
			who.Private.Read(text)
		}
		if len(text) > share {
			text = strings.ToValidUTF8(text[:share], "") + "\n[Shortened. Its notes in the sub session have the rest]"
		}
		fmt.Fprintf(&out, "Collector %d · sub session %s · %s\n\n%s\n\n", i+1, one.Session, line(input.Tasks[i].Question), strings.TrimSpace(text))
	}
	return out.String(), nil
}

// Key tells two briefs apart, whatever their spacing and case.
func (b Brief) Key() string {
	return strings.ToLower(strings.Join(strings.Fields(b.Question+"\x00"+b.Where), " "))
}

// CollectorTask is what a collector is told: what it may do, and its brief.
func CollectorTask(b Brief) string {
	return "You are a collector for Pilot's main model, which waits for your findings. You only read: you change no work, " +
		"remember nothing, set no reminders and start no sub sessions, and you draw no conclusions beyond the facts. Read " +
		"parts of files, their outline first and then the lines you need, not whole files, unless the brief asks for them. " +
		"Save each finding with save_note as soon as you have it.\n\n" +
		"Question: " + b.Question + "\nWhere to look: " + b.Where + "\nWhat to return: " + b.Returns + "\nWhen to stop: " + b.Stop +
		"\n\nAnswer with the facts you found, each with its source (work item key, file and line, page), and say what you did not find or could not check."
}

// ReadOnly reports whether a tool only reads, as a collector's tools must.
func ReadOnly(name string) bool { return slices.Contains(readOnly, name) }
