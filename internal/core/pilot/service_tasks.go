package pilot

import (
	"context"
	"slices"

	"kam/internal/core/ai"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
)

// The kinds of task that an admin sets models for. A chat has one model, which the person may change; the others
// have a list that is tried in order.
const (
	TaskChat    = "chat"
	TaskSummary = "summary"
	TaskGeneral = "general"
)

var Tasks = []string{TaskChat, TaskSummary, TaskGeneral}

// startModel is what a task uses until an admin chooses, when it can answer.
const startModel = "claude-opus-5-5"

var startEffort = map[string]string{TaskChat: "medium", TaskSummary: "low", TaskGeneral: "medium"}

// TaskModel is a model a task may use, with how hard it thinks there.
type TaskModel struct {
	ai.Available
	Effort string
}

// Chosen is what an admin set for a task, also when the model cannot answer now.
type Chosen struct {
	Model  uuid.UUID
	Effort string
}

func chosen(ctx context.Context, q *queries.Queries) (map[string][]Chosen, error) {
	rows, err := q.TaskModels(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string][]Chosen{}
	for _, row := range rows {
		out[row.Task] = append(out[row.Task], Chosen{Model: row.ModelID, Effort: row.Effort})
	}
	return out, nil
}

// TaskModels are the models of a task that can answer now, in the order to try them. A task nobody set a model for
// uses one model: the start model when it can answer, else the first that can.
func (s Service) TaskModels(ctx context.Context, task string) ([]TaskModel, error) {
	available, err := ai.AvailableModels(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	set, err := chosen(ctx, s.Queries)
	if err != nil {
		return nil, err
	}
	return taskModels(task, set[task], available), nil
}

func taskModels(task string, set []Chosen, available []ai.Available) []TaskModel {
	list := []TaskModel{}
	for _, one := range set {
		if i := slices.IndexFunc(available, func(m ai.Available) bool { return m.ID == one.Model }); i >= 0 {
			list = append(list, TaskModel{Available: available[i], Effort: fitEffort(one.Effort, available[i])})
		}
	}
	if len(set) > 0 || len(available) == 0 {
		return list
	}
	first := available[max(0, slices.IndexFunc(available, func(m ai.Available) bool { return m.Model == startModel }))]
	return []TaskModel{{Available: first, Effort: fitEffort(startEffort[task], first)}}
}

// fitEffort is the effort to ask a model for: none when it has none, and as asked when its levels are not known.
func fitEffort(effort string, model ai.Available) string {
	if model.EffortLevels != nil && !slices.Contains(model.EffortLevels, effort) {
		return ""
	}
	return effort
}
