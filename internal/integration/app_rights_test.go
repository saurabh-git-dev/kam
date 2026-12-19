package integration

import (
	"encoding/json"
	"strings"
	"testing"

	"kam/internal/core/accounts/oauth"
	"github.com/google/uuid"
)

// testAppRights checks the two lists of an app, and that the role of the person counts as it is at that moment.
func testAppRights(t *testing.T, owner, person *browser, robin uuid.UUID, exec func(string, ...any), add func(...string) string, connect func(string, ...string) string, query func(string) string, api func(int, string, string, string)) {
	const work, wiki, inbox = "/api/v1/projects", "/api/v1/wiki", "/api/v1/inbox"
	id := add(oauth.ReadItems, oauth.ReadWiki, oauth.WriteWiki, oauth.WriteComments)
	// Nobody else signs in with it, changes it or gets a secret, not even an owner of this kam.
	if got := owner.call(400, "GET", "/api/oauth/request?"+query(id), nil); !strings.Contains(got, "someone else") {
		t.Fatal(got)
	}
	owner.call(404, "POST", "/api/own-apps", map[string]any{"id": id, "name": "Mine", "redirects": []string{"https://evil.example/"}, "rights": oauth.AllRights})
	owner.call(404, "POST", "/api/own-apps/secret", map[string]any{"id": id})
	owner.call(404, "POST", "/api/own-apps/remove", map[string]any{"id": id})
	owner.call(404, "POST", "/api/settings/machines/secret", map[string]any{"id": id})
	owner.call(404, "POST", "/api/settings/machines/remove", map[string]any{"id": id})
	if list := owner.call(200, "GET", "/api/settings/machines", nil); strings.Contains(list, id) {
		t.Fatal("the app of a person is shown to the workspace")
	}
	owner.call(404, "POST", "/api/settings/machines", map[string]any{"id": id, "name": "Mine", "rights": oauth.AllRights})

	// What the app may not ask for is not offered, and what was not ticked does not work.
	person.call(400, "POST", "/api/oauth/approve", map[string]any{"query": query(id), "allow": true, "rights": []string{oauth.ReadInbox}})
	token := connect(id, oauth.ReadWiki, oauth.WriteComments)
	api(200, "GET", wiki, token)
	api(403, "GET", work, token)
	api(403, "GET", inbox, token)
	api(403, "POST", wiki, token)
	api(403, "POST", work+"/X/items", token)
	// Allowed, but there is no such item.
	api(400, "POST", work+"/X/items/x/comments", token)

	// The person changes it later, within what the app may ask for.
	var list []struct {
		ID              string
		Rights, Blocked []string
		Stopped         string
	}
	read := func() {
		t.Helper()
		list = nil
		if err := json.Unmarshal(listItems(person.call(200, "GET", "/api/connected-apps", nil)), &list); err != nil || len(list) == 0 {
			t.Fatal(err, list)
		}
	}
	read()
	connection := "/api/connected-apps/" + list[0].ID
	owner.call(404, "POST", connection, map[string]any{"rights": []string{oauth.ReadWiki}})
	for _, bad := range [][]string{{}, {oauth.ReadInbox}, {"people.manage"}} {
		person.call(422, "POST", connection, map[string]any{"rights": bad})
	}
	person.call(204, "POST", connection, map[string]any{"rights": []string{oauth.ReadItems, oauth.ReadWiki, oauth.WriteWiki}})
	api(200, "GET", work, token)
	api(403, "POST", work+"/X/items/x/comments", token)
	// Files can be from items and from the wiki, so they need both.
	api(200, "GET", "/api/v1/files?ids="+uuid.NewString(), token)

	// The owner of the app allows less. That counts at once.
	person.call(204, "POST", "/api/own-apps", map[string]any{"id": id, "name": "Narrow", "redirects": []string{"https://app.example.test/callback?kept=1"}, "rights": []string{oauth.ReadWiki, oauth.WriteWiki}})
	api(403, "GET", work, token)
	api(403, "GET", "/api/v1/files?ids="+uuid.NewString(), token)
	api(200, "GET", wiki, token)

	// Another role takes away what it does not allow, and gives it back. Nobody has to touch the app.
	exec("INSERT INTO roles(kind,id,name,about,fixed,position) VALUES('instance','narrow','Narrow','',false,9)")
	exec("INSERT INTO role_permissions(kind,role,permission) VALUES('instance','narrow','apps.create'),('instance','narrow','wiki.read')")
	var before string
	for _, role := range []string{"admin", "member", "viewer"} {
		if strings.Contains(person.call(200, "GET", "/api/me", nil), `"role":"`+role+`"`) {
			before = role
		}
	}
	role := func(id string) { exec("UPDATE members SET role=$1 WHERE person_id=$2", id, robin) }
	role("narrow")
	api(200, "GET", wiki, token)
	api(403, "POST", wiki, token)
	if read(); strings.Join(list[0].Blocked, "") != oauth.WriteWiki || list[0].Stopped != "" {
		t.Fatal(list)
	}
	exec("DELETE FROM role_permissions WHERE role='narrow' AND permission='wiki.read'")
	api(403, "GET", wiki, token)
	exec("INSERT INTO role_permissions(kind,role,permission) VALUES('instance','narrow','wiki.read')")
	// Without the permission for apps, it stops. The person can still remove it, but not add another.
	exec("DELETE FROM role_permissions WHERE role='narrow' AND permission='apps.create'")
	api(403, "GET", wiki, token)
	person.call(400, "GET", "/api/oauth/request?"+query(id), nil)
	person.call(403, "POST", "/api/own-apps", map[string]any{"name": "More", "redirects": []string{"https://app.example.test/"}, "rights": oauth.AllRights})
	if read(); list[0].Stopped == "" {
		t.Fatal(list)
	}
	role(before)
	api(200, "GET", wiki, token)
	exec("DELETE FROM roles WHERE id='narrow'")

	// The switch of the workspace stops all of them.
	owner.call(204, "POST", "/api/settings/rules", map[string]any{"passwordLogin": true, "ownApps": false})
	api(403, "GET", wiki, token)
	person.call(409, "POST", "/api/own-apps", map[string]any{"name": "More", "redirects": []string{"https://app.example.test/"}, "rights": oauth.AllRights})
	owner.call(204, "POST", "/api/settings/rules", map[string]any{"passwordLogin": true, "ownApps": true})
	api(200, "GET", wiki, token)
	person.call(204, "POST", "/api/own-apps/remove", map[string]any{"id": id})
	api(401, "GET", wiki, token)
}
