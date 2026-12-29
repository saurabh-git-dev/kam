package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"kam/internal/contracts/points/inference"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
)

// A person's sessions can read each other when they ask about one: search first, then read around a hit. What an
// answer read is kept in its session as a reference message, so that a later question reads only what came after.

// sessionPart is how much of a session one read gives, in characters.
const sessionPart = 20_000

var sessionTools = []Tool{
	{Name: "search_sessions", Description: "Search the person's other conversations with you by words, the nearest places first. Use it when they point back at something that neither this conversation nor the context holds, before you ask them which thing they mean. Gives short passages with the session ID.",
		Properties: map[string]any{"query": text("Words to look for")}, Required: []string{"query"}, run: searchSessions},
	{Name: "read_session", Description: "Read one of the person's other conversations with you, from search_sessions. A long one comes in parts. A session you read before in this conversation gives only what was said there since.",
		Properties: map[string]any{"session": text("The session ID from search_sessions"), "part": map[string]any{"type": "integer", "description": "Which part to read. Defaults to 1"}},
		Required:   []string{"session"}, run: readSession},
}

// TextOf is what a message of Pilot says, without its lookups, for the person's sessions to be searched.
func TextOf(message Message) string {
	blocks, err := inference.Unpack(message.Content)
	if err != nil {
		return ""
	}
	var said []string
	for _, block := range blocks {
		if block.Kind == inference.KindText && strings.TrimSpace(block.Text) != "" {
			said = append(said, block.Text)
		}
	}
	return strings.Join(said, "\n\n")
}

// nonNilKeys is a list the query reads as an array, empty rather than null.
func nonNilKeys(keys []string) []string {
	if keys == nil {
		return []string{}
	}
	return keys
}

// sessionsClosed refuses where others read the answer: a person's sessions are private.
func sessionsClosed(who Caller) error {
	if who.Shared || who.Refer == nil || !who.Reach.All && who.Reach.Surface == "" {
		return inputError("The person's other conversations are private, so they are not read here.")
	}
	return nil
}

func searchSessions(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Query string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := sessionsClosed(who); err != nil {
		return "", err
	}
	query := strings.TrimSpace(input.Query)
	if query == "" || utf8.RuneCountInString(query) > 200 || strings.ContainsRune(query, 0) {
		return "", inputError("Use between 1 and 200 characters.")
	}
	rows, err := t.Queries.SearchSessions(ctx, queries.SearchSessionsParams{Actor: who.Person, Current: who.Session, Query: query,
		Surfaces: who.Reach.Surfaces(), Near: nonNilKeys(who.Reach.Near), Surface: who.Reach.Surface})
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "Nothing matches in the person's other conversations.", nil
	}
	var out strings.Builder
	for _, row := range rows {
		if row.Private {
			who.Private.Read(row.Text)
		}
		said := map[string]string{"user": "The person", "assistant": "You"}[row.Role]
		fmt.Fprintf(&out, "Session %s · %s · %s · %s: “%s”\n", row.SessionID, line(row.Title), row.Surface, row.CreatedAt.Time.Format("2006-01-02"), said+": "+line(row.Text))
	}
	return out.String(), nil
}

func readSession(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		Session string
		Part    int
	}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := sessionsClosed(who); err != nil {
		return "", err
	}
	session, err := uuid.Parse(input.Session)
	if err != nil || session == who.Session {
		return "", ErrNotFound
	}
	about, err := t.Queries.Session(ctx, queries.SessionParams{ID: session, Actor: who.Person})
	if err != nil || about.Locked || !who.Reach.reaches(about.Surface) {
		return "", ErrNotFound
	}
	after, err := t.Queries.ReadUntil(ctx, queries.ReadUntilParams{SessionID: who.Session, Refers: session})
	if err != nil {
		return "", err
	}
	rows, err := t.Queries.SessionPassages(ctx, queries.SessionPassagesParams{SessionID: session, Actor: who.Person, After: after, Surfaces: who.Reach.Surfaces()})
	if err != nil {
		return "", err
	}
	if len(rows) == 0 && after > 0 {
		return "Nothing was said there since you read it in this conversation.", nil
	}
	var parts []string
	var ends []int64
	var private [][]string
	var part strings.Builder
	var hidden []string
	for i, row := range rows {
		if row.Private {
			hidden = append(hidden, row.Text)
		}
		said := map[string]string{"user": "The person", "assistant": "You"}[row.Role]
		fmt.Fprintf(&part, "%s · %s: %s\n\n", row.CreatedAt.Time.Format("2006-01-02 15:04"), said, whole(row.Text))
		if part.Len() >= sessionPart || i == len(rows)-1 {
			parts, ends, private = append(parts, part.String()), append(ends, row.ID), append(private, hidden)
			part.Reset()
			hidden = nil
		}
	}
	if len(parts) == 0 {
		return "Nothing was said there yet.", nil
	}
	n := max(input.Part, 1)
	if n > len(parts) {
		return "", inputError(fmt.Sprintf("This session has %d parts.", len(parts)))
	}
	text := parts[n-1]
	for _, one := range private[n-1] {
		who.Private.Read(one)
	}
	if err := who.Refer(ctx, session, ends[n-1], text); err != nil {
		return "", err
	}
	head := fmt.Sprintf("Session “%s”, part %d of %d", line(about.Title), n, len(parts))
	if after > 0 {
		head += ", from where you read it before"
	}
	return head + ":\n\n" + text, nil
}
