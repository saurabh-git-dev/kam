package projects

import (
	"slices"
	"strings"

	"kam/internal/contracts/points/bot"
	"kam/internal/core/base"
	"kam/internal/core/projects/queries"

	"github.com/gin-gonic/gin"
)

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

// Rename changes the name, the short description and the features that a project turns off. The key stays: item keys
// and links use it. What is left out stays as it is.
func (s Handlers) Rename(c *gin.Context) {
	var input RenameInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	change := queries.ChangeProjectParams{Key: c.Param("key"), Actor: base.Me(c).ID, FeaturesOff: input.FeaturesOff}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Give the project a name of up to 120 characters."})
		}
		change.Name = &name
	}
	if input.Description != nil {
		description := strings.TrimSpace(*input.Description)
		change.Description = &description
	}
	if input.FeaturesOff != nil {
		slices.Sort(input.FeaturesOff)
		change.FeaturesOff = slices.Compact(input.FeaturesOff)
	}
	if base.Refuse(c, problems...) {
		return
	}
	if _, err := s.Queries.ChangeProject(c.Request.Context(), change); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

type SetMemberInput struct {
	Email string `json:"email,omitempty" check:"max=4000"`
	Role  string `json:"role,omitempty" check:"max=4000"`
}

type RemoveMemberInput struct {
	Email string `json:"email,omitempty" check:"max=4000"`
}

type RenameInput struct {
	Name        *string  `json:"name,omitempty" check:"max=120"`
	Description *string  `json:"description,omitempty" check:"max=500"`
	FeaturesOff []string `json:"featuresOff,omitempty" check:"max=6" enum:"cycles,modules,scheduleViews,templates,customFields,codeLinks" doc:"The features that this project turns off; left out, they stay. The workspace's own switches count too."`
}

type MembersAnswer struct {
	Members []queries.ProjectMembersRow `json:"members"`
	Others  []queries.PeopleToAddRow    `json:"others"`
	// Bots act for whoever asks them, in every project while they are on. Nobody adds or removes them.
	Bots []DelegatedBot `json:"bots"`
}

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
