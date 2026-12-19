package items

import "testing"

func TestValidEmoji(t *testing.T) {
	for _, emoji := range append([]string{"1️⃣", "👍🏽", "🏳️‍🌈", ":partyparrot:", ":+1:"}, QuickReactions...) {
		if !ValidEmoji(emoji) {
			t.Errorf("%q is an emoji", emoji)
		}
	}
	for _, text := range []string{"", "a", "hi 👍", "👍 ", "12", ":Big Name:", "<b>", "©"} {
		if ValidEmoji(text) {
			t.Errorf("%q is not an emoji", text)
		}
	}
}
