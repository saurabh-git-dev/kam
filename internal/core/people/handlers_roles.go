package people

import (
	"context"
	"slices"
	"strconv"
	"strings"

	shared "kam/internal/core/app/queries"

	"kam/internal/core/access"
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/base"
	"kam/internal/core/people/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func (s Handlers) ListRoles(c *gin.Context) {
	rows, err := s.Queries.Roles(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	base.List(c, rows, "")
}

func (s Handlers) SaveRole(c *gin.Context) {
	var input SaveRoleInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	input.Name, input.About = strings.TrimSpace(input.Name), strings.TrimSpace(input.About)
	if input.Name == "" {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Enter a name of up to 60 characters."})
	}
	permissions := []string{}
	for i, one := range input.Permissions {
		if !slices.Contains(access.ProjectPermissions, one) && !(input.Kind == "instance" && slices.Contains(access.InstancePermissions, one)) {
			problems = append(problems, base.FieldError{Pointer: "#/permissions/" + strconv.Itoa(i), Detail: "This kind of role can't have this permission."})
			continue
		}
		for ; one != ""; one = access.Needs[one] {
			if !slices.Contains(permissions, one) {
				permissions = append(permissions, one)
			}
		}
	}
	if input.Kind == "project" && len(input.Permissions) == 0 {
		problems = append(problems, base.FieldError{Pointer: "#/permissions", Detail: "A project role has to allow at least reading."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	action, fresh := "Changed a role", input.ID == ""
	if fresh {
		action = "Added a role"
		// Its own identifier, so a later name change leaves everyone's role alone.
		input.ID = oauth.NewAppID(input.Name)
	}
	if s.SettingsChange(c, action, func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if !access.Covers(base.Me(c).Permissions, permissions) {
			return "", access.TooStrong
		}
		if fresh {
			if err := q.CreateRole(ctx, queries.CreateRoleParams{Kind: input.Kind, ID: input.ID, Name: input.Name, About: input.About}); err != nil {
				return "", err
			}
		} else {
			if _, err := changeableRole(ctx, tx, c, input.Kind, input.ID); err != nil {
				return "", err
			}
			if _, err := q.ChangeRole(ctx, queries.ChangeRoleParams{Kind: input.Kind, ID: input.ID, Name: input.Name, About: input.About}); err != nil {
				return "", err
			}
			if err := q.ClearRole(ctx, queries.ClearRoleParams{Kind: input.Kind, Role: input.ID}); err != nil {
				return "", err
			}
		}
		return strings.TrimSuffix(input.Name+" · "+strings.Join(permissions, ", "), " · "), q.FillRole(ctx, queries.FillRoleParams{Kind: input.Kind, Role: input.ID, Permissions: permissions})
	}) {
		c.JSON(200, SaveRoleAnswer{ID: input.ID})
	}
}

func changeableRole(ctx context.Context, tx pgx.Tx, c *gin.Context, kind, id string) (shared.RolePermissionsRow, error) {
	role, err := shared.New(tx).RolePermissions(ctx, shared.RolePermissionsParams{Kind: kind, ID: id})
	switch {
	case err != nil:
	case role.Fixed:
		err = support.Kept("The role " + role.Name + " cannot be changed or removed.")
	case !access.Covers(base.Me(c).Permissions, role.Permissions):
		err = access.TooStrong
	}
	return role, err
}

func (s Handlers) RemoveRole(c *gin.Context) {
	var input RemoveRoleInput
	if !base.Bind(c, &input) {
		return
	}
	if s.SettingsChange(c, "Removed a role", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		role, err := changeableRole(ctx, tx, c, input.Kind, input.ID)
		if err != nil {
			return "", err
		}
		used, err := q.RoleInUse(ctx, queries.RoleInUseParams{Kind: input.Kind, ID: input.ID})
		if err == nil && used {
			err = support.Kept("Someone still has this role, or a sign-in method gives it. Change that first.")
		}
		if err != nil {
			return "", err
		}
		_, err = q.RemoveRole(ctx, queries.RemoveRoleParams{Kind: input.Kind, ID: input.ID})
		return role.Name, err
	}) {
		c.Status(204)
	}
}

func (s Handlers) MarkedAccounts(c *gin.Context) {
	rows, err := s.Queries.MarkedAccounts(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	base.List(c, rows, "")
}

// SaveRoleInput is what SaveRole reads.
type SaveRoleInput struct {
	Kind        string   `json:"kind,omitempty" check:"required" enum:"instance,project"`
	ID          string   `json:"id,omitempty" check:"max=4000" doc:"Only when changing one."`
	Name        string   `json:"name,omitempty" check:"required,max=60"`
	About       string   `json:"about,omitempty" check:"max=200"`
	Permissions []string `json:"permissions,omitempty" check:"max=1000"`
}

// RemoveRoleInput is what RemoveRole reads.
type RemoveRoleInput struct {
	Kind string `json:"kind,omitempty" check:"max=4000"`
	ID   string `json:"id,omitempty" check:"max=4000"`
}

// SaveRoleAnswer is what SaveRole answers.
type SaveRoleAnswer struct {
	ID string `json:"id"`
}
