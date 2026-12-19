package items

import "regexp"

// A comment that mentions Pilot asks it, and Pilot answers there.
var pilotMention = regexp.MustCompile(`\[@[^\]\n]+\]\(person:00000000-0000-4000-8000-000000000001\)`)

// MentionsPilot tells whether a comment is a question to Pilot.
func MentionsPilot(text string) bool { return pilotMention.MatchString(text) }
