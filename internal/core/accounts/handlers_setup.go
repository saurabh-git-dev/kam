package accounts

import (
	"time"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/points/auth"
	"kam/internal/core/access"
	"kam/internal/core/accounts/queries"
	"kam/internal/core/base"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ShowSetup says how this kam is set up now. The page shows what the server decided.
func (s Handlers) ShowSetup(c *gin.Context) {
	is, err := s.Service.setupAccess(c.Request.Context(), s.DB)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	answer := ShowSetupAnswer{Access: is.Access, Fresh: is.Fresh}
	if is.Access == setupOpen {
		answer.OpenUntil = &is.Until
	}
	c.JSON(200, answer)
}

// SetupRoot makes the first account, for whoever may set up this kam now.
func (s Handlers) SetupRoot(c *gin.Context) {
	var input SetupRootInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	who := base.PersonInput{Name: input.Name, Email: input.Email}
	problems = append(problems, who.Problems()...)
	if len(input.Password) < MinPassword || len(input.Password) > MaxPassword {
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
		is, err := s.Service.maySetUp(ctx, tx, input.Code)
		if err != nil {
			return err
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
		if err := q.FinishSetup(ctx, is.Fresh); err != nil {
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

type ShowSetupAnswer struct {
	Access    string     `json:"access" doc:"open, code, locked or closed. It is closed once someone can sign in as Root."`
	Fresh     bool       `json:"fresh" doc:"Whether this kam never had an account."`
	OpenUntil *time.Time `json:"openUntil,omitempty" doc:"Until when an open setup needs no code."`
}

type SetupRootInput struct {
	Code     string `json:"code,omitempty" check:"max=4000" doc:"The setup code from the server log, when GET /api/auth/setup says that it is needed."`
	Name     string `json:"name,omitempty" check:"required,max=120"`
	Email    string `json:"email,omitempty" check:"required,max=4000"`
	Password string `json:"password,omitempty" check:"required,max=1024" doc:"12 to 1024 bytes."`
}
