package trello

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"kam/internal/contracts/points/importer"
)

type board struct {
	Name       string
	Lists      []list
	Cards      []card
	Members    []member
	Checklists []checklist
	Actions    []action
}

type list struct {
	ID, Name string
	Closed   bool
}

type card struct {
	ID, ShortLink, ShortURL, Name, Desc, IDList string
	Closed, DueComplete                         bool
	Due, Start                                  string
	IDMembers                                   []string
	Labels                                      []label
}

type label struct{ Name, Color string }

type member struct{ ID, FullName, Username string }

type checklist struct {
	IDCard, Name string
	Pos          float64
	CheckItems   []checkItem
}

type checkItem struct {
	Name, State string
	Pos         float64
}

type action struct {
	ID, Type, Date, IDMemberCreator string
	Data                            struct {
		Text string
		Card struct{ ID string }
	}
	MemberCreator member
}

// mostActions is how many actions Trello puts in an export, the newest ones.
const mostActions = 1000

type trelloSource struct {
	data    []byte
	options importer.Options
}

// NewTrello reads a board's JSON export. Its lists become the statuses and its checklists a list in the description.
func NewTrello(data []byte, o importer.Options) importer.Source {
	return &trelloSource{data: data, options: o}
}

func (s *trelloSource) Name() string { return Kind }

func (s *trelloSource) Fetch(ctx context.Context, found func(int)) (importer.Batch, error) {
	var from board
	if err := json.Unmarshal(s.data, &from); err != nil {
		return importer.Batch{}, errors.New("The file could not be read as a Trello export.")
	}
	lists, people := map[string]list{}, map[string]importer.Person{}
	for _, one := range from.Lists {
		lists[one.ID] = one
	}
	for _, one := range from.Members {
		people[one.ID] = person(one)
	}
	checklists, comments := tasks(from.Checklists), map[string][]importer.Comment{}
	// Short links are unique in all of Trello, so a card keeps its key when it moves to another board.
	batch := importer.Batch{Site: "trello.com", Label: strings.TrimSpace("Trello " + from.Name)}
	if !s.options.NoComments {
		comments = commentsByCard(from.Actions, people)
		if len(from.Actions) >= mostActions {
			batch.Skipped = append(batch.Skipped, importer.Skip{Key: "Comments", Reason: "Trello exports only the newest 1,000 actions of a board, so older comments may be missing"})
		}
	}
	for _, one := range from.Cards {
		if err := ctx.Err(); err != nil {
			return importer.Batch{}, err
		}
		in := lists[one.IDList]
		if (one.Closed || in.Closed) && !s.options.Archived {
			continue
		}
		item := importer.Item{
			Key: cmp.Or(one.ShortLink, one.ID), URL: one.ShortURL, Title: one.Name, Description: describe(one.Desc, checklists[one.ID]),
			Status: importer.Status{Name: cmp.Or(strings.TrimSpace(in.Name), "(no list)"), Kind: importer.GuessKind(in.Name)}, Priority: "none",
			StartDate: day(one.Start), DueDate: day(one.Due), CreatedAt: createdAt(one.ID), Comments: comments[one.ID],
		}
		// A card marked complete can stay in its list, which alone would make it open work.
		if one.DueComplete && item.Open() {
			item.Status = importer.Status{Name: item.Status.Name + " (completed)", Kind: "completed"}
		}
		if s.options.OnlyOpen && !item.Open() {
			continue
		}
		for _, l := range one.Labels {
			if name := labelName(l); name != "" {
				item.Labels = append(item.Labels, name)
			}
		}
		for _, id := range one.IDMembers {
			if who, ok := people[id]; ok {
				item.Assignees = append(item.Assignees, who)
			}
		}
		batch.Items = append(batch.Items, item)
	}
	found(len(batch.Items))
	return batch, nil
}

func person(m member) importer.Person {
	return importer.Person{Name: cmp.Or(strings.TrimSpace(m.FullName), m.Username)}
}

// labelName is the label's name, or its colour for one without a name, such as "Light green" for green_light.
func labelName(l label) string {
	if name := strings.TrimSpace(l.Name); name != "" {
		return name
	}
	color, shade, _ := strings.Cut(l.Color, "_")
	name := strings.TrimSpace(shade + " " + color)
	if name == "" {
		return ""
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

func day(at string) string {
	if t, err := time.Parse(time.RFC3339, at); err == nil {
		return t.Format(time.DateOnly)
	}
	return ""
}

// createdAt reads the time that a Trello ID starts with, as eight hexadecimal digits of seconds.
func createdAt(id string) time.Time {
	if len(id) != 24 {
		return time.Time{}
	}
	seconds, err := strconv.ParseInt(id[:8], 16, 64)
	if err != nil {
		return time.Time{}
	}
	return time.Unix(seconds, 0).UTC()
}

// tasks writes the checklists of each card as task lists in Markdown.
func tasks(all []checklist) map[string]string {
	slices.SortStableFunc(all, func(a, b checklist) int { return cmp.Compare(a.Pos, b.Pos) })
	written := map[string]string{}
	for _, one := range all {
		if len(one.CheckItems) == 0 {
			continue
		}
		slices.SortStableFunc(one.CheckItems, func(a, b checkItem) int { return cmp.Compare(a.Pos, b.Pos) })
		var out strings.Builder
		out.WriteString("### " + cmp.Or(strings.Join(strings.Fields(one.Name), " "), "Checklist") + "\n\n")
		for _, item := range one.CheckItems {
			mark := " "
			if item.State == "complete" {
				mark = "x"
			}
			out.WriteString("- [" + mark + "] " + strings.Join(strings.Fields(item.Name), " ") + "\n")
		}
		written[one.IDCard] = describe(written[one.IDCard], out.String())
	}
	return written
}

// describe puts text below a description, with an empty line between them.
func describe(description, below string) string {
	return strings.TrimSpace(strings.TrimSpace(description) + "\n\n" + strings.TrimSpace(below))
}

func commentsByCard(actions []action, people map[string]importer.Person) map[string][]importer.Comment {
	comments := map[string][]importer.Comment{}
	for _, one := range actions {
		if one.Type != "commentCard" {
			continue
		}
		author, ok := people[one.IDMemberCreator]
		if !ok {
			author = person(one.MemberCreator)
		}
		at, _ := time.Parse(time.RFC3339, one.Date)
		comments[one.Data.Card.ID] = append(comments[one.Data.Card.ID], importer.Comment{ID: one.ID, Author: author, At: at, Body: one.Data.Text})
	}
	for _, list := range comments {
		slices.SortStableFunc(list, func(a, b importer.Comment) int { return a.At.Compare(b.At) })
	}
	return comments
}
