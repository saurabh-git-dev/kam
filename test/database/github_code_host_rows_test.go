package database

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// addGitHubCodeHostRows adds core's code host rows for GitHub rows a test inserted by hand: the site of the registered
// app and the login of each linked person.
func addGitHubCodeHostRows(ctx context.Context, t *testing.T, db *pgxpool.Pool) {
	t.Helper()
	if _, err := db.Exec(ctx, `WITH site AS (
 INSERT INTO code_host_sites(kind,name,installation_id,address) SELECT 'github','GitHub',active_installation_id,address FROM github_registered_apps
 ON CONFLICT (kind) DO UPDATE SET installation_id=EXCLUDED.installation_id,address=EXCLUDED.address)
INSERT INTO code_host_people(site,person_id,login) SELECT 'github',person_id,login FROM github_accounts
ON CONFLICT (site,person_id) DO UPDATE SET login=EXCLUDED.login`); err != nil {
		t.Fatal(err)
	}
}
