package accounts

import (
	"strings"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/auth"
	"kam/internal/core/access"
	"kam/internal/core/accounts/queries"
	"kam/internal/core/base"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// SetupRoot makes the first account. It needs the code from the server log.
func (s Handlers) SetupRoot(c *gin.Context) {
	var input SetupRootInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	who := base.PersonInput{Name: input.Name, Email: input.Email}
	problems = append(problems, who.Problems()...)
	if len(input.Password) < 12 || len(input.Password) > 1024 {
		problems = append(problems, base.FieldError{Pointer: "#/password", Detail: "Use a password of at least 12 characters."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	if _, ok := s.attempt(c, "setup", ""); !ok {
		return
	}
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		base.Refuse(c, base.FieldError{Pointer: "#/password", Detail: "Use a password of at least 12 characters."})
		return
	}
	ctx := c.Request.Context()
	var id uuid.UUID
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		// Locks the settings, so two people cannot both become the first Root.
		matches, err := q.SetupCodeMatches(ctx, support.Digest(strings.TrimSpace(input.Code)))
		if err != nil {
			return err
		}
		settings, err := s.Shared().WithTx(tx).InstanceSettings(ctx)
		if err != nil {
			return err
		}
		if !matches || settings.HasRoot {
			return support.Kept("That setup code is not right. Use the newest one in the server log.")
		}
		if id, err = q.CreatePerson(ctx, queries.CreatePersonParams{Name: who.Name, Email: who.Email}); err != nil {
			return err
		}
		if err := q.SetPersonPassword(ctx, queries.SetPersonPasswordParams{ID: id, PasswordHash: hash}); err != nil {
			return err
		}
		if _, err := q.SetRole(ctx, queries.SetRoleParams{PersonID: id, Role: access.RootRole}); err != nil {
			return err
		}
		if err := q.SetSetupCode(ctx, nil); err != nil {
			return err
		}
		return s.Shared().WithTx(tx).AddHistory(ctx, shared.AddHistoryParams{ActorID: support.Maybe(id), Action: "Set up " + product.Name})
	})
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	s.afterPassword(c, id)
}

// SetupRootInput is what SetupRoot reads.
type SetupRootInput struct {
	Code     string `json:"code,omitempty" check:"max=4000" doc:"The setup code from the server log."`
	Name     string `json:"name,omitempty" check:"required,max=120"`
	Email    string `json:"email,omitempty" check:"required,max=4000"`
	Password string `json:"password,omitempty" check:"required,max=1024" doc:"12 to 1024 bytes."`
}
