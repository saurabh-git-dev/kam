package slack

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	point "kam/internal/contracts/chat"
	"kam/internal/contracts/icon"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// pilotHelp tells how to talk to the bot, naming the slash command kam answers now.
func pilotHelp(command string) string {
	return "Mention me in plain words. In a thread, try `create a task from this discussion`. Elsewhere, try `mark ATL-42 as done`, `assign ATL-42 to me`, `ATL-42 the fix works on staging`, `create a task to update the docs`, `create an ATL todo item to fix the export, add a Bug label and assign it to me`, or just `ATL-42`. " +
		"Forms are under `" + command + " create`, `" + command + " update ATL-42` and `" + command + " comment ATL-42`. " +
		"What these rules can't read goes to Pilot AI, " + product.Name + "'s AI, when your role includes it."
}

// PilotChat answers one message. It works inside the transaction that also records the Slack event, so a retry
// cannot save anything twice. The rules that read the message, and what it reads and changes in kam, it asks of core.
type PilotChat struct {
	Hub
	tx      pgx.Tx
	Token   string
	Account slackAccount
	actor   point.Sender
	Source  ThreadSource // Empty in a direct message, where there is no thread to link.
	Bot     string       // The bot's own Slack member ID.
	Until   string       // When the message being answered was sent.
	Files   []string     // Slack files sent with that message.
}

// pilotReply is private to the sender. A saved reply confirms work that must be committed first.
type pilotReply struct {
	Text   string
	Blocks []support.H
	Saved  bool
	// Ask is a message the rules could not read, for Pilot AI to answer in place of this reply, which is shown only
	// when Pilot can't.
	Ask string
	// People are the Slack members the message named, by name, for a reminder that mentions them.
	People map[string]string
	// React is a reaction, by name, that answers a message that is only a greeting, in place of a reply.
	React string
}

// NewPilotChat sends every read through the transaction too, so one message never needs a second connection.
func (h Hub) NewPilotChat(tx pgx.Tx, account slackAccount) PilotChat {
	return PilotChat{Hub: h, tx: tx, Account: account}
}

func (chat PilotChat) q() *queries.Queries {
	if chat.tx == nil {
		return chat.store
	}
	return chat.store.WithTx(chat.tx)
}

// Reply handles the account first, because nothing can be shown or saved for someone kam does not know.
func (chat PilotChat) Reply(ctx context.Context, message string, direct bool) (pilotReply, error) {
	text, blocks, err := chat.AccountPrompt(ctx, chat.tx, chat.Account, direct && strings.EqualFold(message, "connect"))
	if err != nil || text != "" {
		return pilotReply{Text: text, Blocks: blocks}, err
	}
	if chat.actor, err = chat.sender(ctx, chat.tx, chat.Account.TeamID, chat.Account.SlackUserID); err != nil {
		return pilotReply{}, err
	}
	if !chat.actor.MayAsk {
		return pilotReply{Text: "Your role in " + product.Name + " does not include Pilot AI, which " + product.Name + " in Slack needs too. Ask an admin for it."}, nil
	}
	return chat.answer(ctx, message)
}

func (chat PilotChat) answer(ctx context.Context, message string) (pilotReply, error) {
	message, others, err := chat.nameNumber(ctx, message)
	if err != nil {
		return pilotReply{}, err
	}
	reply, err := chat.answerNamed(ctx, message)
	return chat.alsoNumbered(reply, others), err
}

