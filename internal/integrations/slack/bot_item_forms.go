package slack

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"kam/internal/contracts/host"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const InteractionPath = "/api/webhooks/slack/interactions"

var (
	ErrLinkedActor       = errors.New("Link your Slack account in " + product.Name + " to use this action.")
	ErrNoWritableProject = errors.New("You don't have permission to create work in any available " + product.Name + " project.")
	ErrNoWritableItem    = errors.New("There are no work items you can update in this workspace.")
	ErrItemNotAvailable  = errors.New("This work item is unavailable or you don't have the necessary " + product.Name + " permissions.")
)

var (
	ChannelID = regexp.MustCompile(`^[CG][A-Z0-9]{3,31}$`)
	DirectID  = regexp.MustCompile(`^D[A-Z0-9]{3,31}$`) // A direct message.
	MessageTS = regexp.MustCompile(`^[0-9]{1,16}\.[0-9]{6}$`)
	ViewID    = regexp.MustCompile(`^V[A-Z0-9]{3,31}$`)
)

type ThreadSource struct {
	Channel string `json:"channel"`
	Thread  string `json:"thread"`
}

// place is the thread as core keeps it, linked to work items.
func (source ThreadSource) place() host.ConversationPlace {
	return host.ConversationPlace{Channel: source.Channel, Thread: source.Thread}
}

func (source ThreadSource) Valid() bool {
	return ChannelID.MatchString(source.Channel) && MessageTS.MatchString(source.Thread)
}

// ItemMetadata carries the item when a dialog was opened for one instead of offering a picker.
type ItemMetadata struct {
	ThreadSource
	Item   string      `json:"item,omitempty"`
	Origin slackOrigin `json:"origin,omitzero"`
	Files  []string    `json:"files,omitempty"`
	Card   cardPlace   `json:"card,omitzero"`
}

type InteractionPayload struct {
	Type        string `json:"type"`
	CallbackID  string `json:"callback_id"`
	Trigger     string `json:"trigger_id"`
	BlockID     string `json:"block_id"`
	ActionID    string `json:"action_id"`
	Value       string `json:"value"`
	ResponseURL string `json:"response_url"`
	Container   struct {
		Type      string `json:"type"`
		Ephemeral bool   `json:"is_ephemeral"`
	} `json:"container"`
	Team    struct{ ID string } `json:"team"`
	User    struct{ ID string } `json:"user"`
	Channel struct{ ID string } `json:"channel"`
	Actions []struct {
		ID        string                 `json:"action_id"`
		BlockID   string                 `json:"block_id"`
		Value     string                 `json:"value"`
		Timestamp string                 `json:"action_ts"`
		Selected  struct{ Value string } `json:"selected_option"`
	} `json:"actions"`
	Message struct {
		TS       string      `json:"ts"`
		ThreadTS string      `json:"thread_ts"`
		Files    []slackFile `json:"files"`
		// Blocks are the message's own, sent with a press of a message others see too.
		Blocks []support.H `json:"blocks"`
	} `json:"message"`
	View struct {
		ID         string    `json:"id"`
		Hash       string    `json:"hash"`
		CallbackID string    `json:"callback_id"`
		Metadata   string    `json:"private_metadata"`
		State      FormState `json:"state"`
	} `json:"view"`
	// The choices in a message's own select menus when one of its buttons is clicked.
	State FormState `json:"state"`
}

type FormState struct {
	Values map[string]map[string]struct {
		Value      string                   `json:"value"`
		Date       string                   `json:"selected_date"`
		Selected   struct{ Value string }   `json:"selected_option"`
		Selections []struct{ Value string } `json:"selected_options"`
		Rich       *kit.RichText            `json:"rich_text_value"`
	} `json:"values"`
}

type slackAccount struct {
	TeamID      string
	SlackUserID string
}

func slackUpdatesChoice() support.H {
	return support.H{"type": "input", "block_id": "updates", "optional": true, "label": kit.Plain("Thread updates"),
		"hint":    kit.Plain("Everyone in the channel can see the title, status and assignee."),
		"element": support.H{"type": "checkboxes", "action_id": "updates", "options": []support.H{Option("on", "Post status and assignee changes in this thread")}}}
}

