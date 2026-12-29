package engine

import (
	"encoding/json"
	"fmt"
	"kam/internal/contracts/points/inference"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// CompactSystem asks for a summary that can stand for the conversation so far.
const CompactSystem = "You summarise a conversation between a person and Pilot, the assistant of a team's knowledge " +
	"base, so that it can go on from the summary alone. Keep what was asked and decided, the facts, names, keys of work " +
	"items, numbers and open questions, and what the person is working towards. Leave out greetings and repetition. " +
	"Write it as plain notes, in the language of the conversation."

const summaryIntro = "The conversation so far was summarised to leave room. Go on from this summary:"

// Summary is the saved form of a summary message.
func Summary(text string) json.RawMessage { return pack(inference.TextBlock(text)) }

// FromSummary is what a model reads in place of the messages a summary stands for: the summary, and that it was read.
func FromSummary(content json.RawMessage) []Message {
	return []Message{
		{Role: "user", Content: pack(inference.TextBlock(summaryIntro), inference.TextBlock(summaryText(content)))},
		{Role: "assistant", Content: pack(inference.TextBlock("Understood."))},
	}
}

func summaryText(content json.RawMessage) string {
	// A row that can't be read is an empty summary rather than a chat that fails.
	blocks, _ := inference.Unpack(content)
	var texts []string
	for _, b := range blocks {
		if b.Kind == inference.KindText {
			texts = append(texts, b.Text)
		}
	}
	return strings.Join(texts, "\n\n")
}

// Transcript is the conversation as a model reads it to summarise it: what each side wrote, without the lookups, the
// added context and the thinking.
func Transcript(history []Message) string {
	var out strings.Builder
	for _, message := range history {
		parts, err := inference.Unpack(message.Content)
		if err != nil {
			continue
		}
		var text string
		switch {
		case message.Role == "user" && len(parts) >= 2 && parts[0].Text == summaryIntro:
			text = "Summary of what came before:\n" + parts[1].Text
		case message.Role == "user" && len(parts) >= 2 && parts[0].Kind == inference.KindText && parts[1].Kind == inference.KindText:
			text = "Person: " + parts[1].Text
		case message.Role == "assistant":
			var said []string
			for _, p := range parts {
				if p.Kind == inference.KindText && strings.TrimSpace(p.Text) != "" {
					said = append(said, p.Text)
				}
			}
			if len(said) > 0 && strings.Join(said, "") != "Understood." {
				text = "Pilot: " + strings.Join(said, "")
			}
		}
		if text != "" {
			out.WriteString(text + "\n\n")
		}
	}
	return strings.TrimSpace(out.String())
}

// Chunks cuts a transcript into parts of at most size bytes, between its messages where it can, so that a model with
// a small window can summarise a long chat one part at a time. A size of 0 or less keeps it whole.
func Chunks(transcript string, size int) []string {
	if size <= 0 || len(transcript) <= size {
		return []string{transcript}
	}
	var parts []string
	var current strings.Builder
	flush := func() {
		if current.Len() > 0 {
			parts = append(parts, strings.TrimSpace(current.String()))
			current.Reset()
		}
	}
	for _, message := range strings.Split(transcript, "\n\n") {
		if current.Len() > 0 && current.Len()+len(message)+2 > size {
			flush()
		}
		// A message longer than a part is cut, at a character's start.
		for len(message) > size {
			cut := size
			for cut > 0 && !utf8.RuneStart(message[cut]) {
				cut--
			}
			parts = append(parts, message[:cut])
			message = message[cut:]
		}
		current.WriteString(message + "\n\n")
	}
	flush()
	return parts
}

// SoFar is what a model summarises after the first part of a long chat: its summary until now, then the next part.
func SoFar(summary, part string) string {
	return "Summary of what came before:\n" + summary + "\n\n" + part
}

// carried is how much of the end of a full conversation a new one takes along, in characters.
const carried = 6000

// CarriedOver is what a conversation that goes on in a new session reads of the old one: the end of what was said,
// and the notes kept there.
func CarriedOver(from uuid.UUID, transcript string, notes []string) string {
	if runes := []rune(transcript); len(runes) > carried {
		transcript = "…" + string(runes[len(runes)-carried:])
	}
	out := fmt.Sprintf("This conversation goes on from session %s at this place, which had grown too long. What was said there, at its end:\n\n%s", from, strings.TrimSpace(transcript))
	if len(notes) > 0 {
		out += "\n\nThe working notes kept there:\n" + NoteList(notes)
	}
	return out
}
