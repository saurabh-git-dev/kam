package people

import (
	"bytes"
	"encoding/json"
	"strings"
)

// Preferences is how kam looks and behaves for one person. Every part may be left out: what a person hasn't chosen
// comes from the workspace's defaults for new people, and then from the web app's own. Lists are omitzero, not
// omitempty, so that an empty list is kept: it is a choice, such as turning the last tooltip line off.
type Preferences struct {
	Appearance *Appearance                `json:"appearance,omitempty"`
	Layout     *Layout                    `json:"layout,omitempty"`
	Writing    *Writing                   `json:"writing,omitempty"`
	Keyboard   *Keyboard                  `json:"keyboard,omitempty"`
	Formats    *Formats                   `json:"formats,omitempty"`
	Pilot      *PilotChoice               `json:"pilot,omitempty"`
	Boards     map[string]json.RawMessage `json:"boards,omitempty" check:"max=200" doc:"The layout and display of each project's board, by project key, as the web app keeps them."`
}

type Appearance struct {
	Theme        string `json:"theme,omitempty" enum:"light,dark,system"`
	Density      string `json:"density,omitempty" enum:"compact,comfortable"`
	TextSize     string `json:"textSize,omitempty" enum:"small,medium,large"`
	Borders      string `json:"borders,omitempty" enum:"soft,strong"`
	ReduceMotion *bool  `json:"reduceMotion,omitempty"`
}

type Layout struct {
	StartPage string   `json:"startPage,omitempty" check:"max=200" doc:"The address that opens first, such as /my-work."`
	SubItems  *bool    `json:"subItems,omitempty" doc:"Whether boards show sub-items as cards of their own."`
	MovedItem string   `json:"movedItem,omitempty" enum:"follow,flash,top,hold" doc:"What happens when a change moves an item on the board."`
	Fields    []string `json:"fields,omitzero" check:"max=30" doc:"The fields that cards and rows show."`
	Sidebar   *Sidebar `json:"sidebar,omitempty"`
	Feed      []string `json:"feed,omitzero" check:"max=30" doc:"The kinds of change the feed shows."`
}

type Sidebar struct {
	Hidden []string `json:"hidden,omitzero" check:"max=100"`
	Pinned []string `json:"pinned,omitzero" check:"max=100"`
	Order  []string `json:"order,omitzero" check:"max=200"`
	Counts *bool    `json:"counts,omitempty"`
}

type Writing struct {
	Toolbar string `json:"toolbar,omitempty" enum:"buttons,grouped,off" doc:"The toolbar above a comment."`
}

type Keyboard struct {
	Keys map[string][]string `json:"keys,omitempty" check:"max=300" doc:"The keys of each command that the person changed, by command id."`
}

type Formats struct {
	Date      string   `json:"date,omitempty" check:"max=40"`
	Time      string   `json:"time,omitempty" enum:"12h,24h"`
	WeekStart string   `json:"weekStart,omitempty" enum:"monday,sunday,saturday"`
	Tip       string   `json:"tip,omitempty" check:"max=60" doc:"How the first line of the tooltip on a moment is written, as a pattern such as YYYY-MM-DD HH:mm:ss Z. Empty writes it in full."`
	Tips      []string `json:"tips,omitzero" check:"max=4" enum:"iso8601,rfc3339,rfc2822,utc" doc:"The extra lines of the tooltip on a date."`
}

type PilotChoice struct {
	Model  string `json:"model,omitempty" check:"max=120"`
	Effort string `json:"effort,omitempty" check:"max=40"`
}

// ReadPreferences reads a stored document. It leaves out keys it doesn't know, such as those a later version dropped.
func ReadPreferences(document []byte) (Preferences, error) {
	var p Preferences
	if len(bytes.TrimSpace(document)) == 0 {
		return p, nil
	}
	return p, json.Unmarshal(document, &p)
}

// MergePreferences lays change over current: objects merge key by key, and anything else in change replaces what
// current has. Each of reset, a dotted path such as appearance.theme, is then taken out.
func MergePreferences(current, change Preferences, reset []string) (Preferences, error) {
	merged := merge(asMap(current), asMap(change))
	for _, path := range reset {
		remove(merged, strings.Split(path, "."))
	}
	document, err := json.Marshal(merged)
	if err != nil {
		return Preferences{}, err
	}
	return ReadPreferences(document)
}

// Effective is what counts for a person: their own choices over the workspace's defaults.
func Effective(defaults, own Preferences) Preferences {
	p, _ := MergePreferences(defaults, own, nil)
	return p
}

func asMap(p Preferences) map[string]any {
	document, _ := json.Marshal(p)
	out := map[string]any{}
	_ = json.Unmarshal(document, &out)
	return out
}

func merge(into, change map[string]any) map[string]any {
	for key, value := range change {
		inner, isObject := value.(map[string]any)
		current, wasObject := into[key].(map[string]any)
		if isObject && wasObject {
			into[key] = merge(current, inner)
		} else {
			into[key] = value
		}
	}
	return into
}

func remove(from map[string]any, path []string) {
	if len(path) == 1 {
		delete(from, path[0])
		return
	}
	if inner, ok := from[path[0]].(map[string]any); ok {
		remove(inner, path[1:])
		if len(inner) == 0 {
			delete(from, path[0])
		}
	}
}