func (chat PilotChat) answerNamed(ctx context.Context, message string) (pilotReply, error) {
	message, err := chat.replaceItemLinks(ctx, message)
	if err != nil {
		return pilotReply{}, err
	}
	var known point.Known
	var missing []string
	projects, err := chat.core.WritableProjects(ctx, chat.tx, chat.actor.ID, "")
	if err != nil {
		return pilotReply{}, err
	}
	for _, project := range projects {
		known.Projects = append(known.Projects, project.Key)
	}
	message = chat.core.TidyKeys(message, known.Projects)
	items := map[string]point.Item{}
	for i, key := range chat.core.Keys(message) {
		if i == 5 {
			known.Unknown = true
			break
		}
		item, err := chat.item(ctx, key)
		if errors.Is(err, pgx.ErrNoRows) {
			known.Unknown, missing = true, append(missing, key)
			continue
		}
		if err != nil {
			return pilotReply{}, err
		}
		known.Items, items[key] = append(known.Items, key), item
	}
	if len(known.Items) == 0 && chat.Source.Valid() {
		linked, err := chat.threadItems(ctx)
		if err != nil {
			return pilotReply{}, err
		}
		if len(linked) == 1 {
			known.ThreadItem = fmt.Sprintf("%s-%d", linked[0].ProjectKey, linked[0].Number)
			if items[known.ThreadItem], err = chat.item(ctx, known.ThreadItem); err != nil {
				return pilotReply{}, err
			}
		}
	}
	if chat.core.NeedsToday(message) {
		known.Today = chat.today(ctx)
	}
	about := known.ThreadItem
	if len(known.Items) == 1 {
		about = known.Items[0]
	}
	if about != "" {
		if err := chat.addChoices(ctx, &known, about); err != nil {
			return pilotReply{}, err
		}
	}
	intent := chat.core.Read(message, known)
	if err := chat.count(ctx, intent.Action, message); err != nil {
		return pilotReply{}, err
	}
	switch intent.Action {
	case point.ActionIgnore:
		return pilotReply{React: greetingReaction(intent.Greeting)}, nil
	case point.ActionHelp:
		commands, err := readCommands(ctx, chat.q())
		return pilotReply{Text: pilotHelp(commands.Current)}, err
	case point.ActionSecret:
		return pilotReply{Text: "That message looks like it contains a password or key, so I didn't save it. Remove it and try again."}, nil
	case point.ActionFind:
		search, err := chat.namePeople(ctx, intent.Text)
		if err != nil {
			return pilotReply{}, err
		}
		reply, err := chat.find(ctx, search)
		return chat.orAnswer(ctx, intent, reply, message, err)
	case point.ActionCreate, point.ActionReport:
		return chat.offerCreate(ctx, intent, projects)
	}
	if len(intent.Items) > 1 {
		return chat.orAnswer(ctx, intent, chat.chooseItem(intent, items), message, nil)
	}
	if len(intent.Items) == 0 {
		return chat.unsureOrAsk(ctx, intent.Text, missing)
	}
	key := intent.Items[0]
	item := items[key]
	if intent.Action == point.ActionShow {
		text, blocks, err := chat.Lookup(ctx, chat.Account.TeamID, chat.Account.SlackUserID, key)
		return chat.orAnswer(ctx, intent, pilotReply{Text: text, Blocks: blocks}, message, err)
	}
	if !item.CanEdit {
		return chat.itemReply("You can view "+key+", but you don't have permission to change it.", key, item, Button("pilot_details", key, "Details")), nil
	}
	if len(known.Items) == 0 && len(missing) > 0 {
		text := icon.Question.Mark("I can't find " + strings.Join(missing, " or ") + ", or you don't have access to it. This thread is linked to " + key + ". Is that the one you mean?")
		return chat.itemReply(text, key, item, chat.itemButtons(key, intent.Text)...), nil
	}
	switch intent.Action {
	case point.ActionChange:
		return chat.change(ctx, intent, known.Statuses, key, item)
	case point.ActionComment:
		return chat.comment(ctx, intent, key, item)
	case point.ActionUnlink:
		return chat.unlink(ctx, key, PilotChoice{Channel: chat.Source.Channel, Thread: chat.Source.Thread})
	case point.ActionLink:
		return chat.offerLink(key, item), nil
	}
	// The rules don't read what is asked of the item, such as a reminder about it: Pilot does, and this is shown only
	// when it can't answer.
	unsure := chat.itemReply("I'm not sure what to do with "+key+". Nothing was changed.", key, item, chat.itemButtons(key, intent.Text)...)
	return chat.askNaming(ctx, unsure, message)
}

// nameNumber turns "234" or "#234" into the key of the most recently changed item with that number in the projects
// the sender can read. It gives back the others, which the answer lists after the best match.
func (chat PilotChat) nameNumber(ctx context.Context, message string) (string, []point.Found, error) {
	number, at := chat.core.BareNumber(message)
	if number == "" || len(chat.core.Keys(message)) > 0 {
		return message, nil, nil
	}
	n, err := strconv.ParseInt(number, 10, 64)
	if err != nil {
		return message, nil, nil
	}
	items, err := chat.core.ItemsByNumber(ctx, chat.tx, chat.actor.ID, n)
	if err != nil || len(items) == 0 {
		return message, nil, err
	}
	return chat.core.NameNumber(message, at, fmt.Sprintf("%s-%d", items[0].ProjectKey, items[0].Number)), items[1:], nil
}

func (chat PilotChat) alsoNumbered(reply pilotReply, others []point.Found) pilotReply {
	if len(others) == 0 {
		return reply
	}
	reply.Blocks = append(reply.Blocks, kit.Note(fmt.Sprintf("Other work items numbered %d:", others[0].Number)))
	for _, item := range others {
		key := fmt.Sprintf("%s-%d", item.ProjectKey, item.Number)
		reply.Blocks = append(reply.Blocks, chat.compactRow(key, item.ID, item.Title, icon.Prefixed(item.StateIcon, item.State)))
	}
	return reply
}

func (chat PilotChat) item(ctx context.Context, selection string) (point.Item, error) {
	key, number := chat.ParseWorkKey(selection)
	if key == "" {
		return point.Item{}, pgx.ErrNoRows
	}
	return chat.core.Item(ctx, chat.tx, chat.actor.ID, key, number)
}

func (chat PilotChat) threadItems(ctx context.Context) ([]point.Found, error) {
	ids, err := chat.q().SlackThreadItems(ctx, queries.SlackThreadItemsParams{TeamID: chat.Account.TeamID, ChannelID: chat.Source.Channel, ThreadTs: chat.Source.Thread})
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return chat.core.ReadableItems(ctx, chat.tx, chat.actor.ID, ids)
}

func (chat PilotChat) replaceItemLinks(ctx context.Context, message string) (string, error) {
	links := regexp.MustCompile(regexp.QuoteMeta(chat.plug.Origin) + `/projects/([A-Z]{2,6})\?item=([0-9a-fA-F-]{36})`)
	for i, match := range links.FindAllStringSubmatch(message, -1) {
		id, err := uuid.Parse(match[2])
		if err != nil || i == 5 {
			break
		}
		number, err := chat.core.ItemNumber(ctx, chat.tx, chat.actor.ID, match[1], id)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return "", err
		}
		message = strings.ReplaceAll(message, match[0], fmt.Sprintf("%s-%d", match[1], number))
	}
	return message, nil
}

