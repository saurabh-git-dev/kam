package projects

import (
	"context"
	"errors"
	"slices"
	"strings"

	"kam/internal/contracts/points/bot"
	"kam/internal/core/base"
	"kam/internal/core/board"
	"kam/internal/core/items"
	"kam/internal/core/pilot"
	"kam/internal/core/projects/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	errNoProjectToCopy    = errors.New("no such project to copy from")
	errMembersNotCopyable = errors.New("the members may not be copied")
	errNoPreset           = errors.New("no such preset")
	defaultParts          = []string{"statuses", "labels", "fields", "templates", "blockedRule", "pilot"}
)

type CreateProjectInput struct {
	Key      string   `json:"key,omitempty" check:"required,max=6"`
	Name     string   `json:"name,omitempty" check:"required,max=120"`
	CopyFrom string   `json:"copyFrom,omitempty" check:"max=6" doc:"The key of a project you manage, also an archived one. The new project starts with its settings instead of the defaults."`
	Parts    []string `json:"parts,omitempty" check:"max=7" enum:"statuses,labels,fields,templates,blockedRule,pilot,members" doc:"What to copy from copyFrom. Left out or empty, everything except the members. Copying the members needs the right to manage them there."`
	Preset   string   `json:"preset,omitempty" check:"max=40" doc:"The key of one of the workspace's presets, which gives the new project its statuses, labels, fields, features and default view. Not with copyFrom."`
}

func (s Handlers) CreateProject(c *gin.Context) {
	var input CreateProjectInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	input.Key, input.Name = strings.ToUpper(strings.TrimSpace(input.Key)), strings.TrimSpace(input.Name)
	input.CopyFrom = strings.ToUpper(strings.TrimSpace(input.CopyFrom))
	if input.Name == "" {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Give it a name of up to 120 characters."})
	}
	if !items.ProjectKey.MatchString(input.Key) {
		problems = append(problems, base.FieldError{Pointer: "#/key", Detail: "Use two to six letters."})
	}
	if input.CopyFrom != "" && input.Preset != "" {
		problems = append(problems, base.FieldError{Pointer: "#/preset", Detail: "Start from a preset or from another project, not both."})
	}
	if input.CopyFrom == "" && len(input.Parts) > 0 {
		problems = append(problems, base.FieldError{Pointer: "#/copyFrom", Detail: "Choose the project to copy from."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	var project queries.CreateProjectRow
	err := s.Tx(c.Request.Context(), func(tx pgx.Tx) (err error) {
		project, err = s.createProject(c.Request.Context(), tx, base.Me(c).ID, input)
		return err
	})
	var pgErr *pgconn.PgError
	switch {
	case err == nil:
		base.Created(c, "/api/v1/projects/"+project.Key, project)
	case errors.Is(err, errNoProjectToCopy):
		base.Problem(c, base.NotFound, "There is no project with that key that you can copy from.")
	case errors.Is(err, errNoPreset):
		base.Problem(c, base.NotFound, "There is no preset with that key.")
	case errors.Is(err, errMembersNotCopyable):
		base.Problem(c, base.Forbidden, "You can't manage the members of that project, so you can't copy them.")
	case errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "projects_key_key":
		base.Problem(c, base.Conflict, "That key is already in use.", base.Extra{"errors": []base.FieldError{{Pointer: "#/key", Detail: "That key is already in use."}}})
	default:
		base.Fail(c, err)
	}
}

func (s Handlers) createProject(ctx context.Context, tx pgx.Tx, creator uuid.UUID, input CreateProjectInput) (queries.CreateProjectRow, error) {
	q := s.Queries.WithTx(tx)
	create := queries.CreateProjectParams{Key: input.Key, Name: input.Name, CreatorID: creator}
	if input.Preset != "" {
		return s.createFromPreset(ctx, q, create, input.Preset)
	}
	if input.CopyFrom == "" {
		return q.CreateProject(ctx, create)
	}
	parts := input.Parts
	if len(parts) == 0 {
		parts = defaultParts
	}
	copied := func(part string) bool { return slices.Contains(parts, part) }

	source, err := q.ProjectToCopy(ctx, queries.ProjectToCopyParams{Key: input.CopyFrom, Actor: creator})
	if errors.Is(err, pgx.ErrNoRows) {
		err = errNoProjectToCopy
	} else if err == nil && copied("members") && !source.CanManageMembers {
		err = errMembersNotCopyable
	}
	if err != nil {
		return queries.CreateProjectRow{}, err
	}

	create.StatesCopied, create.LabelsCopied = copied("statuses"), copied("labels")
	project, err := q.CreateProject(ctx, create)
	if err != nil {
		return project, err
	}
	if err := board.CopyProjectSetup(ctx, tx, board.CopyProjectSetupParams{Source: source.ID, Target: project.ID, Actor: creator,
		Statuses: copied("statuses"), Labels: copied("labels"), Fields: copied("fields"), Templates: copied("templates"), BlockedRule: copied("blockedRule")}); err != nil {
		return project, err
	}
	if copied("pilot") {
		if err := pilot.CopyProjectSettings(ctx, tx, pilot.CopyProjectSettingsParams{Source: source.ID, Target: project.ID, Actor: creator}); err != nil {
			return project, err
		}
	}
	if copied("members") {
		return project, q.CopyProjectMembers(ctx, queries.CopyProjectMembersParams{Source: source.ID, Target: project.ID, Actor: creator, Own: s.botKeys(bot.Own)})
	}
	return project, nil
}
