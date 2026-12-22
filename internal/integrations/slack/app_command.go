package slack

import (
	"cmp"
	"context"
	"regexp"
	"slices"
	"strings"

	"kam/deploy/slack"
	"kam/internal/integrations/slack/queries"
)

// commandName is what Slack allows after the "/" of a slash command.
var commandName = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

// builtInCommands are Slack's own slash commands, which an app cannot take.
var builtInCommands = []string{
	"active", "apps", "archive", "away", "call", "collapse", "dm", "expand", "feed", "help", "invite", "join", "kick",
	"leave", "me", "msg", "mute", "open", "prefs", "remind", "remove", "rename", "search", "shortcuts", "shrug", "star",
	"status", "topic", "who",
}

// parseCommand gives the slash command, with its "/", for what Root typed with or without one. Nothing typed is the
// product's name. A problem is a sentence for Root.
func parseCommand(input string) (command, problem string) {
	name := strings.TrimPrefix(strings.TrimSpace(input), "/")
	if name == "" {
		return slack.DefaultCommand, ""
	}
	if !commandName.MatchString(name) {
		return "", "Use up to 32 lowercase letters, digits, dashes or underscores, such as " + slack.DefaultCommand + "."
	}
	if slices.Contains(builtInCommands, name) {
		return "", "/" + name + " is one of Slack's own commands. Choose another."
	}
	return "/" + name, ""
}

// appCommands are the slash commands kam answers: the one Root chose, and the one the app in Slack still has until
// it is updated with that.
type appCommands struct{ Current, Applied string }

func readCommands(ctx context.Context, q *queries.Queries) (appCommands, error) {
	app, err := q.GetSlackApp(ctx)
	return appCommands{Current: cmp.Or(app.Command, slack.DefaultCommand), Applied: app.AppliedCommand}, err
}

// Accepts reports whether kam answers command. The command apps had before it was the product's name still works for
// one release.
func (a appCommands) Accepts(command string) bool {
	return command != "" && (command == a.Current || command == a.Applied || command == slack.OldCommand)
}
