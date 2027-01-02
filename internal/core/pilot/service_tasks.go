package pilot

import (
	"context"
	"slices"

	"kam/internal/core/ai"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
)

// The kinds of task that an admin sets models for. A chat has one model, which the person may change; the others
// have a list that is tried in order. The main list answers every question outside a chat, and summaries use its
// first model. Collectors gather facts for it in read-only sub sessions, with the main list while theirs is empty.
// The advisor answers its requests for a plan or a judgement, and is not asked while its list is empty.
const (
	TaskChat      = "chat"
	TaskMain      = "main"
	TaskCollector = "collector"
	TaskAdvisor   = "advisor"
	// TaskSummary has no list of its own: it is the first main model.
	TaskSummary = "summary"
)

var Tasks = []string{TaskChat, TaskMain, TaskCollector, TaskAdvisor}

// taskNames are the tasks' names as the Models tab says them, for the settings history.
var taskNames = map[string]string{TaskChat: "Chat", TaskMain: "Main models", TaskCollector: "Collector models", TaskAdvisor: "Advisor models"}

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

// TaskModels are the models set for a task that can answer now, in the order to try them. A task nobody set a model
// for has none.
func (s Service) TaskModels(ctx context.Context, task string) ([]TaskModel, error) {
	available, err := ai.AvailableModels(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	set, err := chosen(ctx, s.Queries)
	if err != nil {
		return nil, err
	}
	return taskModels(set[task], available), nil
}

func taskModels(set []Chosen, available []ai.Available) []TaskModel {
	list := []TaskModel{}
	for _, one := range set {
		if i := slices.IndexFunc(available, func(m ai.Available) bool { return m.ID == one.Model }); i >= 0 {
			list = append(list, TaskModel{Available: available[i], Effort: fitEffort(one.Effort, available[i])})
		}
	}
	return list
}

// fitEffort is the effort to ask a model for: none when it has none, and as asked when its levels are not known.
func fitEffort(effort string, model ai.Available) string {
	if model.EffortLevels != nil && !slices.Contains(model.EffortLevels, effort) {
		return ""
	}
	return effort
}
