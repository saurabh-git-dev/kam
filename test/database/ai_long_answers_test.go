package database

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"
)

// testLongAnswers covers answers that reach the most tokens one reply may use.
func testLongAnswers(t *testing.T, s suggestionTest, reply func(...string), sent func() []string) {
	ask := func(t *testing.T, chat, body string) (said, logged string) {
		t.Helper()
		var lines bytes.Buffer
		log.SetOutput(&lines)
		defer log.SetOutput(os.Stderr)
		return s.call("member", "POST", chat+"/messages", body, 200), lines.String()
	}

	t.Run("why it ended early is logged, without its text", func(t *testing.T) {
		chat := s.start("member", `{}`)
		reply(scripted("refusal", block{"text", "Private words", ""}))
		_, logged := ask(t, chat, `{"text":"Try this"}`)
		s.check(logged, true, `(chat, declined)`, `stop reason "refusal"`, "claude-opus-5-5", "1000 input and 100 output tokens")
		s.check(logged, false, "Private words", "Try this")

		reply(strings.Split(scripted("end_turn", block{"text", "Private words", ""}), "event: message_delta")[0])
		_, logged = ask(t, chat, `{"retry":true}`)
		s.check(logged, true, `(chat, connection failed)`, `stop reason ""`)
		s.check(logged, false, "Private words")
	})
}
