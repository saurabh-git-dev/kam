package slack

import (
	"context"
	"fmt"
	"kam/internal/contracts/host"
	"kam/internal/contracts/kit/icon"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
	"net/url"
	"strings"

	"github.com/google/uuid"
)

const slackDetailsListLimit = 5

func (h Service) slackDetailsView(ctx context.Context, key string, number int64, actor uuid.UUID, item host.Item) (support.H, error) {
	details, err := h.as(actor).Items.Details(ctx, key, item.ID)
	if err != nil {
		return nil, err
	}
	links, relations, attachments, children, history := details.Links, details.Relations, details.Files, details.Children, details.Activity

	blocks := slackContextSummary(key, number, item).blocks()
	if description := strings.TrimSpace(item.Description); description != "" {
		blocks = appendSlackDetailGroup(blocks, "Description")
		blocks = append(blocks, kit.Description(description)...)
	}
	blocks = appendSlackDetailsActivity(blocks, history)

	if item.ParentID.Valid || len(children) > 0 || len(relations) > 0 {
		blocks = appendSlackDetailGroup(blocks, "Related work")
		if item.ParentID.Valid {
			blocks = append(blocks, kit.RichBlock(kit.Row(kit.Bold("Parent  "),
				kit.Link(h.slackWorkItemURL(key, item.ParentID.Bytes), fmt.Sprintf("%s-%d", key, item.ParentNumber)))))
		}
		if len(children) > 0 {
			var rows []support.H
			for _, child := range children[:min(len(children), slackDetailsListLimit)] {
				row := []support.H{kit.Link(h.slackWorkItemURL(key, child.ID), fmt.Sprintf("%s-%d · %s", key, child.Number, kit.Title(child.Title))), kit.CardText("  ")}
				rows = append(rows, kit.Row(append(row, slackStateChip(child.State, child.StateGroup, child.StateIcon)...)...))
			}
			blocks = appendSlackDetailList(blocks, "Sub-items", rows, int(children[0].Total))
		}
		if len(relations) > 0 {
			var rows []support.H
			for _, relation := range relations[:min(len(relations), slackDetailsListLimit)] {
				rows = append(rows, kit.Row(kit.Link(h.slackWorkItemURL(relation.OtherKey, relation.OtherID), fmt.Sprintf("%s-%d · %s", relation.OtherKey, relation.Number, kit.Title(relation.Title))),
					kit.CardText("  "), kit.Tag(slackRelationLabel(relation.Kind, relation.Outgoing), "indigo")))
			}
			blocks = appendSlackDetailList(blocks, "Relationships", rows, len(relations))
		}
	}
	if len(links) > 0 || len(attachments) > 0 {
		blocks = appendSlackDetailGroup(blocks, "Links & files")
		if len(links) > 0 {
			var rows []support.H
			for _, link := range links[:min(len(links), slackDetailsListLimit)] {
				rows = append(rows, kit.Row(kit.Link(link.URL, link.Title)))
			}
			blocks = appendSlackDetailList(blocks, "Links", rows, len(links))
		}
		if len(attachments) > 0 {
			var rows []support.H
			base := h.plug.Origin + "/api/v1/projects/" + url.PathEscape(key) + "/items/" + item.ID.String() + "/attachments/"
			for _, attachment := range attachments[:min(len(attachments), slackDetailsListLimit)] {
				rows = append(rows, kit.Row(kit.Link(base+attachment.ID.String(), attachment.Name)))
			}
			blocks = appendSlackDetailList(blocks, "Attachments", rows, len(attachments))
		}
	}
	blocks = append(blocks, h.slackOpenLink(key, item.ID))
	return support.H{"type": "modal", "title": kit.Plain("Work item details"), "close": kit.Plain("Close"), "blocks": blocks}, nil
}

func appendSlackDetailGroup(blocks []support.H, title string) []support.H {
	return append(blocks, support.H{"type": "divider"}, kit.RichBlock(kit.Row(kit.Bold(title))))
}

func appendSlackDetailList(blocks []support.H, label string, rows []support.H, total int) []support.H {
	blocks = append(blocks, kit.RichBlock(kit.Row(kit.Bold(label)), support.H{"type": "rich_text_list", "style": "bullet", "elements": rows}))
	if total > len(rows) {
		blocks = append(blocks, kit.Note(fmt.Sprintf("%d more in "+product.Name, total-len(rows))))
	}
	return blocks
}

func appendSlackDetailsActivity(blocks []support.H, history []host.Activity) []support.H {
	if len(history) == 0 {
		return blocks
	}
	blocks = appendSlackDetailGroup(blocks, "Recent activity")
	for _, entry := range history {
		if text := slackActivityText(entry.Field, entry.Name, icon.Prefixed(entry.ChangedIcon, entry.ChangedState)); text != "" {
			blocks = append(blocks, slackActivityBlocks("", entry.Name, text, entry.At, entry.Comment, new(bool))...)
		}
	}
	if total := int(history[0].Total); total > len(history) {
		blocks = append(blocks, kit.Note(fmt.Sprintf("%d earlier activities in "+product.Name, total-len(history))))
	}
	return blocks
}

func slackRelationLabel(kind string, outgoing bool) string {
	switch kind {
	case "blocks":
		if outgoing {
			return "Blocks"
		}
		return "Blocked by"
	case "implements":
		if outgoing {
			return "Implements"
		}
		return "Implemented by"
	case "duplicate":
		return "Duplicate"
	default:
		return "Related"
	}
}
