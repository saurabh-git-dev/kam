package slack

import (
	"context"
	"fmt"
	"kam/internal/contracts/host"
	"kam/internal/contracts/kit/icon"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
	"log"
	"strings"

	"github.com/google/uuid"
)

// The work items an answer is about are shown as themselves under its words: one as its card with its buttons, two to
// five as one row each with Details and Edit, and when more match, a link to the rest in kam.

// itemCards are the cards of the work items an answer named that the person may still open, in its order, and the
// statuses of the one item when it is alone and they may change it.
func (h Service) itemCards(ctx context.Context, person uuid.UUID, keys []string) ([]host.Card, []host.State) {
	var cards []host.Card
	for _, key := range keys {
		found, err := h.as(person).Items.SearchItems(ctx, key)
		if err != nil {
			log.Printf("A work item of Pilot's answer could not be read for Slack: %v", err)
			continue
		}
		for _, card := range found {
			if fmt.Sprintf("%s-%d", card.ProjectKey, card.Number) == key {
				cards = append(cards, card)
				break
			}
		}
	}
	if len(cards) != 1 || !cards[0].CanEdit {
		return cards, nil
	}
	states, err := h.as(person).Items.BoardStates(ctx, cards[0].ProjectKey)
	if err != nil {
		log.Printf("The statuses of a work item could not be read for Slack: %v", err)
	}
	return cards, states
}

// itemBlocks show the cards, with how many more match than are shown.
func (h Service) itemBlocks(cards []host.Card, states []host.State, total int, session uuid.UUID, buttons bool) []support.H {
	if len(cards) == 1 && total <= 1 {
		return h.slackWorkItemCard(cards[0], false, states)
	}
	var blocks []support.H
	for _, card := range cards {
		key := fmt.Sprintf("%s-%d", card.ProjectKey, card.Number)
		facts := []string{icon.Prefixed(card.StateIcon, card.State)}
		if card.Priority != "" && card.Priority != "none" {
			facts = append(facts, strings.ToUpper(card.Priority[:1])+card.Priority[1:])
		}
		title := "*<" + h.slackWorkItemURL(card.ProjectKey, card.ID) + "|" + slackEscape(key+" · "+support.Cut(card.Title, 120)) + ">*"
		blocks = append(blocks, support.H{"type": "section", "text": support.H{"type": "mrkdwn", "verbatim": true,
			"text": title + "\n" + slackEscape(strings.Join(facts, " · "))}})
		if !buttons {
			continue
		}
		row := []support.H{Button(detailsAction, key, "Details")}
		if card.CanEdit {
			row = append(row, Button(updateAction, key, "Edit"))
		}
		blocks = append(blocks, support.H{"type": "actions", "elements": row})
	}
	if more := total - len(cards); more > 0 {
		link := h.plug.Origin + "/pilot/chats/" + session.String()
		blocks = append(blocks, support.H{"type": "context", "elements": []support.H{{"type": "mrkdwn",
			"text": fmt.Sprintf("And %d more. <%s|Open the list in %s>", more, link, product.Name)}}})
	}
	return blocks
}
