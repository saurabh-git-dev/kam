package database

import (
	accessq "kam/internal/core/access/queries"
	accountsq "kam/internal/core/accounts/queries"
	appq "kam/internal/core/app/queries"
	appsq "kam/internal/core/apps/queries"
	backupsq "kam/internal/core/backups/queries"
	boardq "kam/internal/core/board/queries"
	calendarq "kam/internal/core/calendar/queries"
	chatq "kam/internal/core/chat/queries"
	codehostsq "kam/internal/core/codehosts/queries"
	filesq "kam/internal/core/files/queries"
	hostq "kam/internal/core/host/queries"
	importsq "kam/internal/core/imports/queries"
	inboxq "kam/internal/core/inbox/queries"
	itemsq "kam/internal/core/items/queries"
	middlewareq "kam/internal/core/middleware/queries"
	notificationsq "kam/internal/core/notifications/queries"
	peopleq "kam/internal/core/people/queries"
	pilotq "kam/internal/core/pilot/queries"
	projectsq "kam/internal/core/projects/queries"
	settingsq "kam/internal/core/settings/queries"
	webhooksq "kam/internal/core/webhooks/queries"
	wikiq "kam/internal/core/wiki/queries"
)

// Each area's Queries has a name of its own, so that testQueries can embed them all.
type accessQueries = accessq.Queries
type accountsQueries = accountsq.Queries
type appQueries = appq.Queries
type appsQueries = appsq.Queries
type backupsQueries = backupsq.Queries
type boardQueries = boardq.Queries
type calendarQueries = calendarq.Queries
type chatQueries = chatq.Queries
type codehostsQueries = codehostsq.Queries
type filesQueries = filesq.Queries
type hostQueries = hostq.Queries
type importsQueries = importsq.Queries
type inboxQueries = inboxq.Queries
type itemsQueries = itemsq.Queries
type middlewareQueries = middlewareq.Queries
type notificationsQueries = notificationsq.Queries
type peopleQueries = peopleq.Queries
type pilotQueries = pilotq.Queries
type projectsQueries = projectsq.Queries
type settingsQueries = settingsq.Queries
type webhooksQueries = webhooksq.Queries
type wikiQueries = wikiq.Queries

type testQueries struct {
	*accessQueries
	*accountsQueries
	*appQueries
	*appsQueries
	*backupsQueries
	*boardQueries
	*calendarQueries
	*chatQueries
	*codehostsQueries
	*filesQueries
	*hostQueries
	*importsQueries
	*inboxQueries
	*itemsQueries
	*middlewareQueries
	*notificationsQueries
	*peopleQueries
	*pilotQueries
	*projectsQueries
	*settingsQueries
	*webhooksQueries
	*wikiQueries
}

func newTestQueries(db accessq.DBTX) testQueries {
	return testQueries{accessq.New(db), accountsq.New(db), appq.New(db), appsq.New(db), backupsq.New(db), boardq.New(db), calendarq.New(db), chatq.New(db), codehostsq.New(db), filesq.New(db), hostq.New(db), importsq.New(db), inboxq.New(db), itemsq.New(db), middlewareq.New(db), notificationsq.New(db), peopleq.New(db), pilotq.New(db), projectsq.New(db), settingsq.New(db), webhooksq.New(db), wikiq.New(db)}
}
