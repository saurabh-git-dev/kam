package slack

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"kam/internal/contracts/host"
	"log"
	"net/http"
	"strings"
	"time"

	"kam/internal/contracts/provider"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/oauth2"
)

func (s handlers) ConfigureSignIn(c *gin.Context) {
	var input ConfigureSignInInput
	problems, ok := s.web.Read(c, &input, 4096)
	if !ok {
		return
	}
	client := strings.TrimSpace(input.ClientID)
	secret := strings.TrimSpace(input.ClientSecret)
	if !ClientID.MatchString(client) || len(client) > 128 {
		problems = append(problems, provider.FieldError{Pointer: "#/clientId", Detail: "Enter the Client ID, which is two numbers joined by a dot."})
	}
	if secret == "" || len(secret) > 512 || strings.ContainsAny(secret, " \t\r\n") {
		problems = append(problems, provider.FieldError{Pointer: "#/clientSecret", Detail: "Copy the full Client Secret from Basic Information in Slack."})
	}
	if s.web.Refuse(c, problems...) {
		return
	}
	updated, err := s.store.SaveSlackSignInConfig(c.Request.Context(), queries.SaveSlackSignInConfigParams{
		ClientID:           client,
		SealedClientSecret: s.seal(secret, SignInScope),
	})
	if err != nil {
		s.itemError(c, err)
		return
	}
	if updated == 0 {
		s.web.Problem(c, http.StatusConflict, "")
		return
	}
	c.Status(http.StatusNoContent)
}

func (s handlers) StartSignIn(c *gin.Context) {
	ctx := c.Request.Context()
	actor := s.web.Me(c)
	config, err := s.store.GetSlackSignInConfig(ctx)
	if err != nil {
		s.itemError(c, err)
		return
	}
	var input StartSignInInput
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 2048))
	if err := decoder.Decode(&input); err != nil && !errors.Is(err, io.EOF) {
		s.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	if !s.web.Checked(c, &input) {
		return
	}
	var expectedMember string
	if input.ConnectToken != "" {
		expectedMember, err = s.ConnectMember(input.ConnectToken, config.TeamID)
		if err != nil {
			s.web.Problem(c, http.StatusUnprocessableEntity, "")
			return
		}
	}
	state, nonce := s.web.LinkState(support.Token(), input.From), support.Token()
	stored, err := s.store.StartSlackSignIn(ctx, queries.StartSlackSignInParams{
		PersonID: actor.ID, ConfigID: config.ConfigID, StateHash: support.Digest(state), Nonce: nonce, ExpectedSlackUserID: expectedMember,
	})
	if err != nil {
		s.itemError(c, err)
		return
	}
	if stored == 0 {
		s.web.Problem(c, http.StatusConflict, "")
		return
	}
	oauth := OAuthConfig(config.ClientID, "", s.SignInRedirect())
	c.JSON(http.StatusOK, provider.AuthorizeAnswer{AuthorizeURL: oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.SetAuthURLParam("team", config.TeamID))})
}

func (s handlers) FinishSignIn(c *gin.Context) {
	actor := s.web.Me(c)
	code, state := c.Query("code"), c.Query("state")
	redirect := s.web.LinkReturn(state, settingsPage)
	fail := func(stage string) {
		log.Printf("Slack sign-in failed: %s", stage)
		s.plug.SaveError(c.Request.Context(), "Linking an account", errors.New(stage))
		c.Redirect(http.StatusSeeOther, redirect+"?slackSignIn=failed#slack-account")
	}
	if len(state) >= 32 && len(state) <= 128 && s.finishSlackInstall(c) {
		return
	}
	if code == "" || len(code) > 1024 || len(state) < 32 || len(state) > 128 {
		fail("missing authorization code or state")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	stateHash := support.Digest(state)
	flow, err := s.store.GetSlackSignInState(ctx, queries.GetSlackSignInStateParams{
		PersonID: actor.ID, StateHash: stateHash,
	})
	if err != nil {
		fail("sign-in state unavailable")
		return
	}
	config, err := s.store.GetSlackSignInConfig(ctx)
	if err != nil || config.ConfigID != flow.ConfigID {
		fail("sign-in configuration changed")
		return
	}
	secret, err := s.open(config.SealedClientSecret, SignInScope)
	if err != nil {
		fail("sign-in credentials unavailable")
		return
	}
	oauth := OAuthConfig(config.ClientID, string(secret), s.SignInRedirect())
	token, err := oauth.Exchange(context.WithValue(ctx, oauth2.HTTPClient, kit.Client), code)
	if err != nil {
		fail("Slack code exchange rejected")
		return
	}
	raw, _ := token.Extra("id_token").(string)
	verifier := oidc.NewVerifier(OIDCIssuer, OIDCKeys, &oidc.Config{ClientID: config.ClientID, SupportedSigningAlgs: []string{oidc.RS256}})
	member, err := VerifySignInIdentity(ctx, verifier, raw, flow.Nonce, config.TeamID)
	if err != nil {
		fail("Slack identity verification rejected")
		return
	}
	if flow.ExpectedSlackUserID != "" && member != flow.ExpectedSlackUserID {
		c.Redirect(http.StatusSeeOther, redirect+"?slackSignIn=mismatch#slack-account")
		return
	}
	err = s.plug.Host.InTx(ctx, func(work host.Tx) error {
		link, err := s.store.WithTx(work.Tx()).FinishSlackSignIn(ctx, queries.FinishSlackSignInParams{
			PersonID: actor.ID, StateHash: stateHash, ConfigID: flow.ConfigID, SlackUserID: member,
		})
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
		c.Redirect(http.StatusSeeOther, redirect+"#slack-account")
	case errors.As(err, &conflict) && conflict.Code == "23505":
		c.Redirect(http.StatusSeeOther, redirect+"?slackSignIn=conflict#slack-account")
	default:
		fail("could not save the account link")
	}
}

type ConfigureSignInInput struct {
	ClientID     string `json:"clientId,omitempty" check:"required,max=1000" doc:"Two numbers joined by a dot."`
	ClientSecret string `json:"clientSecret,omitempty" check:"required,max=1000" doc:"Up to 512 characters without spaces."`
}

type FinishSignInQuery struct {
	Code  string `json:"code,omitempty"`
	Error string `json:"error,omitempty"`
	State string `json:"state,omitempty"`
}

// The body is optional; connectToken comes from a /pilot connect link.
type StartSignInInput struct {
	ConnectToken string `json:"connectToken,omitempty" check:"max=2048"`
	From         string `json:"from,omitempty" enum:"accounts,integration"`
}

var errSlackConnectGrant = errors.New("invalid or expired Slack connect link")

// slackConnectGrant is what a connect link that the bot gives in Slack holds, sealed with ConnectScope (AccountPrompt).
type slackConnectGrant struct {
	Team      string `json:"team"`
	User      string `json:"user"`
	ExpiresAt int64  `json:"expiresAt"`
}

// ConnectMember opens a connect link: the Slack member it is for, when it is whole, current and of this workspace.
func (s Service) ConnectMember(token, team string) (string, error) {
	if len(token) == 0 || len(token) > 1024 {
		return "", errSlackConnectGrant
	}
	sealed, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return "", errSlackConnectGrant
	}
	clear, err := s.open(sealed, ConnectScope)
	var grant slackConnectGrant
	if err != nil || json.Unmarshal(clear, &grant) != nil || grant.ExpiresAt <= time.Now().Unix() || grant.Team != team || !kit.MemberID.MatchString(grant.User) {
		return "", errSlackConnectGrant
	}
	return grant.User, nil
}
