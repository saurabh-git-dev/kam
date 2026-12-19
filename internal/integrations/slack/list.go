package slack

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"kam/internal/contracts/chat"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
)

const ListSize = 5

type ListPage struct {
	Filters slackListFilters `json:"filters"`
	Offset  int32            `json:"offset,omitempty"`
}

func (h Hub) ListPage(ctx context.Context, actor uuid.UUID, page ListPage) (string, []support.H, error) {
	filters := page.Filters
	hints := make([]string, 0, len(filters.Hints))
	for _, hint := range filters.Hints {
		if name := strings.ToLower(strings.TrimSpace(hint)); name != "" {
			hints = append(hints, name)
		}
	}
	items, err := h.core.ListItems(ctx, actor, chat.ListQuery{
		Status: strings.ToLower(filters.Status),
		Module: strings.ToLower(filters.Module), Cycle: strings.ToLower(filters.Cycle), Hints: hints, Offset: page.Offset,
	})
	if err != nil {
		return "", nil, err
	}
	if len(items) == 0 && page.Offset == 0 {
		if filters.Status == "" {
			return "No work items are available in your " + product.Name + " projects.", nil, nil
		}
		return "No work items match that status in your " + product.Name + " projects.", nil, nil
	}
	hasMore := len(items) > ListSize
	items = items[:min(len(items), ListSize)]
	caption := fmt.Sprintf("Work items %d–%d", page.Offset+1, page.Offset+int32(len(items)))
	if len(items) == 0 {
		caption = "No work items on this page"
	}
	blocks := []support.H{{"type": "header", "text": kit.Plain(caption)}}
	var summary []string
	if filters.Status != "" {
		summary = append(summary, "Status: "+filters.Status)
	}
	var preferences []string
	if filters.Module != "" {
		preferences = append(preferences, filters.Module+" (module)")
	}
	if filters.Cycle != "" {
		preferences = append(preferences, filters.Cycle+" (cycle)")
	}
	preferences = append(preferences, filters.Hints...)
	if len(preferences) > 0 {
		summary = append(summary, "Prefer: "+strings.Join(preferences, ", "))
	}
	if len(summary) > 0 {
		blocks = append(blocks, kit.Note(support.Cut(strings.Join(summary, " · "), 250)))
	}
	if len(items) > 0 {
		rows := [][]support.H{{kit.TableText("Work item"), kit.TableText("Status"), kit.TableText("Module"), kit.TableText("Cycle"), kit.TableText("Details"), kit.TableText("Edit")}}
		for _, item := range items {
			key := fmt.Sprintf("%s-%d", item.ProjectKey, item.Number)
			title := kit.RichBlock(kit.Row(kit.Link(h.slackWorkItemURL(item.ProjectKey, item.ID), key+" · "+support.Cut(kit.Title(item.Title), 110))))
			edit := kit.TableText("—")
			if item.CanEdit {
				edit = slackTableAction("pilot_update", key, "Edit")
			}
			rows = append(rows, []support.H{title, slackTableChips(slackStateChip(support.Cut(item.Status, 60), item.StateGroup, item.StateIcon)),
				slackTableTag(item.Module, slackModuleColor), slackTableTag(item.Cycle, slackCycleColor), slackTableAction("pilot_details", key, "Details"), edit})
		}
		blocks = append(blocks, support.H{"type": "data_table", "caption": caption, "page_size": ListSize, "row_header_column_index": 0, "rows": rows})
	}
	var buttons []support.H
	if page.Offset > 0 {
		button, err := slackListPageButton(page, page.Offset-ListSize, "Previous")
		if err != nil {
			return "", nil, err
		}
		buttons = append(buttons, button)
	}
	if hasMore && page.Offset <= math.MaxInt32-ListSize {
		button, err := slackListPageButton(page, page.Offset+ListSize, "Load more")
		if err != nil {
			return "", nil, err
		}
		buttons = append(buttons, button)
	}
	if len(buttons) > 0 {
		blocks = append(blocks, support.H{"type": "actions", "elements": buttons})
	}
	return caption, blocks, nil
}

func slackTableChips(chips []support.H) support.H {
	if len(chips) == 0 {
		return kit.TableText("")
	}
	return kit.RichBlock(kit.Row(chips...))
}

func slackTableTag(text, color string) support.H {
	if text == "" {
		return kit.TableText("")
	}
	return slackTableChips([]support.H{kit.Tag(support.Cut(text, 60), color)})
}

func slackTableAction(action, key, label string) support.H {
	button := Button(action+":"+key, key, label)
	button["accessibility_label"] = label + " " + key
	return support.H{"type": "action_cell", "element": button, "fallback": kit.TableText("")}
}

func slackListPageButton(page ListPage, offset int32, label string) (support.H, error) {
	page.Offset = offset
	encoded, err := json.Marshal(page)
	if err != nil {
		return nil, err
	}
	return support.H{"type": "button", "action_id": "pilot_list_page:" + fmt.Sprint(offset), "text": kit.Plain(label), "value": string(encoded)}, nil
}
