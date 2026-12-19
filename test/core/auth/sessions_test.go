//go:build e2e

package auth

import (
	"testing"

	"kam/test/harness"
)

type session struct {
	ID       string `json:"id"`
	Current  bool   `json:"current"`
	Device   string `json:"device"`
	Provider string `json:"provider"`
}

func sessionsOf(t *testing.T, c *harness.Client, path string) []session {
	t.Helper()
	var page struct {
		Items []session `json:"items"`
	}
	c.Get(t, path).Want(200).JSON(&page)
	return page.Items
}

// signedOut checks that a browser's session ended: its access cookie sends it to renew, and renewing is refused.
func signedOut(t *testing.T, c *harness.Client) {
	t.Helper()
	c.Get(t, "/api/me").Want(302, 401)
	c.Get(t, "/api/oauth/continue?to=%2Fapi%2Fme").Want(401)
}

// other is the session that is not the one asking.
func other(t *testing.T, sessions []session) session {
	t.Helper()
	for _, one := range sessions {
		if !one.Current {
			return one
		}
	}
	t.Fatalf("no other session in %+v", sessions)
	return session{}
}

func TestSessions(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	me := people.Outsider

	t.Run("someone sees their browsers, and ending one signs that browser out", func(t *testing.T) {
		second, answer := login(t, env, "outsider-phone", "outsider@example.test", harness.Password)
		answer.Want(204)
		sessions := sessionsOf(t, me, "/api/sessions")
		if len(sessions) != 2 {
			t.Fatalf("sessions are %+v, want two", sessions)
		}
		current := 0
		for _, one := range sessions {
			if one.Current {
				current++
				me.Post(t, "/api/sessions/"+one.ID+"/remove", nil).Want(409)
			}
		}
		if current != 1 {
			t.Errorf("%d sessions are current, want one", current)
		}
		me.Post(t, "/api/sessions/"+other(t, sessions).ID+"/remove", nil).Want(204)
		signedOut(t, second)
		me.Get(t, "/api/me").Want(200)
	})

	t.Run("signing out everywhere else keeps this browser", func(t *testing.T) {
		second, _ := login(t, env, "outsider-tablet", "outsider@example.test", harness.Password)
		me.Post(t, "/api/sessions/remove-others", nil).Want(204)
		signedOut(t, second)
		me.Get(t, "/api/me").Want(200)
	})

	t.Run("nobody ends someone else's session as their own", func(t *testing.T) {
		mine := sessionsOf(t, me, "/api/sessions")
		people.Member.Post(t, "/api/sessions/"+mine[0].ID+"/remove", nil).Want(404)
		me.Get(t, "/api/me").Want(200)
	})

	t.Run("an admin who manages people sees and ends their sessions; a member can't", func(t *testing.T) {
		var list struct {
			Items []struct {
				ID    string `json:"id"`
				Email string `json:"email"`
			} `json:"items"`
		}
		people.Admin.Get(t, "/api/settings/people").Want(200).JSON(&list)
		id := ""
		for _, one := range list.Items {
			if one.Email == "outsider@example.test" {
				id = one.ID
			}
		}
		path := "/api/settings/people/" + id + "/sessions"
		people.Member.Get(t, path).Want(403)
		sessions := sessionsOf(t, people.Admin, path)
		if len(sessions) != 1 || sessions[0].Current {
			t.Fatalf("the admin sees %+v, want the outsider's one session, not current", sessions)
		}
		people.Member.Post(t, path+"/"+sessions[0].ID+"/remove", nil).Want(403)
		people.Admin.Post(t, path+"/"+sessions[0].ID+"/remove", nil).Want(204)
		signedOut(t, me)
		people.Admin.Post(t, path+"/"+sessions[0].ID+"/remove", nil).Want(404)
	})
}
