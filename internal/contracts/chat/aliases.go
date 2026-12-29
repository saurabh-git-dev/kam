package chat

import "kam/internal/contracts/host"

// The types that moved to the host services, under their old names until the chat provider asks those.
type (
	Reminders       = host.Reminders
	Sender          = host.Sender
	ItemAccess      = host.ItemAccess
	ThreadPost      = host.ThreadPost
	ThreadChange    = host.ThreadChange
	ReceivedFile    = host.ReceivedFile
	Attachment      = host.Attachment
	Reminder        = host.Reminder
	ReminderRefusal = host.ReminderRefusal
	Item            = host.Item
	Card            = host.Card
	ItemChoice      = host.ItemChoice
	State           = host.State
	Label           = host.Label
	Found           = host.Found
	OwnChange       = host.OwnChange
	PersonName      = host.PersonName
	Project         = host.Project
	Choice          = host.Choice
	Details         = host.Details
	Link            = host.Link
	File            = host.File
	Relation        = host.Relation
	Child           = host.Child
	Activity        = host.Activity
	Name            = host.Name
	ListQuery       = host.ListQuery
	ListItem        = host.ListItem
	NewItem         = host.NewItem
	ItemEdit        = host.ItemEdit
	BlockedWork     = host.BlockedWork
	Blocker         = host.Blocker
)

const TextLimit = host.TextLimit

var (
	Snoozes       = host.Snoozes
	ErrNoReminder = host.ErrNoReminder
)
