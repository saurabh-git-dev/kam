package projects

import "encoding/json"

// ProjectDefaults are what new projects start with: the presets to choose from when making one.
type ProjectDefaults struct {
	Presets []Preset `json:"presets" check:"max=20"`
}

// Preset is how a new project is set up for one kind of work: its statuses, labels, fields, the features it turns
// off and the view it opens with.
type Preset struct {
	Key         string         `json:"key" check:"required,max=40"`
	Name        string         `json:"name" check:"required,max=120"`
	About       string         `json:"about,omitempty" check:"max=300"`
	Statuses    []PresetStatus `json:"statuses" check:"max=30"`
	Labels      []PresetLabel  `json:"labels" check:"max=50"`
	Fields      []PresetField  `json:"fields" check:"max=30"`
	FeaturesOff []string       `json:"featuresOff" check:"max=6" enum:"cycles,modules,scheduleViews,templates,customFields,codeLinks"`
	View        PresetView     `json:"view"`
}

type PresetStatus struct {
	Name  string `json:"name" check:"required,max=60"`
	Group string `json:"group" check:"required" enum:"backlog,unstarted,started,completed,cancelled"`
	Icon  string `json:"icon" enum:"@icon"`
	Color string `json:"color" check:"max=7"`
}

type PresetLabel struct {
	Name  string `json:"name" check:"required,max=60"`
	Icon  string `json:"icon" enum:"@icon"`
	Color string `json:"color" check:"max=7"`
}

type PresetField struct {
	Name    string   `json:"name" check:"required,max=40"`
	Kind    string   `json:"kind" check:"required" enum:"text,number,date,choice,choices,person,checkbox,link"`
	Hint    string   `json:"hint,omitempty" check:"max=200"`
	Options []string `json:"options,omitempty" check:"max=50" doc:"The choices of a choice field."`
}

// PresetView is the project's default view. Columns group statuses by their names; without them, each status is a
// column.
type PresetView struct {
	Layout  string         `json:"layout" check:"required" enum:"board,list,table,calendar,timeline"`
	Group   string         `json:"group,omitempty" enum:"state,stateGroup,priority,assignee,label,none"`
	Sort    string         `json:"sort,omitempty" enum:"manual,priority,due,created,oldest,updated,title"`
	Hidden  []string       `json:"hidden,omitempty" check:"max=15" enum:"type,priority,assignee,dates,labels,module,cycle,state,parent,blockers,children,comments,attachments,links,development"`
	Columns []PresetColumn `json:"columns,omitempty" check:"max=30"`
}

type PresetColumn struct {
	Name     string   `json:"name" check:"required,max=120"`
	Statuses []string `json:"statuses" check:"max=30"`
}

// ReadProjectDefaults reads what the workspace keeps. Until an admin changes them, the presets are kam's own.
func ReadProjectDefaults(document []byte) ProjectDefaults {
	var defaults ProjectDefaults
	if json.Unmarshal(document, &defaults) != nil || defaults.Presets == nil {
		return ProjectDefaults{Presets: BuiltInPresets()}
	}
	return defaults.Filled()
}

// Filled gives each status and label without an icon or a colour kam's usual one.
func (d ProjectDefaults) Filled() ProjectDefaults {
	for i := range d.Presets {
		preset := &d.Presets[i]
		for j, one := range preset.Statuses {
			preset.Statuses[j].Icon, preset.Statuses[j].Color = or(one.Icon, "circle"), or(one.Color, "#64748b")
		}
		for j, one := range preset.Labels {
			preset.Labels[j].Icon, preset.Labels[j].Color = or(one.Icon, "tag"), or(one.Color, "#64748b")
		}
		if preset.Statuses == nil {
			preset.Statuses = []PresetStatus{}
		}
		if preset.Labels == nil {
			preset.Labels = []PresetLabel{}
		}
		if preset.Fields == nil {
			preset.Fields = []PresetField{}
		}
		if preset.FeaturesOff == nil {
			preset.FeaturesOff = []string{}
		}
	}
	return d
}