func (chat PilotChat) addChoices(ctx context.Context, known *point.Known, selection string) error {
	key, _ := chat.ParseWorkKey(selection)
	states, err := chat.core.BoardStates(ctx, chat.tx, chat.actor.ID, key)
	if err != nil {
		return err
	}
	for _, state := range states {
		known.Statuses = append(known.Statuses, point.Status{ID: state.ID.String(), Name: state.Name, Group: state.Group, Aliases: state.Aliases})
	}
	people, err := chat.core.Choices(ctx, chat.tx, chat.actor.ID, key, "assignee", "", 500)
	if err != nil {
		return err
	}
	for _, person := range people {
		known.People = append(known.People, point.Person{ID: person.ID.String(), Name: person.Name})
	}
	return nil
}

// today is the sender's own date, so "tomorrow" means what they expect. Slack knows their time zone.
func (chat PilotChat) today(ctx context.Context) time.Time {
	var profile struct {
		User struct {
			Offset int `json:"tz_offset"`
		} `json:"user"`
	}
	_ = kit.Call(ctx, kit.Client, chat.Token, http.MethodGet, "users.info?user="+url.QueryEscape(chat.Account.SlackUserID), nil, &profile)
	return time.Now().UTC().Add(time.Duration(profile.User.Offset) * time.Second)
}

type linkedPerson struct {
	SlackUserID string
	ID          uuid.UUID
	Name        string
}

// linkedPeople are the people who linked these Slack accounts, while they are active in kam.
func (chat PilotChat) linkedPeople(ctx context.Context, members []string) ([]linkedPerson, error) {
	accounts, err := chat.q().LinkedSlackAccounts(ctx, queries.LinkedSlackAccountsParams{TeamID: chat.Account.TeamID, SlackUserIds: members})
	if err != nil || len(accounts) == 0 {
		return nil, err
	}
	ids := make([]uuid.UUID, len(accounts))
	for i, account := range accounts {
		ids[i] = account.PersonID
	}
	active, err := chat.core.ActivePeople(ctx, chat.tx, ids)
	if err != nil {
		return nil, err
	}
	names := map[uuid.UUID]string{}
	for _, person := range active {
		names[person.ID] = person.Name
	}
	var linked []linkedPerson
	for _, account := range accounts {
		if name, ok := names[account.PersonID]; ok {
			linked = append(linked, linkedPerson{SlackUserID: account.SlackUserID, ID: account.PersonID, Name: name})
		}
	}
	return linked, nil
}

// namePeople makes the people in a text readable as plain text, such as in a title or a reply. A comment or description
// gets mentions instead, once it is saved (kamText).
func (chat PilotChat) namePeople(ctx context.Context, text string) (string, error) {
	members := chat.core.People(text)
	if len(members) == 0 {
		return text, nil
	}
	names, err := chat.peopleNames(ctx, members, 3)
	return chat.core.NamePeople(text, plainMarks(names)), err
}

// peopleNames uses kam names first, then asks Slack about a few others at the same time. An unknown name stays
// empty, which is better than losing the message.
func (chat PilotChat) peopleNames(ctx context.Context, members []string, lookups int) (map[string]string, error) {
	names := map[string]string{}
	linked, err := chat.linkedPeople(ctx, members)
	if err != nil {
		return names, err
	}
	for _, person := range linked {
		names[person.SlackUserID] = person.Name
	}
	var unknown []string
	for _, member := range members {
		if names[member] == "" && len(unknown) < lookups {
			unknown = append(unknown, member)
		}
	}
	if len(unknown) > 0 && chat.Token == "" {
		if chat.Token, err = chat.botToken(ctx); err != nil {
			return names, err
		}
	}
	found := make([]string, len(unknown))
	var wait sync.WaitGroup
	for i, member := range unknown {
		wait.Go(func() {
			var profile struct {
				User struct {
					Name     string `json:"name"`
					RealName string `json:"real_name"`
				} `json:"user"`
			}
			if kit.Call(ctx, kit.Client, chat.Token, http.MethodGet, "users.info?user="+url.QueryEscape(member), nil, &profile) == nil {
				if found[i] = profile.User.RealName; found[i] == "" {
					found[i] = profile.User.Name
				}
			}
		})
	}
	wait.Wait()
	for i, member := range unknown {
		names[member] = found[i]
	}
	return names, nil
}

