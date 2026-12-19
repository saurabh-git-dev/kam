package slack

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/provider"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// Reactions on comments that are messages of tracked threads go both ways. Pilot puts a reaction made in kam on the
// message, once for everyone in kam, and takes it off when nobody in kam has it any more. A reaction in Slack becomes
// the reaction of the person whose Slack account made it.

// reactionLeftAlone are the answers of Slack that leave nothing to do: already so, or the message is gone.
var reactionLeftAlone = []kit.APIError{"already_reacted", "no_reaction", "message_not_found", "channel_not_found", "not_in_channel", "is_archived"}

func reacted(p *provider.Plug) func(ctx context.Context, reaction chat.Reaction) error {
	return func(ctx context.Context, reaction chat.Reaction) error {
		name, ok := slackName(reaction.Emoji)
		if !ok || !reaction.Added && reaction.MadeHere > 0 {
			return nil
		}
		h := Bind(p)
		messages, err := h.store.SlackMessagesOfComment(ctx, reaction.Comment)
		if err != nil || len(messages) == 0 {
			return err
		}
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		method := "reactions.add"
		if !reaction.Added {
			method = "reactions.remove"
		}
		for _, message := range messages {
			token, err := h.open(message.EncryptedToken, TokenScope)
			if err != nil {
				return err
			}
			err = kit.Call(ctx, kit.Client, string(token), http.MethodPost, method,
				support.H{"channel": message.ChannelID, "timestamp": message.MessageTs, "name": name}, nil)
			var answer kit.APIError
			if err != nil && !(errors.As(err, &answer) && slices.Contains(reactionLeftAlone, answer)) {
				return err
			}
		}
		return nil
	}
}

// slackReaction is a reaction_added or reaction_removed event, of a member on a message.
type slackReaction struct {
	Team, Member, Name, Channel, Message string
	Added                                bool
}

// reaction keeps a reaction made in Slack on the message of a comment. Anything else, and anyone kam does not know or
// who may not read the item, is left alone.
func (h handlers) reaction(c *gin.Context, ctx context.Context, r slackReaction) {
	if !ChannelID.MatchString(r.Channel) || !MessageTS.MatchString(r.Message) || r.Name == "" || len(r.Name) > 100 {
		c.Status(http.StatusOK)
		return
	}
	tx, err := h.BeginChange(ctx)
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	comment, err := h.store.WithTx(tx).SlackCommentOfMessage(ctx, queries.SlackCommentOfMessageParams{TeamID: r.Team, ChannelID: r.Channel, MessageTs: r.Message})
	if err == nil {
		person, found := h.actor(ctx, tx, r.Team, r.Member)
		if err = found; err == nil {
			_, err = h.core.React(ctx, tx, person, comment, emojiFromSlack(r.Name), r.Added)
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		c.Status(http.StatusOK)
		return
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	c.Status(http.StatusOK)
}
