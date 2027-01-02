package people

import (
	"bytes"
	"cmp"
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
	LivelyMark   *bool  `json:"livelyMark,omitempty" doc:"Whether kam's mark moves and reacts; off keeps it still everywhere. Unset is on."`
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
	Date      string `json:"date,omitempty" check:"max=40"`
	Time      string `json:"time,omitempty" enum:"12h,24h"`
	WeekStart string `json:"weekStart,omitempty" enum:"monday,sunday,saturday"`
	Tip       string `json:"tip,omitempty" check:"max=600" doc:"The tooltip on a moment, one line of it per line: a pattern such as ddd D MMM YYYY, HH:mm:ss, after a zone in braces, such as {UTC}, to write that line in it. Empty is ddd D MMM YYYY, HH:mm:ss."`
}

type PilotChoice struct {
	Model  string `json:"model,omitempty" check:"max=120"`
	Effort string `json:"effort,omitempty" check:"max=40"`
}

// DefaultTip is the tooltip on a moment for whoever hasn't written their own.
const DefaultTip = "ddd D MMM YYYY, HH:mm:ss"

// tipLines are the lines that the extra formats of a date's tooltip, once switches of their own, are written as now.
var tipLines = map[string]string{
	"iso8601": "YYYY-MM-DD[T]HH:mm:ssZ",
	"rfc3339": "{UTC} YYYY-MM-DD[T]HH:mm:ss[Z]",
	"rfc2822": "ddd, DD MMM YYYY HH:mm:ss ZZ",
	"utc":     "{UTC} YYYY-MM-DD HH:mm:ss [UTC]",
}

// ReadPreferences reads a stored document. It leaves out keys it doesn't know, such as those a later version dropped.
func ReadPreferences(document []byte) (Preferences, error) {
	var p Preferences
	if len(bytes.TrimSpace(document)) == 0 {
		return p, nil
	}
	if err := json.Unmarshal(document, &p); err != nil {
		return p, err
	}
	addTipsOfBefore(document, &p)
	return p, nil
}

// addTipsOfBefore turns the switches a document of before kept for a tooltip's extra lines into lines of its
// pattern, so the tooltip shows what it showed. The next save keeps the pattern and leaves the switches out.
func addTipsOfBefore(document []byte, p *Preferences) {
	var before struct {
		Formats struct {
			Tips []string `json:"tips"`
		} `json:"formats"`
	}
	if json.Unmarshal(document, &before) != nil || len(before.Formats.Tips) == 0 {
		return
	}
	lines := []string{cmp.Or(p.Formats.Tip, DefaultTip)}
	for _, tip := range before.Formats.Tips {
		if line, ok := tipLines[tip]; ok {
			lines = append(lines, line)
		}
	}
	p.Formats.Tip = strings.Join(lines, "\n")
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