func (chat PilotChat) change(ctx context.Context, intent point.Intent, statuses []point.Status, key string, item point.Item) (pilotReply, error) {
	change := pilotChange{Status: intent.Changes.Status, Priority: intent.Changes.Priority, Type: intent.Changes.Type, Assignee: intent.Changes.Assignee, Due: intent.Changes.Due}
	if change.Assignee == "me" {
		change.Assignee = chat.actor.ID.String()
	}
	if member := intent.Changes.Member; member != "" {
		people, err := chat.linkedPeople(ctx, []string{member})
		if err != nil {
			return pilotReply{}, err
		}
		if len(people) == 0 {
			return chat.itemReply("That person hasn't connected Slack to "+product.Name+" yet, so I can't match them. Choose them with Edit. Nothing was changed.", key, item, Button("pilot_update", key, "Edit")), nil
		}
		change.Assignee = people[0].ID.String()
	}
	if intent.Certain {
		return chat.applyChange(ctx, key, change)
	}
	var buttons []support.H
	if options := intent.Changes.StatusOptions; len(options) > 0 {
		for i, status := range options[:min(len(options), 4)] {
			choice := change
			choice.Status = status.ID
			buttons = append(buttons, PilotButton(fmt.Sprintf("apply:%d", i), support.Cut(status.Name, 75), PilotChoice{Item: key, Change: &choice}))
		}
		return chat.itemReply("Which status should "+key+" have?", key, item, append(buttons, Button("pilot_update", key, "Edit"))...), nil
	}
	var values []string
	for _, status := range statuses {
		if status.ID == change.Status {
			values = append(values, status.Name)
		}
	}
	if change.Priority != "" {
		values = append(values, pilotPriority(change.Priority))
	}
	if change.Type != "" {
		values = append(values, slackTypeLabels[change.Type])
	}
	if change.Due == "none" {
		values = append(values, "no due date")
	} else if change.Due != "" {
		values = append(values, "due "+Day(change.Due))
	}
	question := "Update " + key + "?"
	if len(values) > 0 {
		question = "Change " + key + " to " + strings.Join(values, ", ") + "?"
	}
	buttons = append(buttons, pilotPrimary("apply", "Apply", PilotChoice{Item: key, Change: &change}), Button("pilot_update", key, "Edit"))
	if intent.Text != "" {
		buttons = append(buttons, PilotButton("comment", "Add as comment", chat.commentChoice(key, intent.Text)))
	}
	return chat.itemReply(question, key, item, buttons...), nil
}

func (chat PilotChat) comment(ctx context.Context, intent point.Intent, key string, item point.Item) (pilotReply, error) {
	if utf8.RuneCountInString(intent.Text) > 2000 {
		return chat.itemReply("That is too long for one comment. Use up to 2,000 characters.", key, item, Button("pilot_comment", key, "Comment")), nil
	}
	if !intent.Certain {
		return chat.itemReply("Add your message to "+key+" as a comment?", key, item, chat.itemButtons(key, intent.Text)...), nil
	}
	if !chat.openConversation(ctx) {
		return chat.itemReply("This is a private channel. Add your message to "+key+"? Everyone with access to the project will see it.", key, item, chat.itemButtons(key, intent.Text)...), nil
	}
	return chat.applyComment(ctx, chat.commentChoice(key, intent.Text))
}

// openConversation reports whether a message can be saved without asking about its audience. A direct message to
// the bot counts, because the sender wrote it for the bot. When Slack cannot say, the channel is treated as private.
func (chat PilotChat) openConversation(ctx context.Context) bool {
	if !chat.Source.Valid() {
		return true
	}
	var info struct {
		Channel struct {
			ID        string `json:"id"`
			IsChannel bool   `json:"is_channel"`
			IsPrivate bool   `json:"is_private"`
		} `json:"channel"`
	}
	err := kit.Call(ctx, kit.Client, chat.Token, http.MethodGet, "conversations.info?channel="+url.QueryEscape(chat.Source.Channel), nil, &info)
	return err == nil && info.Channel.ID == chat.Source.Channel && info.Channel.IsChannel && !info.Channel.IsPrivate
}

func (chat PilotChat) offerLink(key string, item point.Item) pilotReply {
	if !chat.Source.Valid() {
		return chat.itemReply("Only threads in a channel can be linked. Mention me in the thread you want to link.", key, item, Button("pilot_details", key, "Details"))
	}
	return chat.itemReply("Link this thread to "+key+"?", key, item, pilotPrimary("link", "Link thread", PilotChoice{Item: key, Channel: chat.Source.Channel, Thread: chat.Source.Thread}))
}

