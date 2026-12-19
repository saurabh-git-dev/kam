package accounts

import (
	"context"
	"errors"
	"log"
	"slices"
	"strings"
	"time"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/auth"
	"kam/internal/core/accounts/queries"
	"kam/internal/core/base"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"kam/internal/platform/product"
)

// ForgotPassword sends a link to choose a new password. The answer is the same for every account, known or not, and it does
// not wait for the message, so the time tells nothing either.
func (s Handlers) ForgotPassword(c *gin.Context) {
	var input ForgotPasswordInput
	if !base.Bind(c, &input) {
		return
	}
	settings, err := s.Shared().InstanceSettings(c.Request.Context())
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	if s.Email == nil || !settings.PasswordLogin {
		base.Problem(c, base.NotFound, "")
		return
	}
	login := strings.ToLower(strings.TrimSpace(input.Login))
	if _, ok := s.attempt(c, "forgot", login); !ok {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if err := s.Service.SendReset(ctx, login); err != nil {
			log.Printf("A password link could not be sent: %v", err)
		}
	}()
	c.Status(204)
}

// ShowPasswordLink says whose password a link is for. The link comes in the body, which stays out of server logs.
func (s Handlers) ShowPasswordLink(c *gin.Context) {
	var input ShowPasswordLinkInput
	if !base.Bind(c, &input) {
		return
	}
	link, err := s.Queries.PasswordLink(c.Request.Context(), support.Digest(input.Token))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	st, err := s.Service.StepsOf(c.Request.Context(), link.ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, ShowPasswordLinkAnswer{Name: link.Name, Code: st.NeedsMoreForReset(link.ByEmail), App: slices.Contains(st.Usable(), StepApp)})
}

func (s Handlers) UsePasswordLink(c *gin.Context) {
	var input UsePasswordLinkInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if len(input.Password) < 12 || len(input.Password) > 1024 {
		problems = append(problems, base.FieldError{Pointer: "#/password", Detail: "Use at least 12 characters."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	// Hashing is slow on purpose, so only for a link that works.
	link, err := s.Queries.PasswordLink(ctx, support.Digest(input.Token))
	if err != nil {
		linkError(c, err)
		return
	}
	keep := uuid.Nil
	if token, _ := c.Cookie(product.Name + "_access"); token != "" {
		if me, err := s.Shared().SessionPerson(ctx, shared.SessionPersonParams{TokenHash: support.Digest(token), Web: true}); err == nil && me.ID == link.ID {
			keep = me.GrantID
		}
	}
	st, err := s.Service.StepsOf(ctx, link.ID)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		base.Refuse(c, base.FieldError{Pointer: "#/password", Detail: "Use at least 12 characters."})
		return
	}
	// A code by email would prove nothing here, so it has to be from the app or a recovery code. It is checked last, because it
	// works only once.
	if st.NeedsMoreForReset(link.ByEmail) && !s.checkCode(c, link.ID, st, CodeInput{Code: input.Code}) {
		return
	}
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		person, err := q.UsePasswordLink(ctx, support.Digest(input.Token))
		if err != nil {
			return err
		}
		if err := q.DropPasswordLinks(ctx, person); err != nil {
			return err
		}
		// Nobody may finish a sign-in that began with the old password.
		if err := q.DropSignInSteps(ctx, person); err != nil {
			return err
		}
		if err := q.SetPersonPassword(ctx, queries.SetPersonPasswordParams{ID: person, PasswordHash: hash}); err != nil {
			return err
		}
		// Someone who changes their own password while signed in stays signed in here. Everywhere else ends.
		if keep != uuid.Nil {
			return q.SignOutOthers(ctx, queries.SignOutOthersParams{ID: person, Keep: keep})
		}
		_, err = q.SignOutPerson(ctx, person)
		return err
	})
	if err != nil {
		linkError(c, err)
		return
	}
	if keep != uuid.Nil {
		c.JSON(200, UsePasswordLinkAnswer{SignedIn: true})
		return
	}
	c.Status(204)
}

func linkError(c *gin.Context, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		base.Problem(c, base.NotFound, "This link was used already or is too old. Ask for a new one.")
		return
	}
	base.Problem(c, base.Internal, "")
}

// ForgotPasswordInput is what ForgotPassword reads.
type ForgotPasswordInput struct {
	Login string `json:"login,omitempty" check:"max=4000"`
}

// ShowPasswordLinkInput is what ShowPasswordLink reads.
type ShowPasswordLinkInput struct {
	Token string `json:"token,omitempty" check:"max=4000"`
}

// UsePasswordLinkInput is what UsePasswordLink reads.
type UsePasswordLinkInput struct {
	Token    string `json:"token,omitempty" check:"max=4000"`
	Password string `json:"password,omitempty" check:"required,max=1024" doc:"12 to 1024 bytes."`
	Code     string `json:"code,omitempty" check:"max=4000" doc:"From the app, or a recovery code, when the link needs one."`
}

// ShowPasswordLinkAnswer is whose link it is, and whether choosing a password needs a code as well.
type ShowPasswordLinkAnswer struct {
	App  bool   `json:"app"`
	Code bool   `json:"code"`
	Name string `json:"name"`
}

// UsePasswordLinkAnswer is what UsePasswordLink answers.
type UsePasswordLinkAnswer struct {
	SignedIn bool `json:"signedIn"`
}
