package settings

import (
	"context"
	"strings"
	"time"

	"kam/internal/core/access"
	"kam/internal/core/accounts"
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/base"
	"kam/internal/core/settings/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Machine accounts for integrations. The apps of people are theirs alone, so nothing here shows or changes those.

func (s Handlers) ListMachines(c *gin.Context) {
	rows, err := s.Queries.Machines(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	base.List(c, rows, "")
}

// SaveMachine adds or changes a machine account. People add and change their own apps in their personal settings.
func (s Handlers) SaveMachine(c *gin.Context) {
	var input SaveMachineInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if !support.ValidName(input.Name) {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Enter a name."})
	}
	if !oauth.ValidRights(input.Rights, oauth.AllRights) {
		problems = append(problems, base.FieldError{Pointer: "#/rights", Detail: "Choose at least one thing that it may do."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	var ends pgtype.Timestamptz
	if input.EndsOn != "" {
		// The tag checked the date. It works until that day is over.
		day, _ := time.Parse(time.DateOnly, input.EndsOn)
		ends = pgtype.Timestamptz{Time: day.AddDate(0, 0, 1), Valid: true}
	}
	if input.ID != "" {
		if s.SettingsChange(c, "Changed a machine account", func(ctx context.Context, tx pgx.Tx) (string, error) {
			q := s.Queries.WithTx(tx)
			if err := mayUseMachine(ctx, q, c, input.ID); err != nil {
				return "", err
			}
			machineID, err := accounts.ChangeApp(ctx, tx, accounts.ChangeAppParams{ID: input.ID, Kind: "machine", Name: input.Name, Redirects: []string{}, Rights: input.Rights, EndsAt: ends})
			if err == nil && input.Role != "" {
				if err = machineRole(ctx, tx, c, input.Role); err == nil {
					_, err = accounts.SetRole(ctx, tx, accounts.SetRoleParams{PersonID: machineID.Bytes, Role: input.Role})
				}
			}
			return input.Name + " · " + input.ID, err
		}) {
			c.Status(204)
		}
		return
	}
	id, secret := oauth.NewAppID(input.Name), ""
	if s.SettingsChange(c, "Added a machine account", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		person, err := q.CreateMachine(ctx, queries.CreateMachineParams{Name: input.Name, Email: id + "@machine.invalid"})
		if err != nil {
			return "", err
		}
		if err := machineRole(ctx, tx, c, input.Role); err != nil {
			return "", err
		}
		if _, err := accounts.SetRole(ctx, tx, accounts.SetRoleParams{PersonID: person, Role: input.Role}); err != nil {
			return "", err
		}
		if err := accounts.CreateApp(ctx, tx, accounts.CreateAppParams{ID: id, Kind: "machine", Name: input.Name, Redirects: []string{}, Rights: input.Rights, MachineID: support.Maybe(person), EndsAt: ends, CreatedBy: base.Me(c).Name}); err != nil {
			return "", err
		}
		secret, err = oauth.NewSecret(ctx, tx, id, true)
		return input.Name + " · " + id, err
	}) {
		base.Created(c, "/api/settings/machines", MachineSecret{ID: id, Secret: secret})
	}
}

// machineRole checks a role that someone wants to give to a machine account.
func machineRole(ctx context.Context, tx pgx.Tx, c *gin.Context, role string) error {
	if role == access.RootRole {
		return support.Kept("A machine account cannot be Root.")
	}
	return access.MayGive(ctx, tx, base.Me(c).Permissions, role)
}

// mayUseMachine refuses a machine account that can do more than the person who asks, because its secret opens all of that.
func mayUseMachine(ctx context.Context, q *queries.Queries, c *gin.Context, app string) error {
	permissions, err := q.MachinePermissions(ctx, app)
	if err == nil && !access.Covers(base.Me(c).Permissions, permissions) {
		err = support.Kept("This machine account can do things that you cannot, so you cannot change it.")
	}
	return err
}

// NewMachineSecret replaces the secret. The old one works for another day, unless it has to stop now.
func (s Handlers) NewMachineSecret(c *gin.Context) {
	var input NewMachineSecretInput
	if !base.Bind(c, &input) {
		return
	}
	action := "Made a new app secret"
	if input.Now {
		action = "Made a new app secret and stopped the old one"
	}
	var secret string
	if s.SettingsChange(c, action, func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if err := mayUseMachine(ctx, q, c, input.ID); err != nil {
			return "", err
		}
		name, err := q.MachineName(ctx, input.ID)
		if err == nil {
			secret, err = oauth.NewSecret(ctx, tx, input.ID, input.Now)
		}
		return name + " · " + input.ID, err
	}) {
		c.JSON(200, MachineSecret{ID: input.ID, Secret: secret})
	}
}

func (s Handlers) RemoveMachine(c *gin.Context) {
	var input RemoveMachineInput
	if !base.Bind(c, &input) {
		return
	}
	if s.SettingsChange(c, "Removed a machine account", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if err := mayUseMachine(ctx, q, c, input.ID); err != nil {
			return "", err
		}
		name, err := accounts.RemoveApp(ctx, tx, accounts.RemoveAppParams{ID: input.ID, Kind: "machine"})
		return name + " · " + input.ID, err
	}) {
		c.Status(204)
	}
}

// SaveMachineInput is what SaveMachine reads.
type SaveMachineInput struct {
	ID     string   `json:"id,omitempty" check:"max=4000" doc:"Only when changing one."`
	Name   string   `json:"name,omitempty" check:"required,max=120"`
	EndsOn string   `json:"endsOn,omitempty" format:"date"`
	Role   string   `json:"role,omitempty" check:"max=4000"`
	Rights []string `json:"rights,omitempty" check:"required,max=9" enum:"items.read,items.create,items.change,comments.write,wiki.read,wiki.write,inbox.read,inbox.write,projects.manage" doc:"Each at most once."`
}

// NewMachineSecretInput is what NewMachineSecret reads.
type NewMachineSecretInput struct {
	ID  string `json:"id,omitempty" check:"max=4000"`
	Now bool   `json:"now,omitempty"`
}

// RemoveMachineInput is what RemoveMachine reads.
type RemoveMachineInput struct {
	ID string `json:"id,omitempty" check:"max=4000"`
}

// MachineSecret is a machine account's new secret, shown once.
type MachineSecret struct {
	ID     string `json:"id"`
	Secret string `json:"secret"`
}
