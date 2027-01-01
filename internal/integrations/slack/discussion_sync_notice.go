package slack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/contracts/kit/icon"
	"kam/internal/contracts/points/discussion"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The notice that a channel or a thread is synced: one line everyone there sees, with a button that turns sync off
// and changes the notice itself.

const syncOffAction = "sync:off"

// syncOffLife is how long the button of a notice works.
const syncOffLife = 7 * 24 * time.Hour

// syncOff is what the button carries: the work item a thread is synced to, none for a whole channel, and when the
// button stops working.
type syncOff struct {
	Item  string `json:"i,omitempty"`
	Until int64  `json:"u"`
}

// syncedThread is a thread that a change just synced to a work item, to say so there once the change is stored.
type syncedThread struct {
	Item   string
	Source ThreadSource
	Actor  uuid.UUID
}

// showSyncNotice posts the notice that the place is synced, or changes that notice into one that it no longer is.
// Without the notice's message there is nothing to change, and nothing new is posted.
func (h Service) showSyncNotice(ctx context.Context, place host.DiscussionPlace, notice discussion.Notice) error {
	notice.ActorName = support.Cut(notice.ActorName, 100)
	text := notice.Text()
	method, message := "chat.postMessage", support.H{"channel": place.Channel, "text": slackEscape(text)}
	blocks := []support.H{textSection(text)}
	switch {
	case notice.On:
		message["unfurl_links"], message["unfurl_media"] = false, false
		if place.Thread != "" {
			message["thread_ts"] = place.Thread
		}
		if strings.HasPrefix(h.interactionURL(), "https://") {
			value := syncOff{Until: lasts(time.Now(), syncOffLife)}
			if notice.ProjectKey != "" {
				value.Item = fmt.Sprintf("%s-%d", notice.ProjectKey, notice.Number)
			}
			raw, _ := json.Marshal(value) // Plain fields always marshal.
			blocks = append(blocks, support.H{"type": "actions", "elements": []support.H{Button(syncOffAction, string(raw), "Turn off")}})
		}
	case place.Message == "":
		return nil
	default:
		method, message["ts"] = "chat.update", place.Message
	}
	message["blocks"] = blocks
	token, err := Bot{Service: h}.botToken(ctx)
	if err != nil {
		return err
	}
	err = kit.Call(ctx, kit.Client, token, http.MethodPost, method, message, nil)
	if slackThreadGone(err) {
		return nil // Nobody is left there to tell, or the notice is gone.
	}
	return err
}

// announceSynced says in a thread that it is synced to a work item, and by whom, once that is committed: Slack sends
// the notice back as a message of the thread, which is stored only when the thread is synced by then. The thread is
// synced whether or not the notice could be posted, and a request that ran out of time still posts it.
func (h Service) announceSynced(ctx context.Context, synced *syncedThread) {
	if synced == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	key, number := h.ParseWorkKey(synced.Item)
	names, err := h.people.Names(ctx, []uuid.UUID{synced.Actor})
	if err == nil && len(names) == 1 {
		err = h.showSyncNotice(ctx, synced.Source.place(), discussion.Notice{About: discussion.NoticeSync, On: true, ActorName: names[0].Name, ProjectKey: key, Number: number})
	}
	if err != nil {
		log.Printf("The notice that a Slack thread is synced to %s could not be posted: %v", synced.Item, err)
	}
}

// turnSyncOff is a press of Turn off under a notice. It stops the sync the notice is about, and the notice becomes
// one that says so, without its button. Whoever may not stop it is told so alone.
func (h handlers) turnSyncOff(c *gin.Context, ctx context.Context, account slackAccount, payload InteractionPayload) {
	var value syncOff
	back := CardResponseURL(payload.ResponseURL, account.TeamID)
	source := ThreadSource{Channel: payload.Channel.ID, Thread: payload.Message.ThreadTS}
	if json.Unmarshal([]byte(payload.Actions[0].Value), &value) != nil || back == nil || !ChannelID.MatchString(source.Channel) || value.Item != "" && !source.Valid() {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	var message support.H
	if expired(value.Until, time.Now()) {
		message = expiredButtons(payload)
	} else {
		name, refusal, err := h.stopSync(ctx, account, source, value.Item)
		if err != nil {
			log.Printf("Turning sync off from Slack failed: %v", err)
			refusal = product.Name + " is unavailable. Try again shortly."
		}
		if refusal != "" {
			message = support.H{"response_type": "ephemeral", "replace_original": false, "text": icon.Problem.Mark(refusal)}
		} else {
			text := discussion.Notice{About: discussion.NoticeSync, ActorName: support.Cut(name, 100)}.Text()
			message = support.H{"replace_original": true, "text": slackEscape(text), "blocks": []support.H{textSection(text)}}
		}
	}
	if err := ReplaceCard(ctx, kit.Client, back, message); err != nil {
		log.Printf("The answer to Turn off under a Slack sync notice could not be sent: %v", err)
	}
	c.Status(http.StatusOK)
}

// stopSync stops storing a whole channel, or with an item the thread's sync to it, as the person of the account may.
// It answers their name, or why they may not in words for them.
func (h Service) stopSync(ctx context.Context, account slackAccount, source ThreadSource, item string) (name, refusal string, err error) {
	err = h.plug.Host.InTx(ctx, func(work host.Tx) error {
		sender, err := h.senderInTx(ctx, work, account.TeamID, account.SlackUserID)
		if errors.Is(err, pgx.ErrNoRows) {
			refusal = ErrLinkedActor.Error()
			return nil
		}
		if err != nil {
			return err
		}
		acting := work.As(sender.ID)
		if item == "" {
			_, err = acting.Discussions.StopSync(ctx, source.Channel)
			if errors.Is(err, pgx.ErrNoRows) {
				refusal, err = "Only someone who manages discussions in "+product.Name+" can turn this off.", nil
			}
		} else {
			key, number := h.ParseWorkKey(item)
			var id uuid.UUID
			if id, err = acting.Items.WritableItem(ctx, key, number); err == nil {
				_, err = acting.Discussions.Unlink(ctx, id, source.place())
			}
			if errors.Is(err, pgx.ErrNoRows) {
				refusal, err = "Only someone who can edit "+item+" can turn this off.", nil
			}
		}
		if err != nil || refusal != "" {
			return err
		}
		names, err := work.People().Names(ctx, []uuid.UUID{sender.ID})
		if err == nil && len(names) == 1 {
			name = names[0].Name
		}
		return err
	})
	return name, refusal, err
}
