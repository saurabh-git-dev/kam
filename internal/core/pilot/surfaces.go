package pilot

import pilotpoint "kam/internal/contracts/points/pilot"

// Core's own surfaces: the places in kam where people talk with Pilot. A web chat that starts with a search for a cause
// or a plan is a web chat too. A provider declares any other.
// WebChats are the surfaces of Pilot Chat; every other surface's sessions are listed in Pilot Sessions.
var WebChats = []string{ChatCategory, "cause", "plan"}

func init() {
	web := pilotpoint.Shows{Buttons: true, Update: true, Private: true, Markup: "markdown", Workings: true}
	for _, kind := range WebChats {
		pilotpoint.Surfaces.Implement(kind, pilotpoint.Surface{Label: "Pilot Chat", Shows: web, SearchesAll: true})
	}
	pilotpoint.Surfaces.Implement(CommentCategory, pilotpoint.Surface{Label: "Comments", Shows: web})
	pilotpoint.Surfaces.Implement("summary", pilotpoint.Surface{Label: "Summaries", Shows: pilotpoint.Shows{Markup: "markdown"}})
	pilotpoint.Surfaces.Implement(SubCategory, pilotpoint.Surface{Label: "Sub sessions", Shows: pilotpoint.Shows{Markup: "markdown"}})
	pilotpoint.Surfaces.Implement(ReminderCategory, pilotpoint.Surface{Label: "Reminders", Shows: pilotpoint.Shows{Markup: "markdown"}})
}

// placeLabel names a surface for people.
func placeLabel(surface string) string {
	if one, ok := pilotpoint.Lookup(surface); ok {
		return one.Label
	}
	return surface
}
