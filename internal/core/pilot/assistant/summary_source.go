package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/core/items"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	// A summary of more than MaxRead characters is written in parts of about this many, and of at most this many parts.
	partSize = 60_000
	maxParts = 10
)

// ItemSource is what an item's summary is written from: its fields, its whole description and every comment, using
// only what every reader of the project can see.
type ItemSource struct {
	about   string
	threads []thread
}

// thread is a comment with its replies. It is never split.
type thread struct {
	started time.Time
	text    string
	size    int
}

// Parts is a source that is too long for one call. Each but the last becomes notes, and the last is read as it is.
type Parts struct {
	about string
	parts []string
	since string
}

func (t Tools) ItemSource(ctx context.Context, who Caller, project string, id uuid.UUID) (ItemSource, error) {
	_, about, err := t.aboutItem(ctx, who, project, queries.AIItemParams{ItemID: pgtype.UUID{Bytes: id, Valid: true}}, true)
	if err != nil {
		return ItemSource{}, err
	}
	history, err := items.ItemHistory(ctx, t.DB, items.ItemHistoryParams{Key: project, ItemID: id, Actor: who.Person})
	if err != nil {
		return ItemSource{}, err
	}
	return ItemSource{about: about, threads: threadsOf(history)}, nil
}

// threadsOf puts the replies under the comment that started their thread, the oldest thread first.
func threadsOf(history []items.ItemHistoryRow) []thread {
	var threads []thread
	at := map[int64]int{}
	for _, one := range history {
		if one.Field != "comment" {
			continue
		}
		root, indent := one.ID, ""
		if one.ReplyTo != nil {
			root, indent = *one.ReplyTo, "  Reply, "
		}
		i, ok := at[root]
		if !ok {
			i = len(threads)
			at[root] = i
			threads = append(threads, thread{started: one.At.Time.UTC()})
		}
		text := fmt.Sprintf("%s%s %s: %s\n", indent, one.At.Time.UTC().Format("2006-01-02 15:04"), line(one.Name), whole(one.NewValue))
		threads[i].text += text
		threads[i].size += utf8.RuneCountInString(text)
	}
	return threads
}

const commentsTitle = "\nComments, oldest first:\n"

func (s ItemSource) Text() string {
	if len(s.threads) == 0 {
		return s.about
	}
	return s.about + commentsTitle + join(s.threads)
}

func join(threads []thread) string {
	var out strings.Builder
	for _, one := range threads {
		out.WriteString(one.text)
	}
	return out.String()
}

// Short reports whether one call can read all of it.
func (s ItemSource) Short() bool { return utf8.RuneCountInString(s.Text()) <= MaxRead }

// Split cuts the comments by time, from the newest back, so that the newest part is a full one. What is older than
// the most parts is left out.
func (s ItemSource) Split() Parts {
	split := Parts{about: s.about}
	end := len(s.threads)
	for end > 0 && len(split.parts) < maxParts {
		from, size := end-1, s.threads[end-1].size
		for from > 0 && size+s.threads[from-1].size <= partSize {
			from--
			size += s.threads[from].size
		}
		split.parts = append([]string{join(s.threads[from:end])}, split.parts...)
		end = from
	}
	if end > 0 {
		split.since = s.threads[end].started.Format(time.DateOnly)
	}
	return split
}

// Older are the parts to take notes of, oldest first.
func (p Parts) Older() []string { return p.parts[:max(0, len(p.parts)-1)] }

// Since is the day of the oldest comment that is read, or empty when all are.
func (p Parts) Since() string { return p.since }

const notesRules = summaryRules + `

This is one part of a long discussion on one work item, oldest comments first. Take notes for a colleague who writes the summary from your notes and does not see these comments. Only what matters for where the work stands and how it got there: leave out greetings, status chatter and what was settled later in this same part.
- decided: decisions made and why.
- open: questions and problems that are not settled at the end of this part.
- promised: who said they would do what.
Give each one sentence or two, the date of the comment it comes from as YYYY-MM-DD, and in who the name of the person, or an empty string. Use an empty list when there is nothing.`

const partsRules = itemRules + `

The discussion was too long to read at once. The older comments are given as notes in order of time, and the newest comments in full. When notes or comments disagree, the later one replaces the earlier one. A question or promise in older notes may be settled later: name it only when nothing later settles it.`

var (
	dated       = listOf(object(map[string]any{"text": plain, "who": plain, "date": plain}))
	notesSchema = object(map[string]any{"decided": dated, "open": dated, "promised": dated})
)

// Notes are what one call kept of a part of a discussion.
type Notes struct {
	Decided  []datedPoint `json:"decided"`
	Open     []datedPoint `json:"open"`
	Promised []datedPoint `json:"promised"`
}

type datedPoint struct {
	Text string `json:"text"`
	Who  string `json:"who"`
	Date string `json:"date"`
}

func ParseNotes(text string) (notes Notes, err error) {
	err = json.Unmarshal([]byte(text), &notes)
	return notes, err
}

func (n Notes) text() string {
	var out strings.Builder
	for _, kind := range []struct {
		label  string
		points []datedPoint
	}{{"Decided", n.Decided}, {"Open", n.Open}, {"Promised", n.Promised}} {
		for _, point := range kind.points {
			fmt.Fprintf(&out, "%s, %s", kind.label, line(point.Date))
			if point.Who != "" {
				out.WriteString(", " + line(point.Who))
			}
			out.WriteString(": " + strings.Join(strings.Fields(point.Text), " ") + "\n")
		}
	}
	return out.String()
}

// NotesOn asks for the notes on one of the older parts.
func (p Parts) NotesOn(older int, own string, today time.Time) Request {
	title, _, _ := strings.Cut(p.about, "\n")
	return summary(instructed(notesRules, own), notesSchema,
		fmt.Sprintf("%s\nPart %d of %d\n%s%s", title, older+1, len(p.parts), commentsTitle, p.parts[older]), today)
}

// Summary asks for the summary, from the notes on the older parts and the newest part.
func (p Parts) Summary(notes []Notes, own string, today time.Time) Request {
	var out strings.Builder
	out.WriteString(p.about)
	if p.since != "" {
		out.WriteString("\nThreads that started before " + p.since + " were too many to read and are left out.\n")
	}
	for i, one := range notes {
		fmt.Fprintf(&out, "\nNotes on part %d of %d of the comments:\n%s", i+1, len(p.parts), one.text())
	}
	if len(p.parts) > 0 {
		out.WriteString("\nThe newest comments, oldest first:\n" + p.parts[len(p.parts)-1])
	}
	return summary(instructed(partsRules, own), itemSchema, out.String(), today)
}
