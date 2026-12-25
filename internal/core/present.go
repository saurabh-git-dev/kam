package core

import (
	"kam/internal/core/accounts"
	"kam/internal/core/apps"
	backupsq "kam/internal/core/backups/queries"
	boardq "kam/internal/core/board/queries"
	"kam/internal/core/calendar"
	"kam/internal/core/codehosts"
	"kam/internal/core/inbox"
	inboxq "kam/internal/core/inbox/queries"
	itemsq "kam/internal/core/items/queries"
	peopleq "kam/internal/core/people/queries"
	"kam/internal/core/pilot"
	pilotq "kam/internal/core/pilot/queries"
	projectsq "kam/internal/core/projects/queries"
	settingsq "kam/internal/core/settings/queries"
	"kam/internal/core/spec"
	wikiq "kam/internal/core/wiki/queries"
)

// present names the fields of database rows, and of answers copied from them, that are never null, though sqlc
// reads a NOT NULL timestamptz as pgtype.Timestamptz, which can be. The answer check in the integration tests holds
// every real answer to it.
func present(registry *spec.Registry) {
	registry.Present(inbox.Entry{}, "at")
	registry.Present(inboxq.ReminderEntriesRow{}, "createdAt")
	registry.Present(wikiq.WikiPageRow{}, "updatedAt")
	registry.Present(wikiq.DeletedWikiPagesRow{}, "deletedAt")
	registry.Present(wikiq.WikiVersionsRow{}, "editedAt")
	registry.Present(wikiq.WikiVersionRow{}, "editedAt")
	registry.Present(wikiq.ListWikiFilesRow{}, "createdAt")
	registry.Present(wikiq.TextFilesRow{}, "createdAt")
	registry.Present(itemsq.ItemDetailsRow{}, "createdAt", "updatedAt")
	registry.Present(itemsq.ItemHistoryRow{}, "at")
	registry.Present(itemsq.ListAttachmentsRow{}, "createdAt")
	registry.Present(itemsq.ListItemLinksRow{}, "createdAt")
	registry.Present(itemsq.TextVersionsRow{}, "editedAt")
	registry.Present(boardq.BoardItemsRow{}, "createdAt", "updatedAt")
	registry.Present(projectsq.UnreadProjectChangesRow{}, "at")
	registry.Present(projectsq.RecentProjectChangesRow{}, "at")
	registry.Present(codehosts.DevelopmentEvent{}, "at")
	registry.Present(settingsq.AdminNoticesRow{}, "at")
	registry.Present(settingsq.IntegrationError{}, "at")
	registry.Present(settingsq.InstanceHistoryRow{}, "at")
	registry.Present(backupsq.PausedSignInRow{}, "pausedAt")
	registry.Present(settingsq.BackgroundWork{}, "ranAt")
	registry.Present(pilotq.AIChatsRow{}, "usedAt")
	registry.Present(pilot.ItemSummaryAnswer{}, "createdAt")
	registry.Present(pilotq.AIRequestsByDayRow{}, "day")
	registry.Present(pilotq.RatingNotesRow{}, "createdAt")
	registry.Present(apps.ConnectedApp{}, "createdAt", "usedAt")
	registry.Present(apps.OwnApp{}, "createdAt")
	registry.Present(accounts.Passkey{}, "createdAt")
	registry.Present(accounts.Session{}, "createdAt", "usedAt")
	registry.Present(calendar.CalendarLinkDates{}, "createdAt")
	registry.Present(peopleq.InstancePeopleRow{}, "createdAt")
}
