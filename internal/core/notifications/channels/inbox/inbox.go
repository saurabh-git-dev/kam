// Package inbox is the inbox as a channel: where every notice is kept for people to read in kam, and from which the
// other channels are told. It is always on, and core shows it itself.
package inbox

import "kam/internal/contracts/points/notification"

const Kind = "inbox"

var Channel = notification.Channel{Name: "Inbox", StoresNotices: true, DefaultReminders: true,
	// Core shows the inbox itself, with Markdown and buttons such as Snooze.
	Can: []notification.Capability{notification.Actions, notification.RichText}, Defaults: []notification.Rule{{
		Events: []string{"assignee", "assignment", "comment", "due date", "mention unwatched", "mention watched", "due_reminder", "overdue_reminder", "state", "unblocked", "reply", "reaction", "other"},
	}}}