func (chat PilotChat) offerCreate(ctx context.Context, intent point.Intent, projects []point.Project) (pilotReply, error) {
	if len(projects) == 0 {
		return pilotReply{Text: ErrNoWritableProject.Error()}, nil
	}
	var thread *pilotThread
	var discussion point.Discussion
	// Only the title is named here. The rest keeps its Slack members, whom saving it mentions.
	message := strings.TrimSpace(intent.Text + "\n" + intent.Details)
	var err error
	if intent.Text, err = chat.namePeople(ctx, intent.Text); err != nil {
		return pilotReply{}, err
	}
	named, certain := intent.Named, intent.Certain && intent.Action == point.ActionCreate
	if intent.FromThread {
		read, found, problem, err := chat.startDiscussion(ctx, intent)
		if err != nil {
			return pilotReply{}, err
		}
		if problem != "" {
			choice := PilotChoice{Files: chat.Files, Text: intent.Text, Details: intent.Details, Type: intent.Type, Priority: intent.Changes.Priority, Due: intent.Changes.Due, Project: intent.Project, Channel: chat.Source.Channel, Thread: chat.Source.Thread}
			return chat.PlainReply(problem, PilotButton("form", "Create "+strings.ToLower(slackTypeLabels[intent.Type]), choice)), nil
		}
		thread, discussion = read, found
		due := intent.Changes.Due
		intent = found.Intent
		intent.Changes.Due = due
	}
	choice := PilotChoice{Files: chat.Files, Discussion: thread, Text: intent.Text, Details: intent.Details, Type: intent.Type, Priority: intent.Changes.Priority, Due: intent.Changes.Due, Group: intent.Group, Project: intent.Project, Channel: chat.Source.Channel, Thread: chat.Source.Thread}
	if choice.Project == "" && len(projects) == 1 {
		choice.Project = projects[0].Key
	}
	unknown := named.Project
	missing, err := chat.fillNamed(ctx, &choice, named)
	if err != nil {
		return pilotReply{}, err
	}
	// A message that names the project and only things that match is saved at once, with an undo. Words from a private
	// channel are asked about first, because everyone in the project will read them.
	private := false
	if certain && len(missing) == 0 && thread == nil && choice.Project != "" && choice.Text != "" && utf8.RuneCountInString(choice.Text) <= 250 &&
		utf8.RuneCountInString(choice.Details) <= 3000 {
		if chat.openConversation(ctx) {
			return chat.create(ctx, choice)
		}
		private = true
	}
	kind := strings.ToLower(slackTypeLabels[intent.Type])
	if intent.Action == point.ActionReport {
		similar, err := chat.similar(ctx, message)
		if err != nil {
			return pilotReply{}, err
		}
		if len(similar) > 0 {
			text := icon.Question.Mark("Is this about one of these?")
			reply := pilotReply{Text: text, Blocks: []support.H{pilotText(text)}}
			for i, item := range similar {
				key := fmt.Sprintf("%s-%d", item.ProjectKey, item.Number)
				var buttons []support.H
				if item.CanEdit && chat.Source.Valid() {
					buttons = append(buttons, PilotButton(fmt.Sprintf("link:%d", i), "Link thread", PilotChoice{Item: key, Channel: chat.Source.Channel, Thread: chat.Source.Thread}))
				}
				if item.CanEdit {
					buttons = append(buttons, PilotButton(fmt.Sprintf("comment:%d", i), "Add as comment", chat.commentChoice(key, message)))
				}
				reply.Blocks = append(reply.Blocks, chat.itemRow(key, item.ID, item.Title, icon.Prefixed(item.StateIcon, item.State)), chat.buttons(append(buttons, Button("pilot_details", key, "Details"))...))
			}
			reply.Blocks = append(reply.Blocks, support.H{"type": "divider"}, chat.buttons(PilotButton("form", "Create "+kind, choice)))
			return reply, nil
		}
	}
	if choice.Text == "" {
		return chat.PlainReply(icon.Question.Mark("What should the "+kind+" be called?"), pilotPrimary("form", "Create "+kind, choice)), nil
	}
	text := "Create this " + kind + "?"
	switch {
	case choice.Project == "" && len(missing) > 0:
		text += " Choose a project first, then " + strings.Join(missing, ", ") + " in the form."
	case len(missing) > 0:
		text = "I couldn't match " + strings.Join(missing, "; ") + ". Create this " + kind + " anyway, or choose with Edit first?"
	case private:
		text = "This is a private channel. Create this " + kind + "? Everyone with access to " + choice.Project + " will see it."
	}
	if unknown != "" {
		text = "I can't find a project " + unknown + " that you can add work to. " + text
	}
	if unknown != "" || choice.Project != "" && len(missing) > 0 {
		text = icon.Problem.Mark(text)
	}
	labelIcon := map[string]string{"bug": "bug", "story": "star", "epic": "star", "improvement": "flag"}[intent.Type]
	summary := slackItemSummary{Priority: choice.Priority, Due: choice.Due, Assignee: choice.assigneeName}
	if labelIcon != "" {
		summary.Labels = []string{labelIcon + ":" + slackTypeLabels[intent.Type]}
	}
	summary.Labels = append(summary.Labels, choice.labelNames...)
	if choice.Project != "" {
		state, err := chat.choiceState(ctx, choice)
		if err != nil {
			return pilotReply{}, err
		}
		summary.State, summary.StateGroup, summary.StateIcon = state.Name, state.Group, state.Icon
	}
	title := "*" + slackEscape(choice.Text) + "*"
	blocks := []support.H{pilotText(text), {"type": "section", "text": support.H{"type": "mrkdwn", "verbatim": true, "text": title}}}
	// Before a project is chosen there may be nothing to show, and Slack refuses an empty section.
	if fields := summary.fields(); fields != "" {
		blocks = append(blocks, slackFieldsLine(fields))
	}
	if summary.Assignee != "" {
		blocks = append(blocks, slackTextSection("*Assignee*  "+slackEscape(support.Cut(summary.Assignee, 110))))
	}
	if thread != nil {
		blocks = append(blocks, chat.discussionPreview(ctx, discussion)...)
	}
	var notes []string
	if choice.guesses != "" {
		notes = append(notes, choice.guesses)
	}
	if choice.Project != "" {
		notes = append(notes, "Project "+choice.Project)
	}
	if thread != nil {
		notes = append(notes, discussionNote(discussion, thread.More))
	} else if choice.Details != "" {
		notes = append(notes, "Your full message goes in the description")
	}
	files := choice.Files
	if thread != nil {
		files = ValidFiles(append(files, thread.Files...))
	}
	if len(files) > 0 {
		notes = append(notes, support.Plural(len(files), "file")+" will be attached")
	}
	if chat.Source.Valid() {
		notes = append(notes, "This thread will be linked")
	}
	if len(notes) > 0 {
		blocks = append(blocks, support.H{"type": "context", "elements": []support.H{kit.Plain(strings.Join(notes, " · "))}})
	}
	if choice.Project == "" {
		return pilotReply{Text: text, Blocks: append(blocks, chat.buttons(pilotPrimary("form", "Choose project", choice)))}, nil
	}
	// The menus need Slack to reach kam, like the buttons.
	if strings.HasPrefix(chat.interactionURL(), "https://") {
		blocks = append(blocks, choice.picks...)
	}
	return pilotReply{Text: text, Blocks: append(blocks, chat.buttons(pilotPrimary("create", "Create", choice), PilotButton("form", "Edit first", choice)))}, nil
}

