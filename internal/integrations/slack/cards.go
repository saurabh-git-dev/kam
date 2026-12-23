package slack

import (
	"context"
	"fmt"
	"strings"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/icon"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

func (h Hub) Lookup(ctx context.Context, team, member, search string) (string, []support.H, error) {
	items, err := h.searchItems(ctx, team, member, search)
	if err != nil {
		return "", nil, err
	}
	if len(items) == 0 {
		return "No matching work items available. Check your Slack account link in " + product.Name + " if you haven't linked it yet.", nil, nil
	}
	blocks := make([]support.H, 0, len(items)*6)
	var states []chat.State
	if len(items) == 1 && items[0].CanEdit && strings.HasPrefix(h.interactionURL(), "https://") {
		actor, err := h.actor(ctx, nil, team, member)
		if err != nil {
			return "", nil, err
		}
		states, err = h.core.BoardStates(ctx, nil, actor, items[0].ProjectKey)
		if err != nil {
			return "", nil, err
		}
	}
	for _, item := range items {
		if len(blocks) > 0 {
			blocks = append(blocks, support.H{"type": "divider"})
		}
		blocks = append(blocks, h.slackWorkItemCard(item, len(items) == 1, states)...)
	}
	if len(items) == 1 {
		item := items[0]
		return fmt.Sprintf("%s-%d · %s · %s", item.ProjectKey, item.Number, kit.Title(item.Title), icon.Prefixed(item.StateIcon, item.State)), blocks, nil
	}
	if strings.HasPrefix(h.interactionURL(), "https://") {
		blocks = append(blocks, support.H{"type": "actions", "elements": []support.H{Button("pilot_refresh", search, "Refresh results")}})
	}
	return product.Name + " work item results", blocks, nil
}

func (h Hub) slackWorkItemCard(item chat.Card, refresh bool, states []chat.State) []support.H {
	key := fmt.Sprintf("%s-%d", item.ProjectKey, item.Number)
	blocks := slackItemSummary{Key: key, Title: item.Title, State: item.State, StateGroup: item.StateGroup, StateIcon: item.StateIcon,
		Priority: item.Priority, Labels: item.Labels, Module: item.Module, Cycle: item.Cycle, Assignee: item.Assignee, Due: item.DueDate, Archived: item.Archived}.blocks()
	if description := kit.Preview(item.Description, 300); description != "" {
		blocks = append(blocks, support.H{"type": "section", "text": kit.Plain(description)})
	}
	if activity := slackActivityText(item.ActivityField, item.ActivityAuthor, icon.Prefixed(item.StateIcon, item.State)); activity != "" {
		blocks = append(blocks, slackActivityBlocks("Latest activity", item.ActivityAuthor, activity, item.ActivityAt, item.ActivityExcerpt, new(bool))...)
	}
	if strings.HasPrefix(h.interactionURL(), "https://") {
		details := Button("pilot_details", key, "Details")
		details["style"] = "primary"
		actions := []support.H{details}
		if item.CanEdit {
			actions = append(actions, Button("pilot_update", key, "Edit"),
				Button("pilot_comment", key, "Comment"))
		}
		if refresh {
			actions = append(actions, Button("pilot_refresh", key, "Refresh"))
		}
		actionBlock := support.H{"type": "actions", "elements": actions}
		if refresh {
			actionBlock["block_id"] = cardBlock
		}
		if len(states) > 1 && states[0].CanEdit {
			actionBlock["block_id"] = cardStatusBlock
			actionBlock["elements"] = append(actions, slackStatusSelect(key, states))
		}
		blocks = append(blocks, actionBlock)
	}
	return append(blocks, h.slackOpenLink(item.ProjectKey, item.ID))
}

func slackActivityText(field, author, state string) string {
	if field == "" {
		return ""
	}
	actor := support.Cut(author, 100)
	if actor == "" {
		actor = "An " + product.Name + " member"
	}
	var action string
	switch field {
	case "created":
		action = "created this work item"
	case "state":
		action = "changed the status"
		if state != "" {
			action += " to " + support.Cut(state, 150)
		}
	case "comment":
		action = "commented"
	case "merge":
		return "Merged, but other work still blocks this"
	case "blocked":
		action = "changed what blocks this"
	case "unblocked":
		action = "removed the last blocker"
	case "reminder":
		action = "reminded the people assigned of the due date"
	case "assignee":
		action = "changed the assignee"
	case "also assigned":
		action = "changed who else is assigned"
	case "due date":
		action = "changed the due date"
	case "start date":
		action = "changed the start date"
	case "archive":
		action = "archived or restored this"
	case "moved":
		action = "moved this to another project"
	case "module":
		action = "changed the module"
	case "cycle":
		action = "changed the cycle"
	case "priority":
		action = "changed the priority"
	case "type":
		action = "changed the work-item type"
	case "title":
		action = "changed the title"
	case "description":
		action = "edited the description"
	case "label":
		action = "changed the labels"
	default:
		action = "updated this work item"
		if name, own := strings.CutPrefix(field, "field:"); own {
			action = "changed " + support.Cut(name, 40)
		}
	}
	return actor + " " + action
}
