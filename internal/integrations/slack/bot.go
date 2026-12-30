package slack

import (
	"context"
	"errors"
	"fmt"
	"kam/internal/contracts/host"
	"kam/internal/contracts/kit/commands"
	"kam/internal/contracts/kit/icon"
	"kam/internal/contracts/points/pilot"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// botHelp tells how to talk to the bot, naming the slash command kam answers now.
func botHelp(command string) string {
	return "Mention me in plain words. In a thread, try `create a task from this discussion`. Elsewhere, try `mark ATL-42 as done`, `assign ATL-42 to me`, `ATL-42 the fix works on staging`, `create a task to update the docs`, `create an ATL todo item to fix the export, add a Bug label and assign it to me`, or just `ATL-42`. " +
		"Forms are under `" + command + " create`, `" + command + " update ATL-42` and `" + command + " comment ATL-42`. " +
		"What these rules can't read goes to Pilot AI, " + product.Name + "'s AI, when your role includes it."
}

// Bot answers one message. It works inside the transaction that also records the Slack event, so a retry
// cannot save anything twice. The rules that read the message, and what it reads and changes in kam, it asks of core.
type Bot struct {
	Hub
	// work is the unit of work of the message, and tx its transaction, which every read and change goes through.
	work    host.Work
	tx      pgx.Tx
	Token   string
	Account slackAccount
	actor   host.Sender
	Source  ThreadSource // Empty in a direct message, where there is no thread to link.
	Bot     string       // The bot's own Slack member ID.
	Until   string       // When the message being answered was sent.
	Files   []string     // Slack files sent with that message.
	// Place is where the message belongs among the person's sessions with Pilot, and unclear says the rules can't
	// read the message: a few such words there are a reply to Pilot.
	Place   askedAt
	unclear bool
	// rulesOnly keeps the message from Pilot AI, which was asked first and could not start.
	rulesOnly bool
}

// botReply is private to the sender. A saved reply confirms work that must be committed first.
type botReply struct {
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

// RulesOnly answers by the rules alone, for a message Pilot AI was asked first and could not start on.
func (chat Bot) RulesOnly() Bot {
	chat.rulesOnly = true
	return chat
}

// NewBot sends every read through the unit of work too, so one message never needs a second connection.
func (h Hub) NewBot(work host.Work, account slackAccount) Bot {
	return Bot{Hub: h, work: work, tx: work.Tx(), Account: account}
}

// itemsAs are the work items as person may read them: in the message's unit of work, for a bot made by NewBot, so a
// read sees what the message saved, and otherwise on their own.
func (chat Bot) itemsAs(person uuid.UUID) host.ActingItems {
	if chat.work == nil {
		return chat.Hub.as(person).Items
	}
	return chat.inWork(person).Items
}

// directory is the people of kam as the message reads them: in its unit of work, for a bot made by NewBot, and
// otherwise on their own.
func (chat Bot) directory() host.People {
	if chat.work == nil {
		return chat.Hub.people
	}
	return chat.work.People()
}

// inWork gives the host services bound to person in the message's unit of work, which only a bot made by NewBot has.
func (chat Bot) inWork(person uuid.UUID) host.ActingInWork {
	return chat.work.As(person)
}

func (chat Bot) q() *queries.Queries {
	if chat.tx == nil {
		return chat.store
	}
	return chat.store.WithTx(chat.tx)
}

// Reply handles the account first, because nothing can be shown or saved for someone kam does not know.
func (chat Bot) Reply(ctx context.Context, message string, direct bool) (botReply, error) {
	text, blocks, err := chat.AccountPrompt(ctx, chat.Account, direct && strings.EqualFold(message, "connect"))
	if err != nil || text != "" {
		return botReply{Text: text, Blocks: blocks}, err
	}
	if chat.actor, err = chat.senderInWork(ctx, chat.work, chat.Account.TeamID, chat.Account.SlackUserID); err != nil {
		return botReply{}, err
	}
	if !chat.actor.MayAsk {
		return botReply{Text: "Your role in " + product.Name + " does not include Pilot AI, which " + product.Name + " in Slack needs too. Ask an admin for it."}, nil
	}
	return chat.answer(ctx, message)
}

func (chat Bot) answer(ctx context.Context, message string) (botReply, error) {
	message, others, err := chat.nameNumber(ctx, message)
	if err != nil {
		return botReply{}, err
	}
	reply, err := chat.answerNamed(ctx, message)
	return chat.alsoNumbered(reply, others), err
}

func (chat Bot) answerNamed(ctx context.Context, message string) (botReply, error) {
	message, err := chat.replaceItemLinks(ctx, message)
	if err != nil {
		return botReply{}, err
	}
	known := commands.Context{Service: serviceName}
	var missing []string
	projects, err := chat.itemsAs(chat.actor.ID).WritableProjects(ctx, "")
	if err != nil {
		return botReply{}, err
	}
	for _, project := range projects {
		known.Projects = append(known.Projects, project.Key)
	}
	message = commands.TidyKeys(message, known.Projects)
	items := map[string]host.Item{}
	for i, key := range commands.Keys(message) {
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
			return botReply{}, err
		}
		known.Items, items[key] = append(known.Items, key), item
	}
	if len(known.Items) == 0 && chat.Source.Valid() {
		linked, err := chat.threadItems(ctx)
		if err != nil {
			return botReply{}, err
		}
		if len(linked) == 1 {
			known.ThreadItem = fmt.Sprintf("%s-%d", linked[0].ProjectKey, linked[0].Number)
			if items[known.ThreadItem], err = chat.item(ctx, known.ThreadItem); err != nil {
				return botReply{}, err
			}
		}
	}
	if commands.NeedsToday(message) {
		known.Today = chat.today(ctx)
	}
	about := known.ThreadItem
	if len(known.Items) == 1 {
		about = known.Items[0]
	}
	if about != "" {
		if err := chat.addChoices(ctx, &known, about); err != nil {
			return botReply{}, err
		}
	}
	intent := commands.Parse(message, known)
	if err := chat.count(ctx, intent.Action, message); err != nil {
		return botReply{}, err
	}
	switch intent.Action {
	case commands.Ignore:
		// A bare yes, no or ok is an answer to Pilot where the person's session with it goes on.
		if intent.Greeting == "" && !chat.rulesOnly {
			chat.unclear = true
			return chat.orAsk(ctx, botReply{}, message)
		}
		return botReply{React: greetingReaction(intent.Greeting)}, nil
	case commands.Help:
		commands, err := readCommands(ctx, chat.q())
		return botReply{Text: botHelp(commands.Current)}, err
	case commands.Secret:
		return botReply{Text: "That message looks like it contains a password or key, so I didn't save it. Remove it and try again."}, nil
	}
	// Pilot AI reads the message first when it is on: the rules guess from a few words, and a wrong guess saves the
	// wrong thing. They answer only when Pilot is off or could not start.
	if !chat.rulesOnly {
		chat.unclear = intent.Action == commands.Unsure
		unsure, err := chat.unsure(ctx, message, nil)
		if err != nil {
			return botReply{}, err
		}
		if reply, err := chat.askNaming(ctx, unsure, message); err != nil || reply.Ask != "" {
			return reply, err
		}
	}
	switch intent.Action {
	case commands.Find:
		search, err := chat.namePeople(ctx, intent.Text)
		if err != nil {
			return botReply{}, err
		}
		return chat.find(ctx, search)
	case commands.Create, commands.Report:
		return chat.offerCreate(ctx, intent, projects)
	}
	if len(intent.Items) > 1 {
		return chat.chooseItem(intent, items), nil
	}
	if len(intent.Items) == 0 {
		return chat.unsure(ctx, intent.Text, missing)
	}
	key := intent.Items[0]
	item := items[key]
	if intent.Action == commands.Show {
		text, blocks, err := chat.Lookup(ctx, chat.Account.TeamID, chat.Account.SlackUserID, key)
		return botReply{Text: text, Blocks: blocks}, err
	}
	if !item.CanEdit {
		return chat.itemReply("You can view "+key+", but you don't have permission to change it.", key, item, Button(detailsAction, key, "Details")), nil
	}
	if len(known.Items) == 0 && len(missing) > 0 {
		text := icon.Question.Mark("I can't find " + strings.Join(missing, " or ") + ", or you don't have access to it. This thread is linked to " + key + ". Is that the one you mean?")
		return chat.itemReply(text, key, item, chat.itemButtons(key, intent.Text)...), nil
	}
	switch intent.Action {
	case commands.Change:
		return chat.change(ctx, intent, known.Statuses, key, item)
	case commands.Comment:
		return chat.comment(ctx, intent, key, item)
	case commands.Unlink:
		return chat.unlink(ctx, key, BotChoice{Channel: chat.Source.Channel, Thread: chat.Source.Thread})
	case commands.Link:
		return chat.offerLink(key, item), nil
	}
	return chat.itemReply("I'm not sure what to do with "+key+". Nothing was changed.", key, item, chat.itemButtons(key, intent.Text)...), nil
}

// nameNumber turns "234" or "#234" into the key of the most recently changed item with that number in the projects
// the sender can read. It gives back the others, which the answer lists after the best match.
func (chat Bot) nameNumber(ctx context.Context, message string) (string, []host.Found, error) {
	number, at := commands.BareNumber(message)
	if number == "" || len(commands.Keys(message)) > 0 {
		return message, nil, nil
	}
	n, err := strconv.ParseInt(number, 10, 64)
	if err != nil {
		return message, nil, nil
	}
	items, err := chat.itemsAs(chat.actor.ID).ItemsByNumber(ctx, n)
	if err != nil || len(items) == 0 {
		return message, nil, err
	}
	return commands.NameNumber(message, at, fmt.Sprintf("%s-%d", items[0].ProjectKey, items[0].Number)), items[1:], nil
}

func (chat Bot) alsoNumbered(reply botReply, others []host.Found) botReply {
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

func (chat Bot) item(ctx context.Context, selection string) (host.Item, error) {
	key, number := chat.ParseWorkKey(selection)
	if key == "" {
		return host.Item{}, pgx.ErrNoRows
	}
	return chat.itemsAs(chat.actor.ID).Item(ctx, key, number)
}

func (chat Bot) threadItems(ctx context.Context) ([]host.Found, error) {
	conversations := chat.Hub.as(chat.actor.ID).ExternalConversations
	if chat.work != nil {
		conversations = chat.inWork(chat.actor.ID).ExternalConversations
	}
	return conversations.LinkedItems(ctx, chat.Source.place())
}

func (chat Bot) replaceItemLinks(ctx context.Context, message string) (string, error) {
	links := regexp.MustCompile(regexp.QuoteMeta(chat.plug.Origin) + `/projects/([A-Z]{2,6})\?item=([0-9a-fA-F-]{36})`)
	for i, match := range links.FindAllStringSubmatch(message, -1) {
		id, err := uuid.Parse(match[2])
		if err != nil || i == 5 {
			break
		}
		number, err := chat.itemsAs(chat.actor.ID).ItemNumber(ctx, match[1], id)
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

func (chat Bot) addChoices(ctx context.Context, known *commands.Context, selection string) error {
	key, _ := chat.ParseWorkKey(selection)
	states, err := chat.itemsAs(chat.actor.ID).BoardStates(ctx, key)
	if err != nil {
		return err
	}
	for _, state := range states {
		known.Statuses = append(known.Statuses, commands.Status{ID: state.ID.String(), Name: state.Name, Group: state.Group, Aliases: state.Aliases})
	}
	people, err := chat.itemsAs(chat.actor.ID).Choices(ctx, key, "assignee", "", 500)
	if err != nil {
		return err
	}
	for _, person := range people {
		known.People = append(known.People, commands.Person{ID: person.ID.String(), Name: person.Name})
	}
	return nil
}

// today is the sender's own date, so "tomorrow" means what they expect. Slack knows their time zone.
func (chat Bot) today(ctx context.Context) time.Time {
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
func (chat Bot) linkedPeople(ctx context.Context, members []string) ([]linkedPerson, error) {
	accounts, err := chat.q().LinkedSlackAccounts(ctx, queries.LinkedSlackAccountsParams{TeamID: chat.Account.TeamID, SlackUserIds: members})
	if err != nil || len(accounts) == 0 {
		return nil, err
	}
	ids := make([]uuid.UUID, len(accounts))
	for i, account := range accounts {
		ids[i] = account.PersonID
	}
	active, err := chat.directory().ActivePeople(ctx, ids)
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
func (chat Bot) namePeople(ctx context.Context, text string) (string, error) {
	members := commands.People(text)
	if len(members) == 0 {
		return text, nil
	}
	names, err := chat.peopleNames(ctx, members, 3)
	return commands.NamePeople(text, plainMarks(names)), err
}

// peopleNames uses kam names first, then asks Slack about a few others at the same time. An unknown name stays
// empty, which is better than losing the message.
func (chat Bot) peopleNames(ctx context.Context, members []string, lookups int) (map[string]string, error) {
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

func (chat Bot) change(ctx context.Context, intent commands.Intent, statuses []commands.Status, key string, item host.Item) (botReply, error) {
	change := botChange{Status: intent.Changes.Status, Priority: intent.Changes.Priority, Type: intent.Changes.Type, Assignee: intent.Changes.Assignee, Due: intent.Changes.Due}
	if change.Assignee == "me" {
		change.Assignee = chat.actor.ID.String()
	}
	if member := intent.Changes.Member; member != "" {
		people, err := chat.linkedPeople(ctx, []string{member})
		if err != nil {
			return botReply{}, err
		}
		if len(people) == 0 {
			return chat.itemReply("That person hasn't connected Slack to "+product.Name+" yet, so I can't match them. Choose them with Edit. Nothing was changed.", key, item, Button(updateAction, key, "Edit")), nil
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
			buttons = append(buttons, BotButton(fmt.Sprintf("apply:%d", i), support.Cut(status.Name, 75), BotChoice{Item: key, Change: &choice}))
		}
		return chat.itemReply("Which status should "+key+" have?", key, item, append(buttons, Button(updateAction, key, "Edit"))...), nil
	}
	var values []string
	for _, status := range statuses {
		if status.ID == change.Status {
			values = append(values, status.Name)
		}
	}
	if change.Priority != "" {
		values = append(values, botPriority(change.Priority))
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
	buttons = append(buttons, botPrimary("apply", "Apply", BotChoice{Item: key, Change: &change}), Button(updateAction, key, "Edit"))
	if intent.Text != "" {
		buttons = append(buttons, BotButton("comment", "Add as comment", chat.commentChoice(key, intent.Text)))
	}
	return chat.itemReply(question, key, item, buttons...), nil
}

func (chat Bot) comment(ctx context.Context, intent commands.Intent, key string, item host.Item) (botReply, error) {
	if utf8.RuneCountInString(intent.Text) > 2000 {
		return chat.itemReply("That is too long for one comment. Use up to 2,000 characters.", key, item, Button(commentAction, key, "Comment")), nil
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
func (chat Bot) openConversation(ctx context.Context) bool {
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

func (chat Bot) offerLink(key string, item host.Item) botReply {
	if !chat.Source.Valid() {
		return chat.itemReply("Only threads in a channel can be linked. Mention me in the thread you want to link.", key, item, Button(detailsAction, key, "Details"))
	}
	return chat.itemReply("Link this thread to "+key+"?", key, item, botPrimary("link", "Link thread", BotChoice{Item: key, Channel: chat.Source.Channel, Thread: chat.Source.Thread}))
}

func (chat Bot) offerCreate(ctx context.Context, intent commands.Intent, projects []host.Project) (botReply, error) {
	if len(projects) == 0 {
		return botReply{Text: ErrNoWritableProject.Error()}, nil
	}
	var thread *botThread
	var discussion commands.Discussion
	// Only the title is named here. The rest keeps its Slack members, whom saving it mentions.
	message := strings.TrimSpace(intent.Text + "\n" + intent.Details)
	var err error
	if intent.Text, err = chat.namePeople(ctx, intent.Text); err != nil {
		return botReply{}, err
	}
	named, certain := intent.Named, intent.Certain && intent.Action == commands.Create
	if intent.FromThread {
		read, found, problem, err := chat.startDiscussion(ctx, intent)
		if err != nil {
			return botReply{}, err
		}
		if problem != "" {
			choice := BotChoice{Files: chat.Files, Text: intent.Text, Details: intent.Details, Type: intent.Type, Priority: intent.Changes.Priority, Due: intent.Changes.Due, Project: intent.Project, Channel: chat.Source.Channel, Thread: chat.Source.Thread}
			return chat.PlainReply(problem, BotButton("form", "Create "+strings.ToLower(slackTypeLabels[intent.Type]), choice)), nil
		}
		thread, discussion = read, found
		due := intent.Changes.Due
		intent = found.Intent
		intent.Changes.Due = due
	}
	choice := BotChoice{Files: chat.Files, Discussion: thread, Text: intent.Text, Details: intent.Details, Type: intent.Type, Priority: intent.Changes.Priority, Due: intent.Changes.Due, Group: intent.Group, Project: intent.Project, Channel: chat.Source.Channel, Thread: chat.Source.Thread}
	if choice.Project == "" && len(projects) == 1 {
		choice.Project = projects[0].Key
	}
	unknown := named.Project
	missing, err := chat.fillNamed(ctx, &choice, named)
	if err != nil {
		return botReply{}, err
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
	if intent.Action == commands.Report {
		similar, err := chat.similar(ctx, message)
		if err != nil {
			return botReply{}, err
		}
		if len(similar) > 0 {
			text := icon.Question.Mark("Is this about one of these?")
			reply := botReply{Text: text, Blocks: []support.H{textSection(text)}}
			for i, item := range similar {
				key := fmt.Sprintf("%s-%d", item.ProjectKey, item.Number)
				var buttons []support.H
				if item.CanEdit && chat.Source.Valid() {
					buttons = append(buttons, BotButton(fmt.Sprintf("link:%d", i), "Link thread", BotChoice{Item: key, Channel: chat.Source.Channel, Thread: chat.Source.Thread}))
				}
				if item.CanEdit {
					buttons = append(buttons, BotButton(fmt.Sprintf("comment:%d", i), "Add as comment", chat.commentChoice(key, message)))
				}
				reply.Blocks = append(reply.Blocks, chat.itemRow(key, item.ID, item.Title, icon.Prefixed(item.StateIcon, item.State)), chat.buttons(append(buttons, Button(detailsAction, key, "Details"))...))
			}
			reply.Blocks = append(reply.Blocks, support.H{"type": "divider"}, chat.buttons(BotButton("form", "Create "+kind, choice)))
			return reply, nil
		}
	}
	if choice.Text == "" {
		return chat.PlainReply(icon.Question.Mark("What should the "+kind+" be called?"), botPrimary("form", "Create "+kind, choice)), nil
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
			return botReply{}, err
		}
		summary.State, summary.StateGroup, summary.StateIcon = state.Name, state.Group, state.Icon
	}
	title := "*" + slackEscape(choice.Text) + "*"
	blocks := []support.H{textSection(text), {"type": "section", "text": support.H{"type": "mrkdwn", "verbatim": true, "text": title}}}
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
		return botReply{Text: text, Blocks: append(blocks, chat.buttons(botPrimary("form", "Choose project", choice)))}, nil
	}
	// The menus need Slack to reach kam, like the buttons.
	if strings.HasPrefix(chat.interactionURL(), "https://") {
		blocks = append(blocks, choice.picks...)
	}
	return botReply{Text: text, Blocks: append(blocks, chat.buttons(botPrimary("create", "Create", choice), BotButton("form", "Edit first", choice)))}, nil
}

// fillNamed matches the status, labels and assignee a message names in the chosen project, and says what it can't.
// Without a project it lists what is left to choose in the form.
// Nothing is looked up in a project the sender can't write to, so a hidden project is never revealed.
func (chat Bot) fillNamed(ctx context.Context, choice *BotChoice, named commands.Named) ([]string, error) {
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
	choices := commands.Choices{Project: key, Me: chat.actor.ID.String(), Service: serviceName, Members: map[string]commands.Person{}}
	if named.Status != "" {
		states, err := chat.itemsAs(chat.actor.ID).BoardStates(ctx, key)
		if err != nil {
			return nil, err
		}
		for _, state := range states {
			choices.Statuses = append(choices.Statuses, commands.Status{ID: state.ID.String(), Name: state.Name, Group: state.Group, Aliases: state.Aliases})
		}
	}
	labelIcons := map[string]string{}
	if len(named.Labels) > 0 {
		labels, err := chat.itemsAs(chat.actor.ID).Labels(ctx, key)
		if err != nil {
			return nil, err
		}
		for _, label := range labels {
			choices.Labels = append(choices.Labels, commands.Label{ID: label.ID.String(), Name: label.Name})
			labelIcons[label.ID.String()] = label.Icon
		}
	}
	if named.Assignee != "" {
		people, err := chat.itemsAs(chat.actor.ID).Choices(ctx, key, "assignee", "", 500)
		if err != nil {
			return nil, err
		}
		for _, person := range people {
			choices.People = append(choices.People, commands.Person{ID: person.ID.String(), Name: person.Name})
		}
		if members := commands.People(named.Assignee); len(members) > 0 {
			linked, err := chat.linkedPeople(ctx, members)
			if err != nil {
				return nil, err
			}
			var unlinked []string
			for _, person := range linked {
				choices.Members[person.SlackUserID] = commands.Person{ID: person.ID.String(), Name: person.Name}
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
	matched := commands.MatchNamed(named, choices)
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

func (chat Bot) choiceState(ctx context.Context, choice BotChoice) (host.State, error) {
	if choice.Status != "" {
		states, err := chat.itemsAs(chat.actor.ID).BoardStates(ctx, choice.Project)
		if err != nil {
			return host.State{}, err
		}
		for _, state := range states {
			if state.ID.String() == choice.Status {
				return state, nil
			}
		}
		return host.State{}, pgx.ErrNoRows
	}
	return startingState(ctx, chat.itemsAs(chat.actor.ID), choice.Project, choice.Group)
}

// startingState is the first status of the suggested kind, or the project's usual one for new work, among the states
// of the project that items read.
func startingState(ctx context.Context, items host.ActingItems, key, group string) (host.State, error) {
	states, err := items.BoardStates(ctx, key)
	if err != nil {
		return host.State{}, err
	}
	for _, wanted := range []string{group, "unstarted", "backlog"} {
		for _, state := range states {
			if state.Group == wanted {
				return state, nil
			}
		}
	}
	if len(states) == 0 {
		return host.State{}, pgx.ErrNoRows
	}
	return states[0], nil
}

func (chat Bot) similar(ctx context.Context, text string) ([]host.Found, error) {
	return chat.itemsAs(chat.actor.ID).SimilarItems(ctx, support.Cut(text, 500), 3, false)
}

// recentWord asks for the most recently changed match, as in "is that recent restructure task done".
var recentWord = regexp.MustCompile(`(?i)\b(?:most )?(?:recent|recently|latest|newest|last)\b`)

func (chat Bot) find(ctx context.Context, search string) (botReply, error) {
	question := search
	recent := recentWord.MatchString(search)
	if recent {
		search = recentWord.ReplaceAllString(search, " ")
	}
	items, err := chat.itemsAs(chat.actor.ID).SimilarItems(ctx, support.Cut(search, 500), 4, recent)
	if err != nil {
		return botReply{}, err
	}
	if len(items) == 0 {
		reply := chat.PlainReply("No work items match that.", BotButton("form", "Create work item", BotChoice{Type: "task"}))
		return chat.orAsk(ctx, reply, question)
	}
	best := fmt.Sprintf("%s-%d", items[0].ProjectKey, items[0].Number)
	text, blocks, err := chat.Lookup(ctx, chat.Account.TeamID, chat.Account.SlackUserID, best)
	if err != nil {
		return botReply{}, err
	}
	reply := botReply{Text: text, Blocks: blocks}
	if len(items) > 1 {
		reply.Blocks = append(reply.Blocks, support.H{"type": "divider"}, kit.Note("Also related:"))
	}
	for _, item := range items[1:] {
		key := fmt.Sprintf("%s-%d", item.ProjectKey, item.Number)
		reply.Blocks = append(reply.Blocks, chat.compactRow(key, item.ID, item.Title, icon.Prefixed(item.StateIcon, item.State)))
	}
	return reply, nil
}

func (chat Bot) chooseItem(intent commands.Intent, items map[string]host.Item) botReply {
	text := icon.Question.Mark("You mentioned more than one work item. Which one do you mean? Nothing was changed.")
	if intent.Action == commands.Show {
		text = icon.Question.Mark("Which one do you want to see?")
	}
	reply := botReply{Text: text, Blocks: []support.H{textSection(text)}}
	for i, key := range intent.Items {
		item := items[key]
		buttons := []support.H{Button(detailsAction, key, "Details")}
		if item.CanEdit && intent.Action != commands.Show {
			buttons = append(buttons, Button(updateAction, key, "Edit"), BotButton(fmt.Sprintf("comment:%d", i), "Add as comment", chat.commentChoice(key, intent.Text)))
		}
		reply.Blocks = append(reply.Blocks, chat.itemRow(key, item.ID, item.Title, icon.Prefixed(item.StateIcon, item.State)), chat.buttons(buttons...))
	}
	return reply
}

// askNaming hands the message to Pilot AI, with the Slack members it mentions by name, so a reminder
// posted for them can mention them.
func (chat Bot) askNaming(ctx context.Context, reply botReply, message string) (botReply, error) {
	members := slices.DeleteFunc(commands.People(message), func(member string) bool { return member == chat.Bot })
	names, err := chat.peopleNames(ctx, members, 3)
	if err != nil {
		return botReply{}, err
	}
	reply.People = map[string]string{}
	for member, name := range names {
		if name != "" {
			reply.People[name] = member
		}
	}
	return chat.orAsk(ctx, reply, commands.NamePeople(message, plainMarks(names)))
}

// orAsk hands the message to Pilot AI when AI is on and the message is long enough to be a request rather than a
// typo or a bare key. A shorter one that the rules can't read, such as "yes, do", goes to Pilot where the person's
// session with it goes on. The reply is then shown only when Pilot can't answer, with its buttons.
func (chat Bot) orAsk(ctx context.Context, reply botReply, message string) (botReply, error) {
	short := len(strings.Fields(message)) < 3
	if short && (!chat.unclear || strings.TrimSpace(message) == "") {
		return reply, nil
	}
	ready, err := chat.pilot.Service().Ready(ctx, chat.tx)
	if err != nil || !ready {
		return reply, err
	}
	if short {
		talking, err := chat.pilot.Service().Talking(ctx, chat.tx, pilot.Message{Asker: pilot.Asker{ID: chat.actor.ID}, Surface: Kind, PlaceKey: chat.Place.Key, Ongoing: chat.Place.Ongoing})
		if err != nil || !talking {
			return reply, err
		}
	}
	reply.Ask = message
	return reply, nil
}

func (chat Bot) unsure(ctx context.Context, message string, missing []string) (botReply, error) {
	text := icon.Question.Mark("I'm not sure what you'd like to do. Nothing was changed. Include a work item key such as `ATL-42`, or say `help` for examples.")
	if len(missing) > 0 {
		text = icon.Problem.Mark("I can't find " + strings.Join(missing, " or ") + ", or you don't have access to it.")
	}
	title, details := commands.NameWork(message)
	title, err := chat.namePeople(ctx, title)
	return chat.PlainReply(text, BotButton("form", "Create work item", BotChoice{Files: chat.Files, Text: title, Details: details, Type: "task", Channel: chat.Source.Channel, Thread: chat.Source.Thread}),
		BotButton("comment", "Comment on work", chat.commentChoice("", message))), err
}

// commentChoice remembers the message being answered, so the comment can link back to it and keep its files.
func (chat Bot) commentChoice(key, text string) BotChoice {
	choice := BotChoice{Item: key, Text: text, Files: chat.Files}
	if chat.Source.Valid() {
		choice.Channel, choice.Thread, choice.Message = chat.Source.Channel, chat.Source.Thread, chat.Until
	}
	return choice
}

func (chat Bot) itemButtons(key, text string) []support.H {
	comment := Button(commentAction, key, "Comment")
	if text != "" {
		comment = BotButton("comment", "Add as comment", chat.commentChoice(key, text))
	}
	return []support.H{comment, Button(updateAction, key, "Edit"), Button(detailsAction, key, "Details")}
}

func textSection(text string) support.H {
	return support.H{"type": "section", "text": support.H{"type": "mrkdwn", "verbatim": true, "text": slackEscape(text)}}
}

func (chat Bot) compactRow(key string, id uuid.UUID, title, state string) support.H {
	project, _ := chat.ParseWorkKey(key)
	text := "<" + chat.slackWorkItemURL(project, id) + "|" + slackEscape(support.Cut(key+" · "+kit.Title(title), 110)) + ">"
	if state != "" {
		text += "  ·  " + slackEscape(state)
	}
	return support.H{"type": "section", "text": support.H{"type": "mrkdwn", "verbatim": true, "text": text}, "accessory": Button(detailsAction, key, "Details")}
}

func (chat Bot) itemRow(selection string, id uuid.UUID, title, detail string) support.H {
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
func (chat Bot) buttons(elements ...support.H) support.H {
	if !strings.HasPrefix(chat.interactionURL(), "https://") {
		return support.H{"type": "context", "elements": []support.H{kit.Plain("Open " + product.Name + " to continue.")}}
	}
	return support.H{"type": "actions", "elements": elements}
}

func (chat Bot) PlainReply(text string, buttons ...support.H) botReply {
	return botReply{Text: text, Blocks: []support.H{textSection(text), chat.buttons(buttons...)}}
}

func (chat Bot) itemReply(text, key string, item host.Item, buttons ...support.H) botReply {
	return botReply{Text: text, Blocks: []support.H{textSection(text), chat.itemRow(key, item.ID, item.Title, icon.Prefixed(item.StateIcon, item.State)), chat.buttons(buttons...)}}
}
