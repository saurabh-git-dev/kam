package assistant

import (
	"strings"
	"unicode"
)

// Privately keeps what an answer read that was said in a private place, such as a direct message, so that the answer
// is shown to the asker alone and what it posts for everyone does not carry it. Asked is what the person wrote in the
// request, which is theirs to post.
type Privately struct {
	Asked string
	read  []string
}

// Read hears of a private passage the answer read.
func (p *Privately) Read(text string) {
	if p != nil && strings.TrimSpace(text) != "" {
		p.read = append(p.read, text)
	}
}

// Used says the answer read a private passage.
func (p *Privately) Used() bool { return p != nil && len(p.read) > 0 }

// privateRun is how many words in a row count as text taken from a passage.
const privateRun = 4

// Carries says whether a text repeats words of a private passage, a run of them, that the person did not write in
// the request.
func (p *Privately) Carries(text string) bool {
	if !p.Used() {
		return false
	}
	private := runs(strings.Join(p.read, "\n"))
	theirs := runs(p.Asked)
	for run := range runs(text) {
		if private[run] && !theirs[run] {
			return true
		}
	}
	return false
}

// runs are the runs of words of a text, in lower case and without punctuation.
func runs(text string) map[string]bool {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	out := map[string]bool{}
	for i := 0; i+privateRun <= len(words); i++ {
		out[strings.Join(words[i:i+privateRun], " ")] = true
	}
	return out
}
