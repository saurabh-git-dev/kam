package projects

import (
	"context"
	"encoding/json"

	"kam/internal/core/projects/queries"

	"github.com/google/uuid"
)

// createFromPreset makes a project set up as one of the workspace's presets: its statuses instead of kam's default
// ones, its labels, fields and features, and its default view.
func (s Handlers) createFromPreset(ctx context.Context, q *queries.Queries, create queries.CreateProjectParams, key string) (queries.CreateProjectRow, error) {
	stored, err := q.PresetsToCreateFrom(ctx)
	if err != nil {
		return queries.CreateProjectRow{}, err
	}
	preset, ok := ReadProjectDefaults(stored).Find(key)
	if !ok {
		return queries.CreateProjectRow{}, errNoPreset
	}
	create.StatesCopied, create.LabelsCopied = true, true
	create.FeaturesOff = append([]string{}, preset.FeaturesOff...)
	project, err := q.CreateProject(ctx, create)
	if err != nil {
		return project, err
	}
	actor := create.CreatorID
	statuses, _ := json.Marshal(preset.Statuses)
	added, err := q.AddPresetStates(ctx, queries.AddPresetStatesParams{Project: project.ID, Actor: actor, Statuses: string(statuses)})
	if err != nil {
		return project, err
	}
	labels, _ := json.Marshal(preset.Labels)
	if err := q.AddPresetLabels(ctx, queries.AddPresetLabelsParams{Project: project.ID, Actor: actor, Labels: string(labels)}); err != nil {
		return project, err
	}
	for i, one := range preset.Fields {
		field := queries.AddPresetFieldParams{Project: project.ID, Actor: actor, Name: one.Name, Kind: one.Kind, Hint: one.Hint, Position: int32(i), Options: append([]string{}, one.Options...)}
		if err := q.AddPresetField(ctx, field); err != nil {
			return project, err
		}
	}
	ids := map[string]uuid.UUID{}
	for _, one := range added {
		ids[one.Name] = one.ID
	}
	display, err := json.Marshal(presetDisplay(preset.View, ids))
	if err != nil {
		return project, err
	}
	return project, q.SetPresetView(ctx, queries.SetPresetViewParams{Project: project.ID, Actor: actor, Layout: preset.View.Layout, Display: string(display)})
}

// presetDisplay is the default view's display, in the shape that the board keeps. A column takes the id of its first
// status, as the columns that kam makes itself do.
func presetDisplay(view PresetView, ids map[string]uuid.UUID) map[string]any {
	display := map[string]any{}
	if view.Group != "" {
		display["group"] = view.Group
	}
	if view.Sort != "" {
		display["sort"] = view.Sort
	}
	if len(view.Hidden) > 0 {
		display["hidden"] = view.Hidden
	}
	var columns []map[string]any
	for _, column := range view.Columns {
		states := []string{}
		for _, name := range column.Statuses {
			if id, ok := ids[name]; ok {
				states = append(states, id.String())
			}
		}
		if len(states) == 0 {
			continue
		}
		columns = append(columns, map[string]any{"id": states[0], "name": column.Name, "states": states})
	}
	if len(columns) > 0 {
		display["columns"] = columns
	}
	return display
}
