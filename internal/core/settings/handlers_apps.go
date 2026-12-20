package settings

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"kam/internal/core/access"
	"kam/internal/core/accounts/keys"
	"kam/internal/core/base"
	"kam/internal/core/settings/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Machine accounts for integrations: a person row of kind machine, a hidden role of kind machine with what it may do,
// and one API key. Each change clears the keys this copy of kam checked; other copies hear of it from the database. The apps of people are theirs alone, so nothing here shows or changes those.

func (s Handlers) ListMachines(c *gin.Context) {
	rows, err := s.Queries.Machines(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	base.List(c, rows, "")
}

// SaveMachine adds or changes a machine account. A new one comes with its key, shown once.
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
	permissions := []string{}
	for i, one := range input.Permissions {
		if !slices.Contains(access.InstancePermissions, one) && !slices.Contains(access.ProjectPermissions, one) {
			problems = append(problems, base.FieldError{Pointer: "#/permissions/" + strconv.Itoa(i), Detail: "A machine account can't have this permission."})
			continue
		}
		permissions = access.WithNeeds(permissions, one)
	}
	if base.Refuse(c, problems...) {
		return
	}
	expires := keyExpiry(input.ExpiresOn)
	if input.ID != uuid.Nil {
		if s.SettingsChange(c, "Changed a machine account", func(ctx context.Context, tx pgx.Tx) (string, error) {
			q := s.Queries.WithTx(tx)
			if err := mayUseMachine(ctx, q, c, input.ID); err != nil {
				return "", err
			}
			if _, err := q.RenameMachine(ctx, queries.RenameMachineParams{ID: input.ID, Name: input.Name}); err != nil {
				return "", err
			}
			if err := setPermissions(ctx, q, c, input.ID, permissions); err != nil {
				return "", err
			}
			return input.Name, q.SetMachineKeyExpiry(ctx, queries.SetMachineKeyExpiryParams{PersonID: input.ID, ExpiresAt: expires})
		}) {
			s.Keys.Forget()
			c.Status(204)
		}
		return
	}
	var key MachineKey
	if s.SettingsChange(c, "Added a machine account", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		person, err := q.CreateMachine(ctx, queries.CreateMachineParams{Name: input.Name, Email: uuid.NewString() + "@machine.invalid"})
		if err != nil {
			return "", err
		}
		if err := q.CreateMachineRole(ctx, person); err != nil {
			return "", err
		}
		if err := setPermissions(ctx, q, c, person, permissions); err != nil {
			return "", err
		}
		key, err = newKey(ctx, q, c, person, expires)
		return input.Name, err
	}) {
		base.Created(c, "/api/settings/machines", key)
	}
}

// keyExpiry is the end of the day the key works until, or none. The tag checked the date.
func keyExpiry(day string) pgtype.Timestamptz {
	if day == "" {
		return pgtype.Timestamptz{}
	}
	at, _ := time.Parse(time.DateOnly, day)
	return pgtype.Timestamptz{Time: at.AddDate(0, 0, 1), Valid: true}
}

// setPermissions gives the machine's role what was ticked. Nobody gives more than they have.
func setPermissions(ctx context.Context, q *queries.Queries, c *gin.Context, id uuid.UUID, permissions []string) error {
	if !access.Covers(base.Me(c).Permissions, permissions) {
		return support.Kept("You can only give a machine account permissions that you have yourself.")
	}
	if err := q.ClearMachinePermissions(ctx, id); err != nil {
		return err
	}
	return q.FillMachinePermissions(ctx, queries.FillMachinePermissionsParams{ID: id, Permissions: permissions})
}

func newKey(ctx context.Context, q *queries.Queries, c *gin.Context, person uuid.UUID, expires pgtype.Timestamptz) (MachineKey, error) {
	id, key, hash := keys.New()
	err := q.SetMachineKey(ctx, queries.SetMachineKeyParams{KeyID: id, PersonID: person, SecretHash: hash, CreatedBy: base.Me(c).Name, ExpiresAt: expires})
	return MachineKey{ID: person, Key: key}, err
}

// mayUseMachine refuses a machine account that can do more than the person who asks, because its key opens all of that.
func mayUseMachine(ctx context.Context, q *queries.Queries, c *gin.Context, id uuid.UUID) error {
	permissions, err := q.MachinePermissions(ctx, id)
	if err == nil && !access.Covers(base.Me(c).Permissions, permissions) {
		err = support.Kept("This machine account can do things that you cannot, so you cannot change it.")
	}
	return err
}

// NewMachineKey replaces the key at once: the old one stops working.
func (s Handlers) NewMachineKey(c *gin.Context) {
	var input NewMachineKeyInput
	if !base.Bind(c, &input) {
		return
	}
	var key MachineKey
	if s.SettingsChange(c, "Made a new machine key", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if err := mayUseMachine(ctx, q, c, input.ID); err != nil {
			return "", err
		}
		name, err := q.MachineName(ctx, input.ID)
		if err == nil {
			key, err = newKey(ctx, q, c, input.ID, keyExpiry(input.ExpiresOn))
		}
		return name, err
	}) {
		s.Keys.Forget()
		c.JSON(200, key)
	}
}

// RemoveMachineKey leaves the account with no way in until it gets a new key.
func (s Handlers) RemoveMachineKey(c *gin.Context) {
	var input MachineInput
	if !base.Bind(c, &input) {
		return
	}
	if s.SettingsChange(c, "Removed a machine key", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if err := mayUseMachine(ctx, q, c, input.ID); err != nil {
			return "", err
		}
		name, err := q.MachineName(ctx, input.ID)
		if err == nil {
			_, err = q.RemoveMachineKey(ctx, input.ID)
		}
		return name, err
	}) {
		s.Keys.Forget()
		c.Status(204)
	}
}

// RemoveMachine deletes the account the way kam deletes any account, and its role and key with it.
func (s Handlers) RemoveMachine(c *gin.Context) {
	var input MachineInput
	if !base.Bind(c, &input) {
		return
	}
	if s.SettingsChange(c, "Removed a machine account", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if err := mayUseMachine(ctx, q, c, input.ID); err != nil {
			return "", err
		}
		name, err := q.RemoveMachine(ctx, input.ID)
		if err == nil {
			err = q.RemoveMachineRole(ctx, input.ID)
		}
		return name, err
	}) {
		s.Keys.Forget()
		c.Status(204)
	}
}

// SaveMachineInput is what SaveMachine reads.
type SaveMachineInput struct {
	ID          uuid.UUID `json:"id,omitzero" doc:"Only when changing one."`
	Name        string    `json:"name,omitempty" check:"required,max=120"`
	Permissions []string  `json:"permissions,omitempty" check:"max=40" doc:"What it may do in kam and in every project. Each brings what it needs."`
	ExpiresOn   string    `json:"expiresOn,omitempty" format:"date" doc:"The last day the key works. Empty: it never expires."`
}

// NewMachineKeyInput is what NewMachineKey reads.
type NewMachineKeyInput struct {
	ID        uuid.UUID `json:"id"`
	ExpiresOn string    `json:"expiresOn,omitempty" format:"date"`
}

// MachineInput names a machine account.
type MachineInput struct {
	ID uuid.UUID `json:"id"`
}

// MachineKey is a machine account's new key, shown once.
type MachineKey struct {
	ID  uuid.UUID `json:"id"`
	Key string    `json:"key"`
}
