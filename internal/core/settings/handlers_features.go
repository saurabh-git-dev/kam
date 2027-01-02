package settings

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/people"
	"kam/internal/core/projects"
	"kam/internal/core/settings/queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// Features are the parts of kam that the workspace has on. Off hides a part everywhere and keeps its data.
type Features struct {
	Cycles        bool   `json:"cycles"`
	Modules       bool   `json:"modules"`
	Wiki          bool   `json:"wiki"`
	ScheduleViews bool   `json:"scheduleViews" doc:"The timeline and the calendar."`
	Templates     bool   `json:"templates"`
	CustomFields  bool   `json:"customFields"`
	Decisions     bool   `json:"decisions" doc:"The weekly decision drafts."`
	BrandColor    string `json:"brandColor" doc:"The accent everyone starts with, as #rrggbb; empty for kam's own."`
	OwnLogo       bool   `json:"ownLogo" doc:"Whether Root uploaded a logo; without one the web app shows kam's mark."`
	// OffInProjects counts, for each feature, the projects that turn it off themselves.
	OffInProjects map[string]int32 `json:"offInProjects"`
}

// SaveFeaturesInput changes only the switches it names.
type SaveFeaturesInput struct {
	Cycles        *bool `json:"cycles,omitempty"`
	Modules       *bool `json:"modules,omitempty"`
	Wiki          *bool `json:"wiki,omitempty"`
	ScheduleViews *bool `json:"scheduleViews,omitempty"`
	Templates     *bool `json:"templates,omitempty"`
	CustomFields  *bool `json:"customFields,omitempty"`
	Decisions     *bool `json:"decisions,omitempty"`
}

type SetBrandColorInput struct {
	Color string `json:"color" check:"max=7" doc:"As #rrggbb; empty for kam's own."`
}

// Defaults are what new people and new projects start with.
type Defaults struct {
	People   people.Preferences       `json:"people" doc:"The preferences of everyone who hasn't chosen their own."`
	Projects projects.ProjectDefaults `json:"projects"`
}

// SaveDefaultsInput replaces each part it has. Reset takes a part back to kam's own.
type SaveDefaultsInput struct {
	People   *people.Preferences       `json:"people,omitempty"`
	Projects *projects.ProjectDefaults `json:"projects,omitempty"`
	Reset    []string                  `json:"reset,omitempty" check:"max=2" enum:"people,projects"`
}

// ShowFeatures is read by every page, so everyone who signed in may read it.
func (s Handlers) ShowFeatures(c *gin.Context) {
	ctx := c.Request.Context()
	row, err := s.Queries.Features(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	off, err := s.Queries.FeaturesOffInProjects(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	features := Features{Cycles: row.Cycles, Modules: row.Modules, Wiki: row.Wiki, ScheduleViews: row.ScheduleViews, Templates: row.Templates,
		CustomFields: row.CustomFields, Decisions: row.Decisions, BrandColor: row.BrandColor, OwnLogo: row.OwnLogo, OffInProjects: map[string]int32{}}
	for _, one := range off {
		features.OffInProjects[one.Feature] = one.Projects
	}
	c.JSON(200, features)
}

func (s Handlers) SaveFeatures(c *gin.Context) {
	var input SaveFeaturesInput
	if !base.Bind(c, &input) {
		return
	}
	if s.SettingsChange(c, "Changed the features", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if err := q.SetFeatures(ctx, queries.SetFeaturesParams{Cycles: input.Cycles, Modules: input.Modules, Wiki: input.Wiki, ScheduleViews: input.ScheduleViews,
			Templates: input.Templates, CustomFields: input.CustomFields, Decisions: input.Decisions}); err != nil {
			return "", err
		}
		row, err := q.Features(ctx)
		return featuresOff(row), err
	}) {
		s.ShowFeatures(c)
	}
}

// featuresOff is the history's line for a change of the switches.
func featuresOff(row queries.FeaturesRow) string {
	var off []string
	for name, on := range map[string]bool{"Cycles": row.Cycles, "Modules": row.Modules, "Wiki": row.Wiki, "Timeline and calendar": row.ScheduleViews,
		"Templates": row.Templates, "Custom fields": row.CustomFields, "Decision drafts": row.Decisions} {
		if !on {
			off = append(off, name)
		}
	}
	if len(off) == 0 {
		return "Everything on"
	}
	slices.Sort(off)
	return "Off: " + strings.Join(off, ", ")
}

func (s Handlers) SetBrandColor(c *gin.Context) {
	var input SetBrandColorInput
	problems, ok := base.Read(c, &input, 1024)
	if !ok {
		return
	}
	input.Color = strings.ToLower(strings.TrimSpace(input.Color))
	if problem := BrandColorProblem(input.Color); problem != "" {
		problems = append(problems, base.FieldError{Pointer: "#/color", Detail: problem})
	}
	if base.Refuse(c, problems...) {
		return
	}
	if s.SettingsChange(c, "Changed the brand colour", func(ctx context.Context, tx pgx.Tx) (string, error) {
		return input.Color, s.Queries.WithTx(tx).SetBrandColor(ctx, input.Color)
	}) {
		c.Status(204)
	}
}

func (s Handlers) ShowDefaults(c *gin.Context) {
	row, err := s.Queries.Defaults(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	given, _ := people.ReadPreferences(row.PersonDefaults)
	c.JSON(200, Defaults{People: given, Projects: projects.ReadProjectDefaults(row.ProjectDefaults)})
}

func (s Handlers) ShowProjectPresets(c *gin.Context) {
	row, err := s.Queries.Defaults(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	c.JSON(200, projects.ReadProjectDefaults(row.ProjectDefaults))
}

func (s Handlers) SaveDefaults(c *gin.Context) {
	var input SaveDefaultsInput
	problems, ok := base.Read(c, &input, 512<<10)
	if !ok {
		return
	}
	if input.Projects != nil {
		if problem := input.Projects.Problem(); problem != "" {
			problems = append(problems, base.FieldError{Pointer: "#/projects", Detail: problem})
		}
	}
	if base.Refuse(c, problems...) {
		return
	}
	change := queries.SetDefaultsParams{}
	var parts []string
	if input.People != nil {
		document, _ := json.Marshal(input.People)
		change.PersonDefaults, parts = textOf(string(document)), append(parts, "new people")
	}
	if input.Projects != nil {
		document, _ := json.Marshal(input.Projects.Filled())
		change.ProjectDefaults, parts = textOf(string(document)), append(parts, "new projects")
	}
	for _, part := range input.Reset {
		if part == "people" {
			change.PersonDefaults, parts = textOf("{}"), append(parts, "new people reset")
		} else {
			change.ProjectDefaults, parts = textOf("{}"), append(parts, "new projects reset")
		}
	}
	if s.SettingsChange(c, "Changed the defaults", func(ctx context.Context, tx pgx.Tx) (string, error) {
		return strings.Join(parts, " · "), s.Queries.WithTx(tx).SetDefaults(ctx, change)
	}) {
		s.ShowDefaults(c)
	}
}

func textOf(document string) *string { return &document }
