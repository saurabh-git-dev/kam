package slack

import (
	"context"
	"kam/internal/contracts/host"
	"kam/internal/contracts/icon"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	StatusActionPrefix = "pilot_status:"
	AnywayAction       = "pilot_anyway"
)

func slackStatusSelect(key string, states []host.State) support.H {
	options := make([]support.H, 0, min(len(states), slackStaticOptionLimit+1))
	for _, state := range states[:min(len(states), slackStaticOptionLimit+1)] {
		options = append(options, Option(state.ID.String(), icon.Prefixed(state.Icon, state.Name)))
	}
	element := slackCreateChoiceInput(StatusActionPrefix+key, "status", options, false, false)["element"].(support.H)
	element["placeholder"] = kit.Plain("Change status")
	return element
}

func (h Hub) SaveCardStatus(ctx context.Context, account slackAccount, key string, number int64, state uuid.UUID, timestamp string, anyway bool) error {
	tx, err := h.BeginChange(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	actor, err := h.actor(ctx, tx, account.TeamID, account.SlackUserID)
	if err != nil {
		return err
	}
	item, err := h.items.WritableItem(ctx, tx, actor, key, number)
	if err != nil {
		return err
	}
	claimed, err := h.store.WithTx(tx).ClaimSlackItemAction(ctx, queries.ClaimSlackItemActionParams{TeamID: account.TeamID, ViewID: "status:" + account.SlackUserID + ":" + item.String() + ":" + timestamp})
	if err != nil || claimed == 0 {
		return err
	}
	count, err := h.edits.MoveItem(ctx, tx, actor, key, item, state, anyway)
	if err != nil {
		return err
	}
	if count != 1 {
		return pgx.ErrNoRows
	}
	return tx.Commit(ctx)
}

// BeginChange starts a transaction whose changes show as made in Slack.
func (h Hub) BeginChange(ctx context.Context) (pgx.Tx, error) {
	tx, err := h.plug.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.edits.MarkChange(ctx, tx); err != nil {
		_ = tx.Rollback(context.WithoutCancel(ctx))
		return nil, err
	}
	return tx, nil
}
