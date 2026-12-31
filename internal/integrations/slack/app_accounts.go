package slack

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"kam/internal/contracts/host"
	"net/http"
	"strings"
	"time"

	"kam/internal/contracts/provider"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// RemovePerson removes, in core's transaction, the Slack account of a person whose account is deleted, and what they had
// started: linking an account, signing in and installing the app.
func (Provider) RemovePerson(ctx context.Context, p *provider.Plug, tx pgx.Tx, person uuid.UUID) error {
	if err := queries.New(tx).DeleteSlackPerson(ctx, person); err != nil {
		return err
	}
	return notificationCore(p).SetAccount(ctx, tx, person, false)
}

func (s handlers) AccountStatus(c *gin.Context) {
	actor := s.web.Me(c)
	status, err := s.store.GetSlackAccountStatus(c.Request.Context(), actor.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusOK, AccountStatusAnswer{})
		return
	}
	if err != nil {
		s.itemError(c, err)
		return
	}
	commands, err := readCommands(c.Request.Context(), s.store)
	if err != nil {
		s.itemError(c, err)
		return
	}
	c.JSON(http.StatusOK, AccountStatusAnswer{
		Available: true, CodePending: status.CodePending, MemberID: status.SlackUserID, Notifications: status.Notify,
		SignInReady: status.SignInReady, Command: commands.Current, TeamID: status.TeamID, TeamName: status.TeamName,
	})
}

func (s handlers) StartAccountLink(c *gin.Context) {
	var input StartAccountLinkInput
	problems, ok := s.web.Read(c, &input, 4096)
	if !ok {
		return
	}
	member := strings.TrimSpace(input.MemberID)
	if !kit.MemberID.MatchString(member) {
		problems = append(problems, provider.FieldError{Pointer: "#/memberId", Detail: "Enter your member ID from your Slack profile, such as U012AB3CD."})
	}
	if s.web.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	actor := s.web.Me(c)
	connection, err := s.store.GetSlackWorkspaceConnection(ctx)
	if err != nil {
		s.itemError(c, err)
		return
	}
	token, err := s.open(connection.SealedToken, TokenScope)
	if err != nil {
		s.web.Problem(c, http.StatusInternalServerError, "")
		return
	}
	var randomCode [8]byte
	rand.Read(randomCode[:])
	code := strings.ToUpper(hex.EncodeToString(randomCode[:]))
	stored, err := s.store.StartSlackAccountChallenge(ctx, queries.StartSlackAccountChallengeParams{
		PersonID: actor.ID, SlackUserID: member, CodeHash: support.Digest(code), SealedToken: connection.SealedToken,
	})
	if err != nil {
		s.itemError(c, err)
		return
	}
	if stored == 0 {
		s.web.Problem(c, http.StatusTooManyRequests, "")
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	err = SendLinkCode(ctx, kit.Client, string(token), connection.TeamID, member, code)
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.Is(err, kit.APIError("missing_scope")):
		s.web.Problem(c, http.StatusFailedDependency, "")
	case errors.Is(err, kit.ErrMember), errors.Is(err, kit.APIError("user_not_found")):
		s.web.Problem(c, http.StatusUnprocessableEntity, "")
	default:
		s.web.Problem(c, http.StatusBadGateway, "")
	}
}

func (s handlers) ConfirmAccountLink(c *gin.Context) {
	var input ConfirmAccountLinkInput
	problems, ok := s.web.Read(c, &input, 4096)
	if !ok {
		return
	}
	code := strings.ToUpper(strings.TrimSpace(input.Code))
	if _, err := hex.DecodeString(code); err != nil || len(code) != 16 {
		problems = append(problems, provider.FieldError{Pointer: "#/code", Detail: "Enter the 16-character code that " + product.Name + " sent you in Slack."})
	}
	if s.web.Refuse(c, problems...) {
		return
	}
	actor := s.web.Me(c)
	ctx := c.Request.Context()
	err := s.plug.Host.InTx(ctx, func(work host.Tx) error {
		link, err := s.store.WithTx(work.Tx()).LinkSlackAccount(ctx, queries.LinkSlackAccountParams{PersonID: actor.ID, CodeHash: support.Digest(code)})
		if err != nil {
			return err
		}
		if err := notificationCore(s.plug).SetAccount(ctx, work.Tx(), actor.ID, link.Notify); err != nil {
			return err
		}
		return setAccountOwner(ctx, work, link.TeamID, link.SlackUserID, actor.ID)
	})
	var conflict *pgconn.PgError
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.Is(err, pgx.ErrNoRows):
		s.web.Problem(c, http.StatusUnprocessableEntity, "")
	case errors.As(err, &conflict) && conflict.Code == "23505":
		s.web.Problem(c, http.StatusConflict, "")
	default:
		s.itemError(c, err)
	}
}

func (s handlers) UnlinkAccount(c *gin.Context) {
	actor := s.web.Me(c)
	ctx := c.Request.Context()
	err := s.plug.Host.InTx(ctx, func(work host.Tx) error {
		unlinked, err := s.store.WithTx(work.Tx()).UnlinkSlackAccount(ctx, actor.ID)
		if err != nil {
			return err
		}
		for _, account := range unlinked {
			if err := unsetAccountOwner(ctx, work, account.TeamID, account.SlackUserID); err != nil {
				return err
			}
		}
		return notificationCore(s.plug).SetAccount(ctx, work.Tx(), actor.ID, false)
	})
	if err != nil {
		s.itemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type StartAccountLinkInput struct {
	MemberID string `json:"memberId,omitempty" check:"required,max=200" doc:"A Slack member ID, such as U012AB3CD."`
}

type ConfirmAccountLinkInput struct {
	Code string `json:"code,omitempty" check:"required,max=200" doc:"The 16 hexadecimal characters the Slack app sent."`
}

type AccountStatusAnswer struct {
	Available     bool    `json:"available"`
	CodePending   bool    `json:"codePending,omitempty"`
	Command       string  `json:"command,omitempty" doc:"The app's slash command in Slack, with its /."`
	MemberID      *string `json:"memberId,omitempty"`
	Notifications bool    `json:"notifications,omitempty"`
	SignInReady   bool    `json:"signInReady,omitempty"`
	TeamID        string  `json:"teamId,omitempty"`
	TeamName      string  `json:"teamName,omitempty"`
}