func or(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// Problem is the first thing wrong with the presets that a field check can't see, or "".
func (d ProjectDefaults) Problem() string {
	keys := map[string]bool{}
	for _, preset := range d.Presets {
		if keys[preset.Key] {
			return "Two presets have the key " + preset.Key + "."
		}
		keys[preset.Key] = true
		if len(preset.Statuses) == 0 {
			return "The preset " + preset.Name + " needs at least one status."
		}
		statuses := map[string]bool{}
		for _, status := range preset.Statuses {
			if statuses[status.Name] {
				return "The preset " + preset.Name + " has the status " + status.Name + " twice."
			}
			statuses[status.Name] = true
		}
		for _, column := range preset.View.Columns {
			for _, status := range column.Statuses {
				if !statuses[status] {
					return "The column " + column.Name + " of the preset " + preset.Name + " names the status " + status + ", which the preset doesn't have."
				}
			}
		}
	}
	return ""
}

// Find is the preset with this key.
func (d ProjectDefaults) Find(key string) (Preset, bool) {
	for _, preset := range d.Presets {
		if preset.Key == key {
			return preset, true
		}
	}
	return Preset{}, false
}

// BuiltInPresets are the three kinds of project that small and growing teams start most often.
func BuiltInPresets() []Preset {
	return []Preset{
		{
			Key: "software", Name: "Software team", About: "Plan in cycles and link the code: work is done when its pull request merges.",
			Statuses: []PresetStatus{
				{"Backlog", "backlog", "backlog", "#64748b"}, {"Todo", "unstarted", "circle", "#2563eb"},
				{"In progress", "started", "progress", "#d97706"}, {"In review", "started", "review", "#7c3aed"},
				{"Done", "completed", "done", "#16a34a"}, {"Canceled", "cancelled", "cancel", "#dc2626"},
			},
			Labels: []PresetLabel{
				{"Bug", "bug", "#dc2626"}, {"Feature", "star", "#2563eb"}, {"Improvement", "flag", "#16a34a"}, {"Chore", "wrench", "#64748b"},
			},
			Fields:      []PresetField{},
			FeaturesOff: []string{},
			View:        PresetView{Layout: "board", Group: "state"},
		},
		{
			Key: "client", Name: "Client work", About: "One module per deliverable, on a timeline, with what waits on the client in its own column.",
			Statuses: []PresetStatus{
				{"Requested", "backlog", "inbox", "#64748b"}, {"Planned", "unstarted", "planned", "#2563eb"},
				{"In progress", "started", "progress", "#d97706"}, {"Waiting on client", "started", "waiting", "#7c3aed"},
				{"Delivered", "completed", "done", "#16a34a"},
			},
			Labels: []PresetLabel{
				{"Design", "palette", "#db2777"}, {"Content", "pen", "#2563eb"}, {"Development", "code", "#16a34a"}, {"Meeting", "calendar", "#d97706"},
			},
			Fields: []PresetField{
				{Name: "Client", Kind: "text", Hint: "Who the work is for."},
				{Name: "Hours", Kind: "number", Hint: "Time spent, in hours."},
			},
			FeaturesOff: []string{},
			View: PresetView{Layout: "board", Group: "state", Columns: []PresetColumn{
				{"To do", []string{"Requested", "Planned"}}, {"Working on", []string{"In progress"}},
				{"With client", []string{"Waiting on client"}}, {"Delivered", []string{"Delivered"}},
			}},
		},
		{
			Key: "support", Name: "Support and operations", About: "Requests come in, get triaged and are solved, most urgent first.",
			Statuses: []PresetStatus{
				{"New", "backlog", "inbox", "#64748b"}, {"Triaged", "unstarted", "circle", "#2563eb"},
				{"In progress", "started", "progress", "#d97706"}, {"Waiting on customer", "started", "waiting", "#7c3aed"},
				{"Solved", "completed", "done", "#16a34a"},
			},
			Labels: []PresetLabel{
				{"Question", "question", "#2563eb"}, {"Problem", "ban", "#dc2626"}, {"Request", "inbox", "#16a34a"}, {"Bug", "bug", "#ea580c"},
			},
			Fields:      []PresetField{{Name: "Customer", Kind: "text", Hint: "Who asked."}},
			FeaturesOff: []string{"cycles", "codeLinks"},
			View:        PresetView{Layout: "list", Group: "priority", Sort: "priority"},
		},
	}
}
