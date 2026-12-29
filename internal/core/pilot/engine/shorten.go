package engine

import (
	"fmt"
	"slices"
	"strings"

	"kam/internal/contracts/points/inference"
)

// When the lookups of one answer fill their share of the model's window, the older results are replaced, in what is
// sent to the model only, by a short record. The calls stay, so the model still sees what it read; the saved chat
// keeps every result whole.

// shortenedMark starts the record that takes the place of a result.
const shortenedMark = "[Shortened to save room"

// shortest is the size of a result below which shortening it frees nothing worth the loss.
const shortest = 400

// Shorten replaces the results of lookups in every message but the last keep with a short record, and drops the files
// and images they showed. It returns the messages and about how many bytes it freed.
func Shorten(history []Message, keep int) ([]Message, int) {
	out := slices.Clone(history)
	freed := 0
	for i := range max(0, len(out)-keep) {
		if out[i].Role != "user" {
			continue
		}
		blocks, err := inference.Unpack(out[i].Content)
		if err != nil {
			continue
		}
		changed := false
		for j, block := range blocks {
			if block.Kind != inference.KindResult || strings.HasPrefix(block.Text, shortenedMark) || len(block.Text) < shortest && len(block.Attached) == 0 {
				continue
			}
			record := fmt.Sprintf("%s: %d characters were read here. Your notes keep what you found; look it up again when you need it.]", shortenedMark, len(block.Text))
			freed += len(block.Text) - len(record) + 15_000*len(block.Attached)
			blocks[j].Text, blocks[j].Attached = record, nil
			changed = true
		}
		if changed {
			out[i] = Message{Role: out[i].Role, Content: pack(blocks...)}
		}
	}
	return out, freed
}

// Shortened is the message with the newest results, telling the model that older ones were shortened, with the
// session's notes.
func Shortened(results Message, notes []string) Message {
	text := "To save room, the older lookup results of this answer were shortened; their calls still show what you read. Save each finding you need with save_note before the next results go."
	if len(notes) > 0 {
		text += "\n\nYour working notes in this session:\n" + NoteList(notes)
	}
	return withText(results, text)
}

// Size is about how many bytes of lookup results a message holds that were not shortened.
func Size(message Message) int {
	blocks, err := inference.Unpack(message.Content)
	if err != nil {
		return 0
	}
	sum := 0
	for _, block := range blocks {
		if block.Kind == inference.KindResult && !strings.HasPrefix(block.Text, shortenedMark) {
			sum += len(block.Text) + 15_000*len(block.Attached)
		}
	}
	return sum
}