// fillNamed matches the status, labels and assignee a message names in the chosen project, and says what it can't.
// Without a project it lists what is left to choose in the form.
// Nothing is looked up in a project the sender can't write to, so a hidden project is never revealed.
func (chat PilotChat) fillNamed(ctx context.Context, choice *PilotChoice, named point.Named) ([]string, error) {
	var missing []string
	named.Project = ""
	if named.Empty() {
		return missing, nil
	}
	if choice.Project == "" {
		var wanted []string
		if named.Status != "" {
			wanted = append(wanted, "the status “"+named.Status+"”")
		}
		for _, label := range named.Labels {
			wanted = append(wanted, "the label “"+label+"”")
		}
		if named.Assignee != "" {
			wanted = append(wanted, "the assignee "+named.Assignee)
		}
		if len(wanted) == 0 {
			return append(missing, named.Unclear...), nil
		}
		text, err := chat.namePeople(ctx, "choose "+strings.Join(wanted, ", "))
		return append(missing, text), err
	}
	key := choice.Project
	choices := point.Choices{Project: key, Me: chat.actor.ID.String(), Members: map[string]point.Person{}}
	if named.Status != "" {
		states, err := chat.core.BoardStates(ctx, chat.tx, chat.actor.ID, key)
		if err != nil {
			return nil, err
		}
		for _, state := range states {
			choices.Statuses = append(choices.Statuses, point.Status{ID: state.ID.String(), Name: state.Name, Group: state.Group, Aliases: state.Aliases})
		}
	}
	labelIcons := map[string]string{}
	if len(named.Labels) > 0 {
		labels, err := chat.core.Labels(ctx, chat.tx, chat.actor.ID, key)
		if err != nil {
			return nil, err
		}
		for _, label := range labels {
			choices.Labels = append(choices.Labels, point.NamedLabel{ID: label.ID.String(), Name: label.Name})
			labelIcons[label.ID.String()] = label.Icon
		}
	}
	if named.Assignee != "" {
		people, err := chat.core.Choices(ctx, chat.tx, chat.actor.ID, key, "assignee", "", 500)
		if err != nil {
			return nil, err
		}
		for _, person := range people {
			choices.People = append(choices.People, point.Person{ID: person.ID.String(), Name: person.Name})
		}
		if members := chat.core.People(named.Assignee); len(members) > 0 {
			linked, err := chat.linkedPeople(ctx, members)
			if err != nil {
				return nil, err
			}
			var unlinked []string
			for _, person := range linked {
				choices.Members[person.SlackUserID] = point.Person{ID: person.ID.String(), Name: person.Name}
			}
			for _, member := range members {
				if _, ok := choices.Members[member]; !ok {
					unlinked = append(unlinked, member)
				}
			}
			// Someone who never connected Slack can still be found by the name Slack shows.
			if len(unlinked) > 0 {
				if choices.Names, err = chat.peopleNames(ctx, unlinked, 1); err != nil {
					return nil, err
				}
			}
		}
	}
	matched := chat.core.MatchNamed(named, choices)
	if matched.Status != nil {
		choice.Status = matched.Status.ID
	}
	for _, label := range matched.Labels {
		choice.Labels, choice.labelNames = append(choice.Labels, label.ID), append(choice.labelNames, labelIcons[label.ID]+":"+label.Name)
	}
	if matched.Assignee != nil {
		choice.Assignee, choice.assigneeName = matched.Assignee.ID, matched.Assignee.Name
	}
	if unsure := matched.Close; unsure.Status && len(choices.Statuses) > 0 {
		var first, rest []support.H
		for _, status := range unsure.Statuses {
			first = append(first, Option(status.ID, status.Name))
		}
		for _, status := range choices.Statuses {
			rest = append(rest, Option(status.ID, status.Name))
		}
		choice.picks = append(choice.picks, pickMenu("status", "a status", first, rest, nil))
	}
	// Slack allows no multiple-choice menu in a message, so each label that didn't match gets its own menu.
	for i, unsure := range matched.Close.Labels {
		if i == 5 || len(choices.Labels) == 0 {
			break
		}
		var first, rest []support.H
		for _, label := range unsure.Candidates {
			first = append(first, Option(label.ID, label.Name))
		}
		for _, label := range choices.Labels {
			rest = append(rest, Option(label.ID, label.Name))
		}
		choice.picks = append(choice.picks, pickMenu(fmt.Sprintf("label_%d", i), support.Cut("a label for “"+unsure.Wanted+"”", 140), first, rest, nil))
	}
	if unsure := matched.Close; unsure.Assignee && len(choices.People) > 0 {
		var first, rest []support.H
		for _, person := range unsure.People {
			first = append(first, Option(person.ID, person.Name))
		}
		for _, person := range choices.People {
			rest = append(rest, Option(person.ID, person.Name))
		}
		choice.picks = append(choice.picks, pickMenu("assignee", "an assignee", first, rest, nil))
	}
	if len(matched.Guesses) > 0 {
		note, err := chat.namePeople(ctx, "I read "+strings.Join(matched.Guesses, " and ")+".")
		if err != nil {
			return nil, err
		}
		choice.guesses = note
	}
	for _, text := range matched.Missing {
		text, err := chat.namePeople(ctx, text)
		if err != nil {
			return nil, err
		}
		missing = append(missing, text)
	}
	return missing, nil
}

