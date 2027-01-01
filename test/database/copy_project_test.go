package database

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"kam/internal/core"
	"kam/internal/core/app"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCopyProject(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_PROJECT_COPY_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_PROJECT_COPY_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := upToDate(ctx, db); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	people := map[string]uuid.UUID{}
	for _, name := range []string{"lead", "editor", "left", "outsider"} {
		people[name] = uuid.New()
		exec("WITH p AS (INSERT INTO people(id,email,name) VALUES ($1,$2,$3)) INSERT INTO person_roles(person_id,role) VALUES ($1,'member')", people[name], name+"@example.test", name)
		if err := startTestSession(ctx, newTestQueries(db), name, people[name]); err != nil {
			t.Fatal(err)
		}
	}
	handler := core.Handler(app.App{DB: db, Origin: "https://kam.example.test"})
	create := func(t *testing.T, as, body string, want int) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://kam.example.test")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: as})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", as, body, res.Code, want, res.Body)
		}
		return res.Body.String()
	}
	// rows gives one line for each row of a query about the project $1, which must give text.
	rows := func(t *testing.T, key, sql string) string {
		t.Helper()
		var text string
		if err := db.QueryRow(ctx, "SELECT coalesce(string_agg(x.line,E'\\n' ORDER BY x.n),'') FROM (SELECT q.line,row_number() OVER () AS n FROM ("+sql+") q(line)) x", key).Scan(&text); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return text
	}
	expect := func(t *testing.T, what, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("%s:\n%s\nwant:\n%s", what, got, want)
		}
	}
	const (
		of        = " JOIN projects p ON p.id=x.project_id WHERE p.key=$1 "
		states    = "SELECT concat_ws('|',x.name,x.state_group,x.position,x.aliases,x.icon,x.color) FROM project_states x" + of + "ORDER BY x.position,x.name"
		labels    = "SELECT concat_ws('|',x.name,x.color,x.icon,x.position,x.default_key) FROM labels x" + of + "ORDER BY x.position,x.name"
		fields    = "SELECT concat_ws('|',x.name,x.kind,x.hint,(SELECT string_agg(o.name,',' ORDER BY o.position) FROM project_field_options o WHERE o.field_id=x.id)) FROM project_fields x" + of + "ORDER BY x.position"
		templates = "SELECT concat_ws('|',x.name,x.title,x.priority,x.description,(SELECT string_agg(l.name,',' ORDER BY a.n) FROM unnest(x.label_ids) WITH ORDINALITY a(id,n) JOIN labels l ON l.id=a.id AND l.project_id=x.project_id),cardinality(x.label_ids)) FROM item_templates x" + of + "ORDER BY x.name"
		pilot     = "SELECT concat_ws('|',x.mode,x.read_files,x.read_code,x.read_source,x.in_comments) FROM pilot_project_settings x" + of
		members   = "SELECT u.name||'|'||x.role FROM project_members x JOIN people u ON u.id=x.person_id" + of + "ORDER BY u.name"
		rule      = "SELECT blocked_rule FROM projects WHERE key=$1"
		views     = "SELECT x.name||'|'||(SELECT string_agg(c->>'name'||':'||(SELECT string_agg(s.name,'+' ORDER BY s.position) FROM project_states s WHERE s.project_id=p.id AND c->'states' ? s.id::text),',') FROM jsonb_array_elements(x.display->'columns') c) FROM saved_views x" + of
	)

	create(t, "lead", `{"key":"SRC","name":"Source"}`, 201)
	create(t, "lead", `{"key":"PLAIN","name":"Plain"}`, 201)
	defaultStates, defaultLabels := rows(t, "PLAIN", states), rows(t, "PLAIN", labels)
	if strings.Count(defaultStates, "\n") != 5 || strings.Count(defaultLabels, "\n") != 8 {
		t.Fatalf("a project on its own starts with:\n%s\n%s", defaultStates, defaultLabels)
	}

	exec(`DELETE FROM project_states s USING projects p WHERE p.id=s.project_id AND p.key='SRC' AND s.name IN ('Review','Cancelled')`)
	exec(`UPDATE project_states s SET name='Building',aliases='{wip,doing}',icon='star',color='#123456' FROM projects p WHERE p.id=s.project_id AND p.key='SRC' AND s.name='In Progress'`)
	exec(`DELETE FROM labels l USING projects p WHERE p.id=l.project_id AND p.key='SRC' AND l.name NOT IN ('Triage','Blocked','Bug')`)
	exec(`UPDATE labels l SET name='Stuck',color='#abcdef' FROM projects p WHERE p.id=l.project_id AND p.key='SRC' AND l.name='Blocked'`)
	exec(`INSERT INTO labels(project_id,name,color,icon,position) SELECT id,'Design','#111111','pen',9 FROM projects WHERE key='SRC'`)
	exec(`INSERT INTO project_fields(project_id,name,kind,hint,position,archived_at) SELECT p.id,f.name,f.kind,f.hint,f.position,f.archived_at FROM projects p,
 (VALUES ('Size','choice','How big',1,NULL::timestamptz),('Link','link','',0,NULL),('Old','text','',2,now())) f(name,kind,hint,position,archived_at) WHERE p.key='SRC'`)
	exec(`INSERT INTO project_field_options(field_id,name,position,archived) SELECT f.id,o.name,o.position,o.archived FROM project_fields f,
 (VALUES ('Small',2,false),('Large',0,false),('Medium',1,false),('Huge',3,true)) o(name,position,archived) WHERE f.name='Size'`)
	exec(`INSERT INTO item_templates(project_id,name,title,priority,description,label_ids)
 SELECT p.id,'Report','Broken: ','high','Steps',ARRAY(SELECT l.id FROM labels l WHERE l.project_id=p.id AND l.name IN ('Design','Bug') ORDER BY l.name DESC)||gen_random_uuid() FROM projects p WHERE p.key='SRC'`)
	exec("UPDATE projects SET blocked_rule='strict' WHERE key='SRC'")
	exec("INSERT INTO pilot_project_settings(project_id,mode,read_files,read_code,in_comments) SELECT id,'read',true,true,false FROM projects WHERE key='SRC'")
	exec("INSERT INTO project_members(project_id,person_id,role) SELECT p.id,x.id,x.role FROM projects p,(VALUES ($1::uuid,'member'),($2::uuid,'viewer')) x(id,role) WHERE p.key='SRC'", people["editor"], people["left"])
	exec("UPDATE people SET active=false WHERE id=$1", people["left"])
	const sourceMembers = "editor|member\nlead|admin"

	t.Run("everything but the members is copied unless asked", func(t *testing.T) {
		create(t, "lead", `{"key":"FULL","name":"Full","copyFrom":"src"}`, 201)
		for what, sql := range map[string]string{"statuses": states, "labels": labels, "blocked-work rule": rule, "Pilot access": pilot} {
			expect(t, what, rows(t, "FULL", sql), rows(t, "SRC", sql))
		}
		if got := rows(t, "FULL", states); !strings.Contains(got, "Building|started|2|{wip,doing}|star|#123456") || strings.Count(got, "\n") != 3 {
			t.Errorf("the statuses are:\n%s", got)
		}
		if got := rows(t, "FULL", labels); !strings.Contains(got, "Stuck|#abcdef|ban|1|blocked") || strings.Count(got, "\n") != 3 {
			t.Errorf("the labels are:\n%s", got)
		}
		expect(t, "fields", rows(t, "FULL", fields), "Link|link|\nSize|choice|How big|Large,Medium,Small")
		expect(t, "templates", rows(t, "FULL", templates), "Report|Broken: |high|Steps|Design,Bug|2")
		expect(t, "members", rows(t, "FULL", members), "lead|admin")
		expect(t, "views", rows(t, "FULL", views), "All work|Backlog:Backlog,Todo:Todo,Building:Building,Completed:Completed")
	})

	t.Run("what is not asked for keeps the defaults", func(t *testing.T) {
		create(t, "lead", `{"key":"SOME","name":"Some","copyFrom":"SRC","parts":["templates"]}`, 201)
		expect(t, "statuses", rows(t, "SOME", states), defaultStates)
		expect(t, "labels", rows(t, "SOME", labels), defaultLabels)
		expect(t, "templates", rows(t, "SOME", templates), "Report|Broken: |high|Steps|Bug|1")
		expect(t, "fields", rows(t, "SOME", fields), "")
		expect(t, "blocked-work rule", rows(t, "SOME", rule), "warn")
		expect(t, "Pilot access", rows(t, "SOME", pilot), "")
		expect(t, "views", rows(t, "SOME", views), rows(t, "PLAIN", views))

		create(t, "lead", `{"key":"LABEL","name":"Labels","copyFrom":"SRC","parts":["labels"]}`, 201)
		expect(t, "statuses", rows(t, "LABEL", states), defaultStates)
		expect(t, "labels", rows(t, "LABEL", labels), rows(t, "SRC", labels))
	})

	t.Run("a source without Pilot settings of its own gives none", func(t *testing.T) {
		create(t, "lead", `{"key":"NOROW","name":"No row","copyFrom":"PLAIN"}`, 201)
		expect(t, "Pilot access", rows(t, "NOROW", pilot), "")
	})

	t.Run("only who manages the source copies from it", func(t *testing.T) {
		hidden := create(t, "outsider", `{"key":"NOPE","name":"Nope","copyFrom":"SRC"}`, 404)
		missing := create(t, "outsider", `{"key":"NOPE","name":"Nope","copyFrom":"GONE"}`, 404)
		const said = "There is no project with that key that you can copy from."
		if !strings.Contains(hidden, said) || !strings.Contains(missing, said) {
			t.Errorf("the answers tell them apart:\n%s\n%s", hidden, missing)
		}
		create(t, "editor", `{"key":"NOPE","name":"Nope","copyFrom":"SRC"}`, 404)
		create(t, "lead", `{"key":"NOPE","name":"Nope","copyFrom":"SRC","parts":["comments"]}`, 422)
		create(t, "lead", `{"key":"NOPE","name":"Nope","parts":["labels"]}`, 422)
		create(t, "lead", `{"key":"FULL","name":"Again","copyFrom":"SRC"}`, 409)
		expect(t, "the refused project", rows(t, "NOPE", "SELECT name FROM projects WHERE key=$1"), "")
	})

	t.Run("members are copied when asked, by who manages them", func(t *testing.T) {
		create(t, "lead", `{"key":"TEAM","name":"Team","copyFrom":"SRC","parts":["members"]}`, 201)
		expect(t, "members", rows(t, "TEAM", members), sourceMembers)

		exec("INSERT INTO roles(kind,id,name,about,position) VALUES ('project','setup','Setup','',9)")
		exec("INSERT INTO role_permissions(kind,role,permission) VALUES ('project','setup','project.read'),('project','setup','project.manage')")
		exec("UPDATE project_members SET role='setup' WHERE person_id=$1 AND project_id=(SELECT id FROM projects WHERE key='SRC')", people["editor"])
		create(t, "editor", `{"key":"NOPE","name":"Nope","copyFrom":"SRC","parts":["labels","members"]}`, 403)
		expect(t, "the refused project", rows(t, "NOPE", "SELECT name FROM projects WHERE key=$1"), "")
		create(t, "editor", `{"key":"SETUP","name":"Setup","copyFrom":"SRC"}`, 201)

		// The creator is admin of the new project, whatever they were in the source.
		exec("INSERT INTO role_permissions(kind,role,permission) VALUES ('project','setup','members.manage')")
		create(t, "editor", `{"key":"MINE","name":"Mine","copyFrom":"SRC","parts":["members"]}`, 201)
		expect(t, "members", rows(t, "MINE", members), "editor|admin\nlead|admin")
	})

	t.Run("bots join only while they are on", func(t *testing.T) {
		host := uuid.New()
		exec("INSERT INTO code_hosts(id,kind,name,address,login,sealed_token,sealed_secret) VALUES ($1,'gitea','Code','https://code.example.test','kam','\\x','\\x')", host)
		exec("SELECT host_bot($1)", host.String())
		// Pilot acts for whoever asks it, so it is never a member of its own.
		exec("INSERT INTO project_members(project_id,person_id,role) SELECT p.id,b.person_id,'bot' FROM projects p,bots b WHERE p.key='PLAIN'")
		const bots = "SELECT b.key FROM project_members x JOIN bots b ON b.person_id=x.person_id" + of + "ORDER BY b.key"
		create(t, "lead", `{"key":"BOTS","name":"Bots","copyFrom":"PLAIN","parts":["members"]}`, 201)
		expect(t, "bots", rows(t, "BOTS", bots), "gitea")
		exec("UPDATE bots SET enabled=false")
		create(t, "lead", `{"key":"NOBOTS","name":"No bots","copyFrom":"PLAIN","parts":["members"]}`, 201)
		expect(t, "bots", rows(t, "NOBOTS", bots), "")
	})

	t.Run("an archived source works", func(t *testing.T) {
		exec("UPDATE projects SET archived_at=now() WHERE key='SRC'")
		create(t, "lead", `{"key":"AGAIN","name":"Again","copyFrom":"SRC","parts":["statuses","labels","fields","templates","blockedRule","pilot","members"]}`, 201)
		for what, sql := range map[string]string{"statuses": states, "labels": labels, "templates": templates, "blocked-work rule": rule, "Pilot access": pilot} {
			expect(t, what, rows(t, "AGAIN", sql), rows(t, "FULL", sql))
		}
		expect(t, "the archived mark", rows(t, "AGAIN", "SELECT (archived_at IS NULL)::text FROM projects WHERE key=$1"), "true")
	})
}
