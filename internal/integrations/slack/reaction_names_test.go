package slack

import "testing"

func TestSlackEmojiNames(t *testing.T) {
	for name, want := range map[string]string{"+1": "👍", "thumbsup": "👍", "+1::skin-tone-3": "👍", "heart": "❤️", "eyes": "👀", "partyparrot": ":partyparrot:"} {
		if got := emojiFromSlack(name); got != want {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
	for emoji, want := range map[string]string{"👍": "+1", "❤️": "heart", "❤": "heart", "🚀": "rocket", ":partyparrot:": "partyparrot"} {
		if got, ok := slackName(emoji); !ok || got != want {
			t.Errorf("%s: got %s %t, want %s", emoji, got, ok, want)
		}
	}
	for _, emoji := range []string{"🦩", "::", ":"} {
		if name, ok := slackName(emoji); ok {
			t.Errorf("%s has no Slack name, got %s", emoji, name)
		}
	}
}
