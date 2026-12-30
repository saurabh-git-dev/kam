package slack

import (
	"context"
	"errors"
	"kam/internal/contracts/host"
	"kam/internal/contracts/kit/icon"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
	err := h.slackChange(ctx, func(work host.Work) error {
		tx := work.Tx()
		actor, err := h.actor(ctx, tx, account.TeamID, account.SlackUserID)
		if err != nil {
			return err
		}
		item, err := h.as(actor).Items.WritableItem(ctx, tx, key, number)
		if err != nil {
			return err
		}
		claimed, err := h.store.WithTx(tx).ClaimSlackItemAction(ctx, queries.ClaimSlackItemActionParams{TeamID: account.TeamID, ViewID: "status:" + account.SlackUserID + ":" + item.String() + ":" + timestamp})
		if err != nil {
			return err
		}
		if claimed == 0 {
			return errAnswered
		}
		count, err := h.as(actor).Edits.MoveItem(ctx, tx, key, item, state, anyway)
		if err != nil {
			return err
		}
		if count != 1 {
			return pgx.ErrNoRows
		}
		return nil
	})
	if errors.Is(err, errAnswered) {
		return nil
	}
	return err
}

// slackChange runs fn as one unit of work whose changes show as made in Slack.
func (h Hub) slackChange(ctx context.Context, fn func(work host.Work) error) error {
	return h.plug.Host.Do(ctx, func(work host.Work) error {
		if err := h.edits.MarkChange(ctx, work.Tx()); err != nil {
			return err
		}
		return fn(work)
	})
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

// errAnswered rolls a unit of work back whose answer is already chosen, and is not a failure.
var errAnswered = errors.New("answered without saving")