func (p InteractionPayload) Input(field string) string {
	value := p.View.State.Values[field][field]
	if value.Date != "" {
		return value.Date
	}
	if value.Selected.Value != "" {
		return strings.TrimSpace(value.Selected.Value)
	}
	return strings.TrimSpace(value.Value)
}

// interactionURL is where Slack sends buttons, menus and forms. Cards offer them only once it is https://.
func (h Service) interactionURL() string {
	return h.addresses().interaction + InteractionPath
}

func (h Service) commandURL() string {
	return h.addresses().command + CommandPath
}

// eventsURL is where Slack sends its events. They go the way of the interactions.
func (h Service) eventsURL() string {
	return h.addresses().interaction + EventsPath
}

func (h Service) slackWorkItemURL(key string, id uuid.UUID) string {
	return h.plug.Origin + "/projects/" + url.PathEscape(key) + "?item=" + id.String()
}

func Option(value, label string) support.H {
	return support.H{"text": kit.Plain(support.Cut(label, 75)), "value": value}
}

func Button(action, value, label string) support.H {
	return support.H{"type": "button", "action_id": action, "text": kit.Plain(label), "value": value}
}

func slackTextInput(id, label, value string, limit int, multiline bool) support.H {
	element := support.H{"type": "plain_text_input", "action_id": id, "max_length": limit, "multiline": multiline}
	if value != "" {
		element["initial_value"] = value
	}
	return support.H{"type": "input", "block_id": id, "label": kit.Plain(label), "element": element}
}

func (h Service) OpenItemModal(ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, trigger, action, initial string, source ThreadSource) error {
	return h.OpenItemModalWith(ctx, settings, account, trigger, action, initial, source, FormStart{})
}

type FormStart struct {
	values map[string]string
	Files  []string
	origin slackOrigin
	card   cardPlace
}

func (h Service) OpenItemModalWith(ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, trigger, action, initial string, source ThreadSource, start FormStart) error {
	if trigger == "" || len(trigger) > 255 {
		return errors.New("invalid Slack trigger")
	}
	actor, err := h.actor(ctx, account.TeamID, account.SlackUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrLinkedActor
	}
	if err != nil {
		return err
	}
	token, err := h.open(settings.EncryptedToken, TokenScope)
	if err != nil {
		return err
	}
	chat := Bot{Service: h, Token: string(token), Account: account}
	if source.Valid() {
		var profile struct {
			Channel struct {
				ID        string `json:"id"`
				IsChannel bool   `json:"is_channel"`
				IsGroup   bool   `json:"is_group"`
				IsIM      bool   `json:"is_im"`
				IsMPIM    bool   `json:"is_mpim"`
			} `json:"channel"`
		}
		err = kit.Call(ctx, kit.Client, string(token), http.MethodGet, "conversations.info?channel="+url.QueryEscape(source.Channel), nil, &profile)
		if err != nil {
			return err
		}
		channel := profile.Channel
		if channel.ID != source.Channel || channel.IsIM || channel.IsMPIM || !(channel.IsChannel || channel.IsGroup) {
			return errors.New(product.Name + " can link threads from Slack channels only")
		}
	}
	if action == "create" {
		view, err := h.CreateView(ctx, actor, CreateMetadata{ThreadSource: source, Project: start.values["project"], Files: start.Files}, initial)
		if err != nil {
			return err
		}
		blocks := view["blocks"].([]support.H)
		fillSlackForm(blocks, start.values)
		if err := chat.fillText(ctx, blocks, "description", start.values["description"]); err != nil {
			return err
		}
		return kit.Call(ctx, kit.Client, string(token), http.MethodPost, "views.open", support.H{"trigger_id": trigger, "view": view}, nil)
	}
	if action == "update" || action == "details" {
		view, err := h.ExistingItemView(ctx, account, actor, action, initial, start.card)
		if err != nil {
			return err
		}
		return kit.Call(ctx, kit.Client, string(token), http.MethodPost, "views.open", support.H{"trigger_id": trigger, "view": view}, nil)
	}
	var title, submit string
	var blocks []support.H
	metadata := ItemMetadata{ThreadSource: source, Files: start.Files, Origin: start.origin, Card: start.card}
	switch action {
	case "link":
		title, submit = "Link thread to work", "Link"
		picker, err := h.slackItemPicker(ctx, actor, "")
		if err != nil {
			return err
		}
		blocks = []support.H{picker, slackUpdatesChoice()}
	case "comment":
		title, submit = "Comment on work item", "Comment"
		key, number := h.ParseWorkKey(initial)
		item, err := h.as(actor).Items.Item(ctx, key, number)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil && item.CanEdit {
			metadata.Item = key + "-" + strconv.FormatInt(number, 10)
			blocks = append(slackContextSummary(key, number, item).blocks(), support.H{"type": "divider"})
		} else {
			picker, err := h.slackItemPicker(ctx, actor, initial)
			if err != nil {
				return err
			}
			blocks = []support.H{picker}
		}
		blocks = append(blocks, slackRichInput("comment", "Comment visible in "+product.Name, "Write a comment.", key))
		if err := chat.fillText(ctx, blocks, "comment", start.values["comment"]); err != nil {
			return err
		}
		if len(start.Files) > 0 {
			blocks = append(blocks, slackFilesChoice(start.Files))
		}
	default:
		return errors.New("unknown Slack action")
	}
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	return kit.Call(ctx, kit.Client, string(token), http.MethodPost, "views.open", support.H{
		"trigger_id": trigger,
		"view": support.H{"type": "modal", "title": kit.Plain(title), "submit": kit.Plain(submit), "close": kit.Plain("Cancel"),
			"callback_id": actionPrefix + action, "private_metadata": string(encoded), "blocks": blocks},
	}, nil)
}

