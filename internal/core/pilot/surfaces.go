package pilot

import asked "kam/internal/contracts/assistant"

// Core's own surfaces: the places in kam where people talk with Pilot. A web chat that starts with a search for a cause
// or a plan is a web chat too. A provider declares any other.
// WebChats are the surfaces of Pilot Chat; every other surface's sessions are listed in Pilot Sessions.
var WebChats = []string{ChatCategory, "cause", "plan"}

func init() {
	web := asked.Shows{Buttons: true, Update: true, Private: true, Markup: "markdown", Workings: true}
	for _, kind := range WebChats {
		asked.Surfaces.Implement(kind, asked.Surface{Label: "Pilot Chat", Shows: web, SearchesAll: true})
	}
	asked.Surfaces.Implement(CommentCategory, asked.Surface{Label: "Comments", Shows: web})
	asked.Surfaces.Implement("summary", asked.Surface{Label: "Summaries", Shows: asked.Shows{Markup: "markdown"}})
	asked.Surfaces.Implement(SubCategory, asked.Surface{Label: "Sub sessions", Shows: asked.Shows{Markup: "markdown"}})
	asked.Surfaces.Implement(ReminderCategory, asked.Surface{Label: "Reminders", Shows: asked.Shows{Markup: "markdown"}})
}

// placeLabel names a surface for people.
func placeLabel(surface string) string {
	if one, ok := asked.Lookup(surface); ok {
		return one.Label
	}
	return surface
}
