package notification

import "slices"

// Capability is something a channel can do with what it sends. A channel declares the ones it has in Can, and does
// each in its own way; core asks only for what a channel declares, and tells the person when it can't, instead of
// leaving the channel to guess.
type Capability string

const (
	// Notes: it sends a person a note of their own, such as a reminder. It has SendNote.
	Notes Capability = "notes"
	// Place: it posts a note in the place it was asked in, such as a chat channel. It has PlaceName.
	Place Capability = "place"
	// Thread: in that place, it posts into the conversation it was asked in.
	Thread Capability = "thread"
	// Mention: its post in a place mentions other people by name.
	Mention Capability = "mention"
	// OnlyMe: it shows a note in a place to the person alone, while others there don't see it.
	OnlyMe Capability = "only_me"
	// OnlyMeKept: what it shows to the person alone stays; without it, it is gone when the app reloads.
	OnlyMeKept Capability = "only_me_kept"
	// Actions: its messages carry buttons, such as Snooze.
	Actions Capability = "actions"
	// Update: it changes a message it already sent.
	Update Capability = "update"
	// RichText: it shows Markdown as formatted text.
	RichText Capability = "rich_text"
)

// Capabilities are all the capabilities, in the order they are shown.
var Capabilities = []Capability{Notes, Place, Thread, Mention, OnlyMe, OnlyMeKept, Actions, Update, RichText}

// Has says whether the channel declares the capability.
func (c Channel) Has(capability Capability) bool { return slices.Contains(c.Can, capability) }

// Missing is the first of these the channel lacks, or "" when it has them all.
func (c Channel) Missing(wanted ...Capability) Capability {
	for _, one := range wanted {
		if !c.Has(one) {
			return one
		}
	}
	return ""
}

// Problem says what is wrong with what a channel declares, or "" when nothing is: each capability that needs a
// function has it, and each that only makes sense with another has that one too.
func (c Channel) Problem() string {
	switch {
	case c.Has(Notes) != (c.SendNote != nil):
		return "notes goes with SendNote"
	case c.Has(Place) != (c.PlaceName != nil):
		return "place goes with PlaceName"
	case !c.Has(Place) && (c.Has(Thread) || c.Has(Mention) || c.Has(OnlyMe)):
		return "thread, mention and only_me need place"
	case c.Has(OnlyMeKept) && !c.Has(OnlyMe):
		return "only_me_kept needs only_me"
	}
	for _, one := range c.Can {
		if !slices.Contains(Capabilities, one) {
			return "there is no capability " + string(one)
		}
	}
	return ""
}