func (h Service) ShortcutError(ctx context.Context, settings queries.GetSlackCommandSettingsRow, trigger string, actionErr error) {
	message := product.Name + " could not open this form. Check that the " + product.Name + " app can access this Slack channel and try again."
	if unread, ok := errors.AsType[DiscussionError](actionErr); ok {
		message = string(unread)
	}
	if errors.Is(actionErr, ErrLinkedActor) || errors.Is(actionErr, ErrNoWritableProject) || errors.Is(actionErr, ErrNoWritableItem) || errors.Is(actionErr, ErrItemNotAvailable) {
		message = actionErr.Error()
	}
	h.formProblem(ctx, settings, trigger, message)
}

func (h Service) formProblem(ctx context.Context, settings queries.GetSlackCommandSettingsRow, trigger, message string) {
	token, err := h.open(settings.EncryptedToken, TokenScope)
	if err != nil {
		return
	}
	_ = kit.Call(ctx, kit.Client, string(token), http.MethodPost, "views.open", support.H{"trigger_id": trigger,
		"view": support.H{"type": "modal", "title": kit.Plain(product.Name), "close": kit.Plain("Close"),
			"blocks": []support.H{{"type": "section", "text": kit.Plain(message)}}}}, nil)
}

// SaveItemAction saves a form. Its text is the comment, or the description of new work, as kam keeps it.
func (h Service) SaveItemAction(ctx context.Context, work host.Tx, account slackAccount, actor uuid.UUID, action, key string, number int64, payload InteractionPayload, text string, source ThreadSource, files []string, origin slackOrigin) (uuid.UUID, int64, error) {
	tx := work.Tx()
	var id uuid.UUID
	if action == createAction {
		created, createdNumber, err := h.createSlackWorkItem(ctx, work, key, actor, payload, text)
		if err != nil {
			return id, 0, err
		}
		id, number = created, createdNumber
	} else {
		var err error
		id, err = work.As(actor).Items.WritableItem(ctx, key, number)
		if err != nil {
			return id, 0, err
		}
	}
	if action == commentAction {
		saved, err := work.As(actor).Edits.Comment(ctx, key, id, text)
		if err == nil {
			err = errors.Join(h.queueSlackFiles(ctx, work, actor, id, saved, files), origin.save(ctx, h.store.WithTx(tx), saved))
		}
		return id, number, err
	}
	if err := h.queueSlackFiles(ctx, work, actor, id, 0, files); err != nil {
		return id, 0, err
	}
	if source.Valid() {
		// Core links the thread only for who may edit the item.
		updates := len(payload.View.State.Values["updates"]["updates"].Selections) > 0
		if _, err := work.As(actor).ExternalConversations.Link(ctx, id, source.place(), updates); err != nil {
			return id, 0, err
		}
	}
	return id, number, nil
}
