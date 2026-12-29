package assistant

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Exchange is one question the person asked Pilot near the place of a new one, and what Pilot said.
type Exchange struct {
	At          time.Time
	Asked, Said string
	Changed     []string // The work items it changed, by key.
	// Subs are the sub sessions it started: ID, state and title.
	Subs []string
}

// The lengths an exchange is cut to, in characters.
const (
	nearbyAsked = 400
	nearbySaid  = 700
)

var nearbyTag = regexp.MustCompile(`(?i)<(/?nearby>)`)

// Nearby is what the person said to Pilot near this place a moment ago, as the model reads it: nearest first.
func Nearby(exchanges []Exchange, now time.Time) string {
	if len(exchanges) == 0 {
		return ""
	}
	var out strings.Builder
	out.WriteString("<nearby>\n")
	for _, one := range exchanges {
		fmt.Fprintf(&out, "- %s. The person: “%s”", ago(now.Sub(one.At)), nearbyLine(one.Asked, nearbyAsked))
		if said := nearbyLine(one.Said, nearbySaid); said != "" {
			out.WriteString(" You: “" + said + "”")
		}
		if len(one.Changed) > 0 {
			out.WriteString(" Changed: " + strings.Join(one.Changed, ", ") + ".")
		}
		if len(one.Subs) > 0 {
			out.WriteString(" Sub sessions it started (ID · state · task): " + nearbyLine(strings.Join(one.Subs, "; "), nearbySaid) + ".")
		}
		out.WriteByte('\n')
	}
	out.WriteString("</nearby>\n")
	return out.String()
}

func nearbyLine(text string, limit int) string {
	return nearbyTag.ReplaceAllString(strings.Join(strings.Fields(clean(text, limit)), " "), "&lt;$1")
}

// ago says how long ago something was, roughly.
func ago(d time.Duration) string {
	switch {
	case d < 2*time.Minute:
		return "A moment ago"
	case d < time.Hour:
		return fmt.Sprintf("%d minutes ago", int(d.Minutes()))
	case d < 2*time.Hour:
		return "An hour ago"
	default:
		return fmt.Sprintf("%d hours ago", int(d.Hours()))
	}
}
