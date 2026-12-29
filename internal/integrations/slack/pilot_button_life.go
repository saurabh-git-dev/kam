package slack

import (
	"time"

	"kam/internal/contracts/kit/icon"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"
)

// A button works for a while after its message is sent, and then does nothing: pressed, its message is redrawn
// without buttons where Slack lets it be. A button's value carries when it stops, which Slack signs with the press.

// answerLife is how long the buttons under an answer only the person sees work: Slack replaces such a message for 30
// minutes after a press, and not after.
const answerLife = 30 * time.Minute

// lasts is when a button made now stops working.
func lasts(now time.Time, life time.Duration) int64 { return now.Add(life).Unix() }

// expired says whether a button that stops at until no longer works. Buttons made before they stopped have none.
func expired(until int64, now time.Time) bool { return until != 0 && now.Unix() > until }

// withoutButtons is the pressed message as it was, without its buttons and with a line under it, to replace it. A
// message only the person sees comes without its blocks, and becomes the line alone.
func withoutButtons(payload InteractionPayload, line string) support.H {
	if payload.Container.Ephemeral || len(payload.Message.Blocks) == 0 {
		return support.H{"replace_original": true, "text": line}
	}
	blocks := []support.H{}
	for _, block := range payload.Message.Blocks {
		if block["type"] != "actions" {
			blocks = append(blocks, block)
		}
	}
	return support.H{"replace_original": true, "text": line, "blocks": append(blocks, kit.Note(line))}
}

// expiredButtons is what a press of a button that no longer works replaces its message with.
func expiredButtons(payload InteractionPayload) support.H {
	return withoutButtons(payload, icon.Problem.Mark("These buttons have expired."))
}
