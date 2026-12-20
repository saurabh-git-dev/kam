package integration

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"kam/internal/core/webhooks"
)

func testWebhooks(t *testing.T, s suggestionTest) {
	type message struct {
		header http.Header
		body   string
	}
	var got []message
	answer := 200
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, message{r.Header, string(body)})
		w.WriteHeader(answer)
	}))
	defer receiver.Close()
	send := func() []message {
		t.Helper()
		got = nil
		if err := webhooks.NewService(&s.server).SendWebhooks(t.Context()); err != nil {
			t.Fatal(err)
		}
		return got
	}
	s.exec("DELETE FROM webhooks")
	// A project that only the member can open. The owner is an admin, whose role may open every project.
	project, item, secretProject, secretItem := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for i, one := range [][2]uuid.UUID{{project, item}, {secretProject, secretItem}} {
		s.exec("INSERT INTO projects(id,key,name) VALUES($1,$2,$2)", one[0], []string{"HKA", "HKB"}[i])
		s.exec("INSERT INTO project_states(project_id,name,state_group,position,icon,color) VALUES($1,'Todo','unstarted',0,'circle','#111111'),($1,'Done','completed',1,'done','#111111')", one[0])
		s.exec("INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member')", one[0], s.member)
		s.exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Fix the export',id,$3 FROM project_states WHERE project_id=$2 AND name='Todo'", one[1], one[0], s.member)
	}
	change := func(item uuid.UUID, field, old, next string) {
		t.Helper()
		if field == "comment" {
			s.exec(addComment, item, s.member, next)
			return
		}
		s.exec("INSERT INTO item_activities(item_id,actor,field,old_value,new_value) VALUES($1,$2,$3,$4,$5)", item, s.member, field, old, next)
	}

	s.call("member", "GET", "/webhooks", "", 403)
	// Each wrong body is answered 422 with a pointer to its field (ATL-225).
	for pointer, wrong := range map[string]string{
		"#/name":     `{"name":"","url":"https://a.example","events":["item.created"],"allProjects":true}`,
		"#/url":      `{"name":"A","url":"a.example","events":["item.created"],"allProjects":true}`,
		"#/events":   `{"name":"A","url":"https://a.example","events":[],"allProjects":true}`,
		"#/projects": `{"name":"A","url":"https://a.example","events":["item.created"]}`,
	} {
		if body := s.call("owner", "POST", "/webhooks", wrong, 422); !strings.Contains(body, `"pointer":"`+pointer+`"`) {
			t.Errorf("%s: %s", pointer, body)
		}
	}
	if body := s.call("owner", "POST", "/webhooks", `{"name":"A","url":"https://a.example","events":["other"],"allProjects":true}`, 422); !strings.Contains(body, `"pointer":"#/events"`) {
		t.Errorf("an unknown event: %s", body)
	}
	// Every wrong field comes back in one answer, and the old error member still says something.
	if body := s.call("owner", "POST", "/webhooks", `{"url":"","events":["nope"]}`, 422); !strings.Contains(body, `"pointer":"#/events"`) ||
		!strings.Contains(body, `"pointer":"#/url"`) || !strings.Contains(body, `"pointer":"#/name"`) || !strings.Contains(body, `"pointer":"#/projects"`) || !strings.Contains(body, `"error":`) {
		t.Errorf("not every wrong field: %s", body)
	}
	var made struct{ ID, Secret string }
	if err := json.Unmarshal([]byte(s.call("owner", "POST", "/webhooks", `{"name":"Automation","url":"`+receiver.URL+`/hook","events":["item.created","item.changed","comment.created"],"projects":["HKA"]}`, 201)), &made); err != nil {
		t.Fatal(err)
	}
	hook := "/webhooks/" + made.ID
	s.check(s.call("owner", "GET", "/webhooks", "", 200), true, `"projects":["HKA"]`, `"mine":true`, "/hook")
	s.check(s.call("owner", "GET", "/webhooks", "", 200), false, made.Secret)

	// The signature covers the ID, the time and the body.
	change(item, "created", "", "Fix the export")
	first := send()
	if len(first) != 1 {
		t.Fatal(first)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(made.Secret, "whsec_"))
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, raw)
	mac.Write([]byte(first[0].header.Get("webhook-id") + "." + first[0].header.Get("webhook-timestamp") + "." + first[0].body))
	if want := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil)); first[0].header.Get("webhook-signature") != want {
		t.Fatal(first[0].header)
	}
	s.check(first[0].body, true, `"type":"item.created"`, `"key":"HKA-1"`, `"name":"Todo"`)
	if len(send()) != 0 {
		t.Fatal("a message that arrived is not sent again")
	}

	// Names instead of IDs, no comment text unless it was asked for, and no credentials.
	s.exec("INSERT INTO item_activities(item_id,actor,field,old_value,new_value) SELECT $1,$2,'state',a.id::text,b.id::text FROM project_states a,project_states b WHERE a.project_id=$3 AND a.name='Todo' AND b.project_id=$3 AND b.name='Done'", item, s.member, project)
	s.check(send()[0].body, true, `"from":"Todo"`, `"to":"Done"`, `"field":"state"`)
	change(item, "description", "before", "a long secret plan")
	s.check(send()[0].body, false, "secret plan")
	const words = "Use password=hunter2hunter2 for the test"
	change(item, "comment", "", words)
	s.check(send()[0].body, false, "for the test")
	s.call("owner", "POST", hook, `{"name":"Automation","events":["comment.created"],"texts":true,"enabled":true,"projects":["HKA"]}`, 204)
	change(item, "comment", "", words)
	body := send()[0].body
	s.check(body, true, "for the test")
	s.check(body, false, "hunter2")
	change(item, "priority", "none", "high")
	change(secretItem, "comment", "", "elsewhere")
	if sent := send(); len(sent) != 0 {
		t.Fatal("neither this event nor this project was chosen", sent)
	}

	// It goes by what its owner can open, also for what already waits.
	s.exec("UPDATE webhooks SET owner=$1,all_projects=true WHERE id=$2", s.member, made.ID)
	change(secretItem, "comment", "", "one")
	if len(send()) != 1 {
		t.Fatal("its owner can open this project")
	}
	change(secretItem, "comment", "", "two")
	s.exec("DELETE FROM project_members WHERE project_id=$1", secretProject)
	if sent := send(); len(sent) != 0 {
		t.Fatal("its owner lost the project", sent)
	}
	change(secretItem, "comment", "", "three")
	if n := s.number("SELECT count(*) FROM webhook_deliveries WHERE due_at IS NOT NULL"); n != 0 {
		t.Fatal("nothing may wait", n)
	}
	// Someone else sees that it is there and can stop it, but cannot read or change it.
	others := s.call("owner", "GET", "/webhooks", "", 200)
	s.check(others, true, `"mine":false`)
	s.check(others, false, "/hook", "HKA")
	s.call("owner", "POST", hook, `{"name":"Mine now","events":["comment.created"],"texts":true,"enabled":true,"allProjects":true}`, 404)
	s.call("owner", "POST", hook+"/secret", `{}`, 404)
	s.call("owner", "POST", hook+"/test", `{}`, 404)
	s.check(s.call("owner", "GET", hook+"/deliveries", "", 200), false, "HKA")
	change(item, "comment", "", "four")
	s.call("owner", "POST", hook+"/stop", `{}`, 204)
	if sent := send(); len(sent) != 0 {
		t.Fatal("it is off", sent)
	}

	// Failing: it waits longer each time, gives up, and after three days it turns itself off.
	s.exec("UPDATE webhooks SET owner=$1 WHERE id=$2", s.owner, made.ID)
	s.call("owner", "POST", hook, `{"name":"Automation","events":["comment.created"],"enabled":true,"allProjects":true}`, 204)
	s.exec("DELETE FROM webhook_deliveries")
	answer = 500
	change(item, "comment", "", "five")
	same := ""
	for try := 1; try <= webhooks.WebhookTries; try++ {
		sent := send()
		if len(sent) != 1 {
			t.Fatal(try, sent)
		}
		if now := sent[0].header.Get("webhook-id"); now == "" || try > 1 && now != same {
			t.Fatal("every try has the same ID")
		} else {
			same = now
		}
		if len(send()) != 0 {
			t.Fatal("it waits before it tries again")
		}
		s.exec("UPDATE webhook_deliveries SET due_at=now() WHERE due_at IS NOT NULL")
	}
	if len(send()) != 0 {
		t.Fatal("it gave up")
	}
	s.check(s.call("owner", "GET", hook+"/deliveries", "", 200), true, `"status":500`, `"attempts":6`, `"dueAt":null`, `"item":"HKA-1"`)
	if s.number("SELECT count(*) FROM webhooks WHERE enabled") != 1 {
		t.Fatal("one failed message does not turn it off")
	}
	id, _, _ := strings.Cut(strings.Split(s.call("owner", "GET", hook+"/deliveries", "", 200), `"id":"`)[1], `"`)
	answer = 200
	s.call("owner", "POST", hook+"/deliveries/"+id, `{}`, 204)
	if len(send()) != 1 || s.number("SELECT count(*) FROM webhooks WHERE failing_since IS NULL") != 1 {
		t.Fatal("sending again works, and then it is healthy")
	}
	answer = 503
	s.exec("UPDATE webhooks SET failing_since=now()-interval '4 days'")
	change(item, "comment", "", "six")
	s.exec("UPDATE webhook_deliveries SET attempts=5 WHERE due_at IS NOT NULL")
	send()
	s.check(s.call("owner", "GET", "/webhooks", "", 200), true, `"enabled":false`, `"stopped":"failing"`)
	s.call("owner", "POST", hook, `{"name":"Automation","events":["comment.created"],"enabled":true,"allProjects":true}`, 204)
	answer = 410
	change(item, "comment", "", "seven")
	send()
	s.check(s.call("owner", "GET", "/webhooks", "", 200), true, `"enabled":false`, `"stopped":"gone"`)

	// A test works while it is off, a redirect is not followed, and an open address needs https.
	answer = 200
	s.call("owner", "POST", hook+"/test", `{}`, 204)
	s.check(send()[0].body, true, `"type":"test"`)
	s.exec("UPDATE webhooks SET url='http://93.184.215.14/hook'")
	s.call("owner", "POST", hook+"/test", `{}`, 204)
	send()
	s.check(s.call("owner", "GET", hook+"/deliveries", "", 200), true, "it has to start with https")
	s.exec("UPDATE webhooks SET url='http://169.254.169.254/latest'")
	s.call("owner", "POST", hook+"/test", `{}`, 204)
	send()
	if s.number("SELECT count(*) FROM webhook_deliveries WHERE problem LIKE 'kam may not%'") != 2 {
		t.Fatal("addresses that hand out credentials are never reached")
	}
	// A secret that cannot be opened ends the message as failed at the last try, instead of trying every minute.
	s.exec("DELETE FROM webhook_deliveries")
	s.exec("UPDATE webhooks SET url=$1,enabled=true,stopped='',failing_since=NULL,sealed_secret='\\x00'::bytea", receiver.URL+"/hook")
	change(item, "comment", "", "eight")
	unsent := func() {
		t.Helper()
		got = nil
		if err := webhooks.NewService(&s.server).SendWebhooks(t.Context()); err == nil || len(got) != 0 {
			t.Fatal("nothing goes out without its secret", err, got)
		}
	}
	unsent()
	if s.number("SELECT count(*) FROM webhook_deliveries WHERE due_at IS NOT NULL AND problem<>''") != 1 {
		t.Fatal("a try that cannot be sent is due again, and says why")
	}
	s.exec("UPDATE webhook_deliveries SET due_at=now(),attempts=$1", webhooks.WebhookTries+3)
	unsent()
	if s.number("SELECT count(*) FROM webhook_deliveries WHERE due_at IS NULL AND sent_at IS NULL AND problem LIKE '%secret%'") != 1 {
		t.Fatal("past the try limit it is given up")
	}
	s.call("owner", "POST", hook+"/remove", `{}`, 204)
	s.exec("DELETE FROM projects WHERE key IN ('HKA','HKB')")
}
