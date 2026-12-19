package integration

import (
	"strings"
	"testing"
)

// testBackgroundWork checks that only Root reads how background work went, and that readiness follows it.
func testBackgroundWork(t *testing.T, owner, person *browser, exec func(string, ...any)) {
	const path = "/api/settings/background-work"
	anyone := &browser{t: t, handler: owner.handler}
	exec(`DELETE FROM background_work`)
	anyone.call(204, "GET", "/api/health", nil)
	if got := anyone.call(503, "GET", "/api/ready", nil); !strings.Contains(got, "No background work") {
		t.Fatal(got)
	}

	exec(`INSERT INTO background_work(name,ran_at,ok_at,failures,doing,error,error_at) VALUES('email',now(),now()-interval '1 hour',4,'Sending an email','smtp.example.test: refused',now())`)
	anyone.call(204, "GET", "/api/ready", nil)
	got := owner.call(200, "GET", path, nil)
	if !strings.Contains(got, `"failures":4`) || !strings.Contains(got, "smtp.example.test: refused") {
		t.Fatal(got)
	}
	// An admin who is not Root, and someone signed out, see nothing of it.
	person.call(403, "GET", path, nil)
	person.call(403, "POST", path+"/clear", map[string]any{"name": "email"})
	anyone.call(401, "GET", path, nil)

	owner.call(204, "POST", path+"/clear", map[string]any{"name": "email"})
	if got := owner.call(200, "GET", path, nil); strings.Contains(got, "refused") || !strings.Contains(got, `"failures":4`) {
		t.Fatal(got)
	}

	// Work that stopped some minutes ago no longer counts as ready.
	exec(`UPDATE background_work SET ran_at=now()-interval '10 minutes'`)
	anyone.call(503, "GET", "/api/ready", nil)
}

// testBackupRights checks that only Root sees and changes backups, restores, and the sign-in a restore turned off.
func testBackupRights(t *testing.T, owner, person *browser) {
	anyone := &browser{t: t, handler: owner.handler}
	if got := owner.call(200, "GET", "/api/settings/backups", nil); !strings.Contains(got, `"keepDays":14`) || !strings.Contains(got, `"databaseEveryHours":12`) {
		t.Fatal(got)
	}
	owner.call(200, "GET", "/api/settings/sign-in-paused", nil)
	owner.call(200, "GET", "/api/settings/notices", nil)
	// Without storage there is nothing to list or run.
	owner.call(409, "GET", "/api/settings/backups/list", nil)
	owner.call(409, "POST", "/api/settings/backups/run", map[string]any{"kind": "database"})
	owner.call(422, "POST", "/api/settings/backups/restore", map[string]any{"key": "x", "confirm": "not the name"})
	for _, call := range [][2]string{{"GET", "/backups"}, {"POST", "/backups"}, {"POST", "/backups/test"}, {"POST", "/backups/run"},
		{"GET", "/backups/list"}, {"POST", "/backups/check"}, {"POST", "/backups/restore"}, {"GET", "/sign-in-paused"},
		{"POST", "/sign-in-paused/resume"}, {"GET", "/notices"}, {"POST", "/notices/dismiss"}} {
		person.call(403, call[0], "/api/settings"+call[1], map[string]any{})
		anyone.call(401, call[0], "/api/settings"+call[1], map[string]any{})
	}
	// How a restore goes is open to all, since nobody is signed in after one. It says nothing else.
	if got := anyone.call(200, "GET", "/api/restore-status", nil); !strings.Contains(got, `"running":false`) {
		t.Fatal(got)
	}
}

// testTimeZone checks that people choose only a time zone that exists, or none.
func testTimeZone(t *testing.T, person *browser) {
	if got := person.call(200, "POST", "/api/time-zone", map[string]any{"timeZone": "Asia/Kolkata"}); !strings.Contains(got, "Asia/Kolkata") {
		t.Fatal(got)
	}
	if got := person.call(200, "GET", "/api/me", nil); !strings.Contains(got, `"timeZone":"Asia/Kolkata"`) {
		t.Fatal(got)
	}
	person.call(422, "POST", "/api/time-zone", map[string]any{"timeZone": "Mars/Olympus"})
	// Browsers still give some old names, which the database only knows by their new ones.
	if got := person.call(200, "POST", "/api/time-zone", map[string]any{"timeZone": "Asia/Calcutta"}); !strings.Contains(got, `"Asia/Kolkata"`) {
		t.Fatal(got)
	}
	if got := person.call(200, "GET", "/api/time-zones", nil); !strings.Contains(got, `"Asia/Kolkata"`) || !strings.Contains(got, `"Europe/Berlin"`) || strings.Contains(got, `"Etc/`) {
		t.Fatal(got[:min(len(got), 300)])
	}
	person.call(200, "POST", "/api/time-zone", map[string]any{"timeZone": ""})
}
