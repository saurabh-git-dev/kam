package database

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"

	"kam/internal/core/ai"
	"kam/internal/core/app"
	"kam/internal/core/services"
	"kam/internal/database/migration"
	"kam/internal/integrations/all"

	"github.com/jackc/pgx/v5/pgxpool"
)

// allOpen fails when a saved secret is looked at with another scope than it was sealed with. It would be reported as lost.
func allOpen(t *testing.T, s *app.App) {
	t.Helper()
	if err := all.Register(); err != nil {
		t.Fatal(err)
	}
	opened, unreadable, err := services.New(s).CheckSealed(t.Context())
	if err != nil || len(unreadable) > 0 {
		t.Errorf("%d saved secrets open, not %v: %v", opened, unreadable, err)
	}
}

func TestSecretKey(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_SECRET_KEY_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_SECRET_KEY_DATABASE_URL to an empty test database")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	if err := all.Register(); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err, sql)
		}
	}
	text := func(sql string) (value string) {
		t.Helper()
		if err := db.QueryRow(ctx, sql).Scan(&value); err != nil {
			t.Fatal(err, sql)
		}
		return value
	}
	with := func(key *app.SecretKey) *services.Core {
		return services.New(&app.App{DB: db, IntegrationCipher: key, Origin: "https://kam.example.test"})
	}
	ours, others := newSecretKey(t, fakeSecretKey), newSecretKey(t, otherSecretKey)
	saved := func() string { return text(`SELECT secret_key_fingerprint FROM instance_settings`) }

	t.Run("of servers that start at once with two keys, those with one key win", func(t *testing.T) {
		errs := make([]error, 12)
		var all sync.WaitGroup
		for i := range errs {
			key := ours
			if i%2 == 1 {
				key = others
			}
			all.Go(func() { errs[i] = with(key).CheckSecretKey(ctx) })
		}
		all.Wait()
		won := 0
		if saved() == others.Fingerprint() {
			won = 1
		} else if saved() != ours.Fingerprint() {
			t.Fatal("neither key was saved:", saved())
		}
		for i, err := range errs {
			if (err == nil) != (i%2 == won) {
				t.Errorf("server %d: %v", i, err)
			}
		}
	})

	exec(`UPDATE instance_settings SET secret_key_fingerprint=''`)
	t.Run("the first start saves the key, and another key does not start", func(t *testing.T) {
		for range 2 {
			if err := with(ours).CheckSecretKey(ctx); err != nil || saved() != ours.Fingerprint() {
				t.Fatal(err, saved())
			}
		}
		err := with(others).CheckSecretKey(ctx)
		if err == nil || !strings.Contains(err.Error(), "had before") || !strings.Contains(err.Error(), "secret-key accept") {
			t.Fatal(err)
		}
		if saved() != ours.Fingerprint() {
			t.Fatal("the refused key was saved")
		}
	})

	exec(`INSERT INTO people(email,name) VALUES('ada@example.test','Ada')`)
	exec(`INSERT INTO webhooks(owner,name,url,events,sealed_secret) SELECT id,'Deploys','https://hook.example.test','{item.created}','no key opens this' FROM people WHERE name='Ada'`)
	exec(`INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,encrypted_token) VALUES('T1','Team','B1',$1)`, []byte("nor this, which is long enough"))
	exec(`INSERT INTO ai_accounts(provider,name,sealed_key,key_hint,position) VALUES('anthropic','Default',$1,'fake',0)`,
		ours.Seal(nil, nil, []byte("fake"), ai.KeyScope("anthropic")))

	t.Run("a database from before fingerprints has to have something that the key opens", func(t *testing.T) {
		exec(`UPDATE instance_settings SET secret_key_fingerprint=''`)
		if err := with(others).CheckSecretKey(ctx); err == nil || !strings.Contains(err.Error(), "integration.key") || saved() != "" {
			t.Fatal(err, saved())
		}
		if err := with(ours).CheckSecretKey(ctx); err != nil || saved() != ours.Fingerprint() {
			t.Fatal(err, saved())
		}
	})

	t.Run("somebody who lost the key accepts another, and is told what to enter again", func(t *testing.T) {
		kam := with(others)
		opened, unreadable, err := kam.CheckSealed(ctx)
		if err != nil || opened != 0 || len(unreadable) != 3 {
			t.Fatal(opened, unreadable, err)
		}
		if err := kam.AcceptSecretKey(ctx); err != nil {
			t.Fatal(err)
		}
		if err := kam.CheckSecretKey(ctx); err != nil {
			t.Fatal(err)
		}
		notice := text(`SELECT body FROM admin_notices WHERE kind='secret-key' AND dismissed_at IS NULL`)
		for _, want := range []string{"Anthropic", "Deploys", "bot token of the Slack app"} {
			if !strings.Contains(notice, want) {
				t.Errorf("the notice says nothing about %q: %s", want, notice)
			}
		}
		if text(`SELECT action FROM instance_history ORDER BY id DESC LIMIT 1`) != "Accepted another KAM_SECRET_KEY" {
			t.Error("the history doesn't say it")
		}
	})
}
