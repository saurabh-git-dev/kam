package pilot

import (
	"context"
	"slices"
	"strconv"

	"kam/internal/core/ai"
	"kam/internal/core/base"
	"kam/internal/core/pilot/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type TaskModelsAnswer struct {
	Tasks     []TaskSetting  `json:"tasks"`
	Available []ai.Available `json:"available" doc:"The models that can answer now, to choose from."`
}

type TaskSetting struct {
	Task   string        `json:"task" enum:"chat,summary,general"`
	Models []ChosenModel `json:"models" doc:"What was set, in the order they are tried. Empty when Pilot chooses by itself."`
	Uses   []UsedModel   `json:"uses" doc:"What the task would use now. Empty when no model can answer."`
}

type ChosenModel struct {
	Model     uuid.UUID `json:"model"`
	Effort    string    `json:"effort" enum:",none,minimal,low,medium,high,xhigh,max"`
	Available bool      `json:"available" doc:"Whether it can answer now."`
}

type UsedModel struct {
	Model  uuid.UUID `json:"model"`
	Effort string    `json:"effort" enum:",none,minimal,low,medium,high,xhigh,max"`
}

type SaveTaskModelsInput struct {
	Models []ChosenModelInput `json:"models" check:"max=10" doc:"In the order to try them. A chat takes one at most."`
}

type ChosenModelInput struct {
	Model  uuid.UUID `json:"model" check:"required"`
	Effort string    `json:"effort,omitempty" enum:"none,minimal,low,medium,high,xhigh,max"`
}

func (s Handlers) TaskModels(c *gin.Context) {
	ctx := c.Request.Context()
	available, err := ai.AvailableModels(ctx, s.DB)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	set, err := chosen(ctx, s.Queries)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer := TaskModelsAnswer{Tasks: make([]TaskSetting, len(Tasks)), Available: available}
	for i, task := range Tasks {
		one := TaskSetting{Task: task, Models: []ChosenModel{}, Uses: []UsedModel{}}
		for _, m := range set[task] {
			one.Models = append(one.Models, ChosenModel{Model: m.Model, Effort: m.Effort,
				Available: slices.ContainsFunc(available, func(a ai.Available) bool { return a.ID == m.Model })})
		}
		for _, m := range taskModels(task, set[task], available) {
			one.Uses = append(one.Uses, UsedModel{Model: m.ID, Effort: m.Effort})
		}
		answer.Tasks[i] = one
	}
	c.JSON(200, answer)
}

func (s Handlers) SaveTaskModels(c *gin.Context) {
	task := c.Param("task")
	if !slices.Contains(Tasks, task) {
		base.Problem(c, base.NotFound, "")
		return
	}
	var in SaveTaskModelsInput
	problems, ok := base.Read(c, &in, 4096)
	if !ok {
		return
	}
	available, err := ai.AvailableModels(c.Request.Context(), s.DB)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if task == TaskChat && len(in.Models) > 1 {
		problems = append(problems, base.FieldError{Pointer: "#/models", Detail: "A chat starts with one model."})
	}
	seen := map[uuid.UUID]bool{}
	for i, one := range in.Models {
		at := "#/models/" + strconv.Itoa(i)
		found := slices.IndexFunc(available, func(a ai.Available) bool { return a.ID == one.Model })
		switch {
		case seen[one.Model]:
			problems = append(problems, base.FieldError{Pointer: at + "/model", Detail: "Choose each model once."})
		case found < 0:
			problems = append(problems, base.FieldError{Pointer: at + "/model", Detail: "Choose a model that is turned on and that an account may use."})
		case one.Effort != "" && available[found].EffortLevels != nil && !slices.Contains(available[found].EffortLevels, one.Effort):
			problems = append(problems, base.FieldError{Pointer: at + "/effort", Detail: "This model does not have that effort."})
		}
		seen[one.Model] = true
	}
	if base.Refuse(c, problems...) {
		return
	}
	if s.SettingsChange(c, "Changed Pilot's models", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if err := q.ClearTaskModels(ctx, task); err != nil {
			return "", err
		}
		for i, one := range in.Models {
			if err := q.AddTaskModel(ctx, queries.AddTaskModelParams{Task: task, ModelID: one.Model, Effort: one.Effort, Rank: int32(i + 1)}); err != nil {
				return "", err
			}
		}
		return task, nil
	}) {
		c.Status(204)
	}
}
