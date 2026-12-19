package accounts

import (
	"context"
	"strings"

	"kam/internal/core/accounts/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Session is a browser where someone is signed in. Provider is empty for a password; Device is empty for a session
// from before kam noted it.
type Session struct {
	CreatedAt pgtype.Timestamptz `json:"createdAt"`
	Current   bool               `json:"current" doc:"The session that asks"`
	Device    string             `json:"device"`
	ID        uuid.UUID          `json:"id"`
	Provider  string             `json:"provider"`
	UsedAt    pgtype.Timestamptz `json:"usedAt"`
}

// PersonSessions are the browsers where someone is signed in, the last used first; current marks the one that asks, if
// it is among them, and comes first.
func PersonSessions(ctx context.Context, db queries.DBTX, person, current uuid.UUID) ([]Session, error) {
	rows, err := queries.New(db).WebSessions(ctx, person)
	sessions := make([]Session, 0, len(rows))
	for _, row := range rows {
		one := Session{CreatedAt: row.CreatedAt, Current: row.ID == current, Device: row.Device, ID: row.ID, Provider: row.Provider, UsedAt: row.UsedAt}
		if one.Current {
			// The browser that asks comes first, so people find it at once.
			sessions = append([]Session{one}, sessions...)
		} else {
			sessions = append(sessions, one)
		}
	}
	return sessions, err
}

// EndPersonSession signs someone out of one browser. Its next request gets 401.
func EndPersonSession(ctx context.Context, db queries.DBTX, person, id uuid.UUID) (int64, error) {
	return queries.New(db).EndWebSession(ctx, queries.EndWebSessionParams{ID: id, PersonID: person})
}

// Device names a browser and its system from a User-Agent, such as "Chrome on Windows", so that people can tell
// their sessions apart. Only the name is kept, never the User-Agent.
func Device(agent string) string {
	browser := firstIn(agent, [][2]string{
		{"Edg/", "Edge"}, {"EdgA/", "Edge"}, {"EdgiOS/", "Edge"}, {"OPR/", "Opera"}, {"SamsungBrowser/", "Samsung Internet"},
		{"Firefox/", "Firefox"}, {"FxiOS/", "Firefox"}, {"CriOS/", "Chrome"}, {"Chrome/", "Chrome"}, {"Safari/", "Safari"},
	})
	system := firstIn(agent, [][2]string{
		{"Windows", "Windows"}, {"iPhone", "iPhone"}, {"iPad", "iPad"}, {"Android", "Android"}, {"CrOS", "ChromeOS"},
		{"Mac OS X", "macOS"}, {"Macintosh", "macOS"}, {"Linux", "Linux"},
	})
	switch {
	case browser != "" && system != "":
		return browser + " on " + system
	case browser != "":
		return browser
	}
	return system
}

// firstIn is the name of the first mark that the text has.
func firstIn(text string, marks [][2]string) string {
	for _, mark := range marks {
		if strings.Contains(text, mark[0]) {
			return mark[1]
		}
	}
	return ""
}