func (chat PilotChat) choiceState(ctx context.Context, choice PilotChoice) (point.State, error) {
	if choice.Status != "" {
		states, err := chat.core.BoardStates(ctx, chat.tx, chat.actor.ID, choice.Project)
		if err != nil {
			return point.State{}, err
		}
		for _, state := range states {
			if state.ID.String() == choice.Status {
				return state, nil
			}
		}
		return point.State{}, pgx.ErrNoRows
	}
	return chat.startingState(ctx, chat.tx, choice.Project, choice.Group, chat.actor.ID)
}

// startingState is the first status of the suggested kind, or the project's usual one for new work.
func (h Hub) startingState(ctx context.Context, tx pgx.Tx, key, group string, actor uuid.UUID) (point.State, error) {
	states, err := h.core.BoardStates(ctx, tx, actor, key)
	if err != nil {
		return point.State{}, err
	}
	for _, wanted := range []string{group, "unstarted", "backlog"} {
		for _, state := range states {
			if state.Group == wanted {
				return state, nil
			}
		}
	}
	if len(states) == 0 {
		return point.State{}, pgx.ErrNoRows
	}
	return states[0], nil
}

func (chat PilotChat) similar(ctx context.Context, text string) ([]point.Found, error) {
	return chat.core.SimilarItems(ctx, chat.tx, chat.actor.ID, support.Cut(text, 500), 3, false)
}

// recentWord asks for the most recently changed match, as in "is that recent restructure task done".
var recentWord = regexp.MustCompile(`(?i)\b(?:most )?(?:recent|recently|latest|newest|last)\b`)

func (chat PilotChat) find(ctx context.Context, search string) (pilotReply, error) {
	question := search
	recent := recentWord.MatchString(search)
	if recent {
		search = recentWord.ReplaceAllString(search, " ")
	}
	items, err := chat.core.SimilarItems(ctx, chat.tx, chat.actor.ID, support.Cut(search, 500), 4, recent)
	if err != nil {
		return pilotReply{}, err
	}
	if len(items) == 0 {
		reply := chat.PlainReply("No work items match that.", PilotButton("form", "Create work item", PilotChoice{Type: "task"}))
		return chat.orAsk(ctx, reply, question)
	}
	best := fmt.Sprintf("%s-%d", items[0].ProjectKey, items[0].Number)
	text, blocks, err := chat.Lookup(ctx, chat.Account.TeamID, chat.Account.SlackUserID, best)
	if err != nil {
		return pilotReply{}, err
	}
	reply := pilotReply{Text: text, Blocks: blocks}
	if len(items) > 1 {
		reply.Blocks = append(reply.Blocks, support.H{"type": "divider"}, kit.Note("Also related:"))
	}
	for _, item := range items[1:] {
		key := fmt.Sprintf("%s-%d", item.ProjectKey, item.Number)
		reply.Blocks = append(reply.Blocks, chat.compactRow(key, item.ID, item.Title, icon.Prefixed(item.StateIcon, item.State)))
	}
	return reply, nil
}

func (chat PilotChat) chooseItem(intent point.Intent, items map[string]point.Item) pilotReply {
	text := icon.Question.Mark("You mentioned more than one work item. Which one do you mean? Nothing was changed.")
	if intent.Action == point.ActionShow {
		text = icon.Question.Mark("Which one do you want to see?")
	}
	reply := pilotReply{Text: text, Blocks: []support.H{pilotText(text)}}
	for i, key := range intent.Items {
		item := items[key]
		buttons := []support.H{Button("pilot_details", key, "Details")}
		if item.CanEdit && intent.Action != point.ActionShow {
			buttons = append(buttons, Button("pilot_update", key, "Edit"), PilotButton(fmt.Sprintf("comment:%d", i), "Add as comment", chat.commentChoice(key, intent.Text)))
		}
		reply.Blocks = append(reply.Blocks, chat.itemRow(key, item.ID, item.Title, icon.Prefixed(item.StateIcon, item.State)), chat.buttons(buttons...))
	}
	return reply
}

// orAnswer hands a question or a wish for a summary to Pilot AI: the rules can only search for its words or show the
// item it names, which is the reply here, shown when Pilot can't answer. Anything else the rules read stays theirs.
func (chat PilotChat) orAnswer(ctx context.Context, intent point.Intent, reply pilotReply, message string, err error) (pilotReply, error) {
	if err != nil || !intent.Asks() {
		return reply, err
	}
	return chat.askNaming(ctx, reply, message)
}

// unsureOrAsk hands a message the rules can't read to Pilot AI when AI is on in this kam. The person asked the bot
// by mentioning it, so this is an answer they asked for. Short messages and keys that weren't found stay
// with the plain reply: they are typos more often than questions.
func (chat PilotChat) unsureOrAsk(ctx context.Context, message string, missing []string) (pilotReply, error) {
	reply, err := chat.unsure(ctx, message, missing)
	if err != nil || len(missing) > 0 {
		return reply, err
	}
	return chat.askNaming(ctx, reply, message)
}

