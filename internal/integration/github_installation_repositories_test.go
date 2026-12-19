package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"kam/internal/core"
	accessq "kam/internal/core/access/queries"
	"kam/internal/core/app"

	"github.com/jackc/pgx/v5"
)

type installationAccessDB struct {
	accessq.DBTX
	t           *testing.T
	permissions []string
}

type installationAccessRow func(...any) error

func (f installationAccessRow) Scan(values ...any) error { return f(values...) }

func (db installationAccessDB) QueryRow(_ context.Context, query string, _ ...any) pgx.Row {
	return installationAccessRow(func(values ...any) error {
		switch {
		case strings.HasPrefix(query, "-- name: SessionPerson "):
			*(values[3].(*string)) = "some role"
			*(values[4].(*[]string)) = db.permissions
			*(values[6].(*bool)) = true
		case strings.HasPrefix(query, "-- name: GetRegisteredGitHubApp ") && slices.Contains(db.permissions, "integrations.manage"):
			return pgx.ErrNoRows
		default:
			db.t.Fatalf("unexpected repository query: %s", strings.SplitN(query, "\n", 2)[0])
		}
		return nil
	})
}

// Begin is for the stores of providers, which read only outside a transaction here.
func (db installationAccessDB) Begin(context.Context) (pgx.Tx, error) {
	db.t.Fatal("unexpected transaction")
	return nil, nil
}

func TestGitHubInstalledRepositoryRouteRequiresPermission(t *testing.T) {
	for permission, expected := range map[string]int{"integrations.manage": http.StatusOK, "people.manage": http.StatusForbidden, "items.write": http.StatusForbidden} {
		t.Run(permission, func(t *testing.T) {
			db := installationAccessDB{t: t, permissions: []string{permission}}
			handler := core.Handler(app.App{SharedDB: db, ProviderDB: db})
			req := httptest.NewRequest(http.MethodGet, "/api/v1/integrations/github/installed-repositories", nil)
			req.AddCookie(&http.Cookie{Name: "kam_access", Value: "test-session"})
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)
			if recorder.Code != expected {
				t.Fatalf("received HTTP %d, want %d", recorder.Code, expected)
			}
		})
	}
}
