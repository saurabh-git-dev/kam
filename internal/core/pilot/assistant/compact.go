package assistant

import (
	"encoding/json"
	"strings"
)

// CompactSystem asks for a summary that can stand for the conversation so far.
const CompactSystem = "You summarise a conversation between a person and Pilot, the assistant of a team's knowledge " +
	"base, so that it can go on from the summary alone. Keep what was asked and decided, the facts, names, keys of work " +
	"items, numbers and open questions, and what the person is working towards. Leave out greetings and repetition. " +
	"Write it as plain notes, in the language of the conversation."

const summaryIntro = "The conversation so far was summarised to leave room. Go on from this summary:"

// Summary is the saved form of a summary message.
func Summary(text string) json.RawMessage { return pack(part{Type: "text", Text: text}) }

// FromSummary is what a model reads in place of the messages a summary stands for: the summary, and that it was read.
func FromSummary(content json.RawMessage) []Message {
	return []Message{
		{Role: "user", Content: pack(part{Type: "text", Text: summaryIntro}, part{Type: "text", Text: summaryText(content)})},
		{Role: "assistant", Content: pack(part{Type: "text", Text: "Understood."})},
	}
}

func summaryText(content json.RawMessage) string {
	var parts []struct{ Type, Text string }
	_ = json.Unmarshal(content, &parts)
	texts := make([]string, 0, len(parts))
	for _, p := range parts {
		if p.Type == "text" {
			texts = append(texts, p.Text)
		}
	}
	return strings.Join(texts, "\n\n")
}

// Transcript is the conversation as a model reads it to summarise it: what each side wrote, without the lookups, the
// added context and the thinking.
func Transcript(history []Message) string {
	var out strings.Builder
	for _, message := range history {
		var parts []struct{ Type, Text string }
		if json.Unmarshal(message.Content, &parts) != nil {
			continue
		}
		var text string
		switch {
		case message.Role == "user" && len(parts) >= 2 && parts[0].Text == summaryIntro:
			text = "Summary of what came before:\n" + parts[1].Text
		case message.Role == "user" && len(parts) >= 2 && parts[0].Type == "text" && parts[1].Type == "text":
			text = "Person: " + parts[1].Text
		case message.Role == "assistant":
			var said []string
			for _, p := range parts {
				if p.Type == "text" && strings.TrimSpace(p.Text) != "" {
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
