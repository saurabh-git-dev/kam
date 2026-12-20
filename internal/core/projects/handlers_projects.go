package projects

import (
	"errors"
	"strings"

	"kam/internal/contracts/bot"
	"kam/internal/core/base"
	"kam/internal/core/items"
	"kam/internal/core/projects/queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s Handlers) CreateProject(c *gin.Context) {
	person := base.Me(c)
	var input CreateProjectInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	key, name := strings.ToUpper(strings.TrimSpace(input.Key)), strings.TrimSpace(input.Name)
	if name == "" {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Give it a name of up to 120 characters."})
	}
	if !items.ProjectKey.MatchString(key) {
		problems = append(problems, base.FieldError{Pointer: "#/key", Detail: "Use two to six letters."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	project, err := s.Queries.CreateProject(c.Request.Context(), queries.CreateProjectParams{Key: key, Name: name, CreatorID: person.ID})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "projects_key_key" {
			base.Problem(c, base.Conflict, "That key is already in use.", base.Extra{"errors": []base.FieldError{{Pointer: "#/key", Detail: "That key is already in use."}}})
			return
		}
		base.Fail(c, err)
		return
	}
	base.Created(c, "/api/v1/projects/"+project.Key, project)
}

func (s Handlers) Members(c *gin.Context) {
	ctx, key, actor := c.Request.Context(), c.Param("key"), base.Me(c).ID
	members, err := s.Queries.ProjectMembers(ctx, queries.ProjectMembersParams{Key: key, Actor: actor})
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	// Empty for people who may not add anyone.
	others, err := s.Queries.PeopleToAdd(ctx, queries.PeopleToAddParams{Key: key, Actor: actor, Own: s.botKeys(bot.Own)})
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	rows, err := s.Queries.DelegatedBots(ctx, queries.DelegatedBotsParams{Key: key, Actor: actor, Delegated: s.botKeys(bot.Delegated)})
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	delegated := make([]DelegatedBot, 0, len(rows))
	for _, row := range rows {
		for _, kind := range s.Bots.Kinds() {
			if kind.Key == row.Key {
				delegated = append(delegated, DelegatedBot{Name: row.Name, Description: kind.Description})
			}
		}
	}
	c.JSON(200, MembersAnswer{Members: members, Others: others, Bots: delegated})
}

func (s Handlers) SetMember(c *gin.Context) {
	var input SetMemberInput
	if !base.Bind(c, &input) {
		return
	}
	_, err := s.Queries.SetProjectMember(c.Request.Context(), queries.SetProjectMemberParams{Key: c.Param("key"), Actor: base.Me(c).ID, Email: strings.ToLower(strings.TrimSpace(input.Email)), Role: input.Role, Own: s.botKeys(bot.Own)})
	if err != nil {
		base.PlanningError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) RemoveMember(c *gin.Context) {
	var input RemoveMemberInput
	if !base.Bind(c, &input) {
		return
	}
	_, err := s.Queries.RemoveProjectMember(c.Request.Context(), queries.RemoveProjectMemberParams{Key: c.Param("key"), Actor: base.Me(c).ID, Email: input.Email})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// Rename changes the name and the short description of a project. The key stays: item keys and links use it.
func (s Handlers) Rename(c *gin.Context) {
	var input RenameInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	name, description := strings.TrimSpace(input.Name), strings.TrimSpace(input.Description)
	if name == "" {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Give the project a name of up to 120 characters."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	if _, err := s.Queries.RenameProject(c.Request.Context(), queries.RenameProjectParams{Key: c.Param("key"), Actor: base.Me(c).ID, Name: name, Description: description}); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// CreateProjectInput is what CreateProject reads.
type CreateProjectInput struct {
	Key  string `json:"key,omitempty" check:"required,max=6"`
	Name string `json:"name,omitempty" check:"required,max=120"`
}

// SetMemberInput is what SetMember reads.
type SetMemberInput struct {
	Email string `json:"email,omitempty" check:"max=4000"`
	Role  string `json:"role,omitempty" check:"max=4000"`
}

// RemoveMemberInput is what RemoveMember reads.
type RemoveMemberInput struct {
	Email string `json:"email,omitempty" check:"max=4000"`
}

// RenameInput is what Rename reads.
type RenameInput struct {
	Name        string `json:"name,omitempty" check:"required,max=120"`
	Description string `json:"description,omitempty" check:"max=500"`
}

// MembersAnswer is what Members answers.
type MembersAnswer struct {
	Members []queries.ProjectMembersRow `json:"members"`
	Others  []queries.PeopleToAddRow    `json:"others"`
	// Bots act for whoever asks them, in every project while they are on. Nobody adds or removes them.
	Bots []DelegatedBot `json:"bots"`
}

// DelegatedBot is a bot that acts for whoever asks it, with that person's rights.
type DelegatedBot struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s Handlers) ListProjects(c *gin.Context) {
	person := base.Me(c)
	projects, err := s.Queries.ListProjects(c.Request.Context(), person.ID)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	base.List(c, projects, "")
}

// GetProject is one project the caller may read, as the list shows it. A new project's 201 points here.
func (s Handlers) GetProject(c *gin.Context) {
	projects, err := s.Queries.ListProjects(c.Request.Context(), base.Me(c).ID)
	if err != nil {
		base.Fail(c, err)
		return
	}
	for _, one := range projects {
		if one.Key == c.Param("key") {
			c.JSON(200, one)
			return
		}
	}
	base.Problem(c, base.NotFound, "")
}
