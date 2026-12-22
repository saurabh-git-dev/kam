package slack

import (
	"testing"

	"kam/deploy/slack"
)

func TestParseCommand(t *testing.T) {
	for input, want := range map[string]string{"": slack.DefaultCommand, "/": slack.DefaultCommand, " bob ": "/bob", "/bob": "/bob", "team_desk-2": "/team_desk-2"} {
		if command, problem := parseCommand(input); command != want || problem != "" {
			t.Errorf("%q: got %q, %q", input, command, problem)
		}
	}
	for _, input := range []string{"Bob", "bob bot", "/bob/", "b.ob", "abcdefghijklmnopqrstuvwxyz1234567", "/remind", "invite", "help"} {
		if command, problem := parseCommand(input); command != "" || problem == "" {
			t.Errorf("%q: accepted as %q", input, command)
		}
	}
	if _, problem := parseCommand("/remind"); problem != "/remind is one of Slack's own commands. Choose another." {
		t.Errorf("unclear refusal: %q", problem)
	}
}

func TestCommandsAccepted(t *testing.T) {
	commands := appCommands{Current: "/bob", Applied: "/kam"}
	for command, want := range map[string]bool{"/bob": true, "/kam": true, slack.OldCommand: true, "/carl": false, "": false} {
		if commands.Accepts(command) != want {
			t.Errorf("%q: want %v", command, want)
		}
	}
	if (appCommands{Current: "/bob"}).Accepts("/kam") {
		t.Error("a command the app no longer has is still answered")
	}
}