// askNaming hands the message to Pilot AI as orAsk does, with the Slack members it mentions by name, so a reminder
// posted for them can mention them.
func (chat PilotChat) askNaming(ctx context.Context, reply pilotReply, message string) (pilotReply, error) {
	members := slices.DeleteFunc(chat.core.People(message), func(member string) bool { return member == chat.Bot })
	names, err := chat.peopleNames(ctx, members, 3)
	if err != nil {
		return pilotReply{}, err
	}
	reply.People = map[string]string{}
	for member, name := range names {
		if name != "" {
			reply.People[name] = member
		}
	}
	return chat.orAsk(ctx, reply, chat.core.NamePeople(message, plainMarks(names)))
}

// orAsk hands the message to Pilot AI when AI is on and the message is long enough to be a question rather than a
// typo. The reply is then shown only when Pilot can't answer, with its buttons.
func (chat PilotChat) orAsk(ctx context.Context, reply pilotReply, message string) (pilotReply, error) {
	if len(strings.Fields(message)) < 3 {
		return reply, nil
	}
	ready, err := chat.core.Assistant().Ready(ctx, chat.tx)
	if err != nil || !ready {
		return reply, err
	}
	reply.Ask = message
	return reply, nil
}

func (chat PilotChat) unsure(ctx context.Context, message string, missing []string) (pilotReply, error) {
	text := icon.Question.Mark("I'm not sure what you'd like to do. Nothing was changed. Include a work item key such as `ATL-42`, or say `help` for examples.")
	if len(missing) > 0 {
		text = icon.Problem.Mark("I can't find " + strings.Join(missing, " or ") + ", or you don't have access to it.")
	}
	title, details := chat.core.NameWork(message)
	title, err := chat.namePeople(ctx, title)
	return chat.PlainReply(text, PilotButton("form", "Create work item", PilotChoice{Files: chat.Files, Text: title, Details: details, Type: "task", Channel: chat.Source.Channel, Thread: chat.Source.Thread}),
		PilotButton("comment", "Comment on work", chat.commentChoice("", message))), err
}

// commentChoice remembers the message being answered, so the comment can link back to it and keep its files.
func (chat PilotChat) commentChoice(key, text string) PilotChoice {
	choice := PilotChoice{Item: key, Text: text, Files: chat.Files}
	if chat.Source.Valid() {
		choice.Channel, choice.Thread, choice.Message = chat.Source.Channel, chat.Source.Thread, chat.Until
	}
	return choice
}

func (chat PilotChat) itemButtons(key, text string) []support.H {
	comment := Button("pilot_comment", key, "Comment")
	if text != "" {
		comment = PilotButton("comment", "Add as comment", chat.commentChoice(key, text))
	}
	return []support.H{comment, Button("pilot_update", key, "Edit"), Button("pilot_details", key, "Details")}
}

func pilotText(text string) support.H {
	return support.H{"type": "section", "text": support.H{"type": "mrkdwn", "verbatim": true, "text": slackEscape(text)}}
}

func (chat PilotChat) compactRow(key string, id uuid.UUID, title, state string) support.H {
	project, _ := chat.ParseWorkKey(key)
	text := "<" + chat.slackWorkItemURL(project, id) + "|" + slackEscape(support.Cut(key+" · "+kit.Title(title), 110)) + ">"
	if state != "" {
		text += "  ·  " + slackEscape(state)
	}
	return support.H{"type": "section", "text": support.H{"type": "mrkdwn", "verbatim": true, "text": text}, "accessory": Button("pilot_details", key, "Details")}
}

func (chat PilotChat) itemRow(selection string, id uuid.UUID, title, detail string) support.H {
	key, _ := chat.ParseWorkKey(selection)
	var text strings.Builder
	text.WriteString("*<" + chat.slackWorkItemURL(key, id) + "|" + slackEscape(support.Cut(selection+" · "+kit.Title(title), 150)) + ">*")
	if detail != "" {
		for line := range strings.SplitSeq(slackEscape(detail), "\n") {
			if field, value, ok := strings.Cut(line, ": "); ok && strings.Contains(value, " → ") && !strings.HasPrefix(line, "“") {
				from, to, _ := strings.Cut(value, " → ")
				line = field + ": " + from + " → *" + to + "*"
			}
			text.WriteString("\n" + line)
		}
	}
	return support.H{"type": "section", "text": support.H{"type": "mrkdwn", "verbatim": true, "text": text.String()}}
}

// buttons shows a hint when Slack cannot reach kam, so a reply never offers a button that does nothing.
func (chat PilotChat) buttons(elements ...support.H) support.H {
	if !strings.HasPrefix(chat.interactionURL(), "https://") {
		return support.H{"type": "context", "elements": []support.H{kit.Plain("Open " + product.Name + " to continue.")}}
	}
	return support.H{"type": "actions", "elements": elements}
}

func (chat PilotChat) PlainReply(text string, buttons ...support.H) pilotReply {
	return pilotReply{Text: text, Blocks: []support.H{pilotText(text), chat.buttons(buttons...)}}
}

func (chat PilotChat) itemReply(text, key string, item point.Item, buttons ...support.H) pilotReply {
	return pilotReply{Text: text, Blocks: []support.H{pilotText(text), chat.itemRow(key, item.ID, item.Title, icon.Prefixed(item.StateIcon, item.State)), chat.buttons(buttons...)}}
}
