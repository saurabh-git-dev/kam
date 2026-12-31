package slack

import (
	"context"
	"errors"
	"net/http"

	"kam/internal/contracts/host"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// WorkspaceChange is a workspace to connect in place of the one kept, and what replacing it removes.
type WorkspaceChange struct {
	KeptTeam string `json:"keptTeam" check:"required" doc:"The name of the workspace that is kept."`
	NewTeam  string `json:"newTeam" check:"required" doc:"The name of the workspace to connect instead."`
	Threads  int64  `json:"threads" doc:"Slack threads linked to work items, which are unlinked unless their channel has stored messages."`
	Accounts int64  `json:"accounts" doc:"People's linked Slack accounts, which are removed."`
}

// KeptWorkspace is the workspace that was connected, kept with what was linked to it until it is connected again.
type KeptWorkspace struct {
	TeamName string `json:"teamName" check:"required"`
	Threads  int64  `json:"threads" doc:"Slack threads linked to work items."`
	Accounts int64  `json:"accounts" doc:"People's linked Slack accounts."`
}

type ReplaceWorkspaceInput struct {
	Replace bool `json:"replace" doc:"True connects the waiting install in place of the workspace kept, which removes its data; false drops the install."`
}

// makeRoom readies the unit of work for connecting the bot's workspace. The workspace kept stays when it is the same one. Another one
// is removed with what was linked to it only when replace is set; otherwise the answer says what that would remove.
// Its channels with stored messages are archived, and stay readable for their members.
func (s Service) makeRoom(ctx context.Context, work host.Tx, bot kit.BotIdentity, replace bool) (*WorkspaceChange, error) {
	tx := work.Tx()
	q := s.store.WithTx(tx)
	kept, err := q.LockSlackWorkspace(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil || kept.TeamID == bot.TeamID {
		return nil, err
	}
	if replace {
		if err := q.DeleteSlackConnection(ctx); err != nil {
			return nil, err
		}
		if err := notificationCore(s.plug).RemoveAllAccounts(ctx, tx); err != nil {
			return nil, err
		}
		return nil, work.Discussions().Archive(ctx)
	}
	threads, err := s.threads.Count(ctx)
	return &WorkspaceChange{KeptTeam: kept.TeamName, NewTeam: bot.TeamName, Threads: threads, Accounts: kept.Accounts}, err
}

// refuseChange answers that connecting another workspace needs a yes, with what it would remove.
func (s handlers) refuseChange(c *gin.Context, change *WorkspaceChange) {
	s.web.Problem(c, http.StatusConflict, "This "+product.Name+" was connected to "+change.KeptTeam+". Connecting "+
		change.NewTeam+" instead removes what was linked to it.", map[string]any{"workspaceChange": change})
}

// keptStatus adds to the answer the workspace kept while it is disconnected, and an install of another one that waits.
func (s handlers) keptStatus(ctx context.Context, answer *WorkspaceStatusAnswer) error {
	kept, err := s.store.KeptSlackWorkspace(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	threads, err := s.threads.Count(ctx)
	if err != nil {
		return err
	}
	if kept.DisconnectedAt.Valid {
		answer.Kept = &KeptWorkspace{TeamName: kept.TeamName, Threads: threads, Accounts: kept.Accounts}
	}
	held, err := s.store.HeldSlackInstall(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err == nil && held.TeamID != kept.TeamID {
		answer.Held = &WorkspaceChange{KeptTeam: kept.TeamName, NewTeam: held.TeamName, Threads: threads, Accounts: kept.Accounts}
	}
	return err
}

// DisconnectWorkspace keeps the workspace, people's linked accounts and the threads linked to work items, for when it
// is connected again. Its secrets go, and with them the app's settings and the sign-ins that were under way.
func (s handlers) DisconnectWorkspace(c *gin.Context) {
	if err := s.store.DisconnectSlackWorkspace(c.Request.Context()); err != nil {
		s.itemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// RemoveWorkspace removes the workspace with everything of it, and forgets the threads linked to work items. Its
// channels with stored messages are archived, and stay readable for their members.
func (s handlers) RemoveWorkspace(c *gin.Context) {
	ctx := c.Request.Context()
	err := s.plug.Host.InTx(ctx, func(work host.Tx) error {
		tx := work.Tx()
		err := s.store.WithTx(tx).DeleteSlackConnectionAndApp(ctx)
		if err == nil {
			err = notificationCore(s.plug).RemoveAllAccounts(ctx, tx)
		}
		if err == nil {
			err = work.Discussions().Archive(ctx)
		}
		return err
	})
	if err != nil {
		s.itemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ReplaceWorkspace answers an install that waits because it is of another workspace than the one kept.
func (s handlers) ReplaceWorkspace(c *gin.Context) {
	var input ReplaceWorkspaceInput
	problems, ok := s.web.Read(c, &input, 1024)
	if !ok || s.web.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	held, err := s.store.HeldSlackInstall(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		s.web.Problem(c, http.StatusConflict, "No install waits. Install the Slack app again.")
		return
	}
	if err == nil && !input.Replace {
		err = s.store.DropHeldSlackInstall(ctx)
	}
	if err == nil && input.Replace {
		app := queries.GetPendingSlackAppRow{ConfigID: held.ConfigID, AppID: held.AppID, ClientID: held.ClientID,
			SealedClientSecret: held.SealedClientSecret, SealedSigningSecret: held.SealedSigningSecret}
		_, err = s.SaveNewApp(ctx, app, kit.BotIdentity{TeamID: held.TeamID, TeamName: held.TeamName, BotID: held.BotID}, held.SealedToken, true)
	}
	if err != nil {
		s.itemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
