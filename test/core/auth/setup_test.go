//go:build e2e

package auth

import (
	"context"
	"log"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"kam/internal/core/accounts"
	"kam/internal/core/app"
	"kam/test/harness"
)

const setupPath = "/api/auth/setup"

type setupState struct {
	Access    string    `json:"access"`
	Fresh     bool      `json:"fresh"`
	OpenUntil time.Time `json:"openUntil"`
}

func setupOf(t *testing.T, env *harness.Env) (state setupState) {
	t.Helper()
	env.NewClient("anyone").Get(t, setupPath).Want(200).JSON(&state)
	return state
}

func firstRoot(name string) map[string]string {
	return map[string]string{"name": name, "email": name + "@example.test", "password": harness.Password}
}

func sql(t *testing.T, env *harness.Env, statement string) {
	t.Helper()
	if _, err := env.DB.Exec(context.Background(), statement); err != nil {
		t.Fatal(err)
	}
}

type logged struct {
	sync.Mutex
	strings.Builder
}

func (l *logged) Write(p []byte) (int, error) {
	l.Lock()
	defer l.Unlock()
	return l.Builder.Write(p)
}

// restart does what each start of kam does about setting up, and gives what it wrote to the log. The attempts are
// forgotten, as after a quarter of an hour.
func restart(t *testing.T, env *harness.Env) string {
	t.Helper()
	sql(t, env, "DELETE FROM sign_in_attempts")
	out := &logged{}
	log.SetOutput(out)
	defer log.SetOutput(os.Stderr)
	if err := accounts.NewService(&app.App{DB: env.DB, Origin: env.URL}).PrepareInstance(context.Background(), env.Settings.SignIn); err != nil {
		t.Fatal(err)
	}
	out.Lock()
	defer out.Unlock()
	return out.String()
}

func TestSetupOfNewKam(t *testing.T) {
	env := harness.Start(t)
	anyone := env.NewClient("anyone")
	storage := map[string]any{"storage": map[string]string{"endpoint": "http://127.0.0.1:1", "bucket": "kam", "accessKey": "e2e", "secretKey": "e2e-not-real"}}

	t.Run("a new kam is open for half an hour after it starts", func(t *testing.T) {
		state := setupOf(t, env)
		left := time.Until(state.OpenUntil)
		if state.Access != "open" || !state.Fresh || left < 28*time.Minute || left > 31*time.Minute {
			t.Fatalf("setup is %+v, %v left", state, left)
		}
		// Whoever may set up may also look for a backup, so this gets as far as the storage.
		anyone.Post(t, setupPath+"/backups", storage).Want(502)
	})

	t.Run("then it is locked, also for a restore, until kam starts again", func(t *testing.T) {
		sql(t, env, "UPDATE instance_settings SET setup_open_until=now()-interval '1 second'")
		if state := setupOf(t, env); state.Access != "locked" || !state.Fresh || !state.OpenUntil.IsZero() {
			t.Fatalf("setup is %+v", state)
		}
		answer := anyone.Post(t, setupPath, firstRoot("late")).Want(409)
		if !strings.Contains(string(answer.Body), "Restart") {
			t.Errorf("the refusal doesn't say what to do: %s", answer.Body)
		}
		for _, step := range []string{"/backups", "/check", "/restore"} {
			anyone.Post(t, setupPath+step, storage).Want(409)
		}
		if wrote := restart(t, env); strings.Contains(wrote, "setup code") || !strings.Contains(wrote, "/setup within 30 minutes") {
			t.Errorf("the log says %q", wrote)
		}
		if state := setupOf(t, env); state.Access != "open" {
			t.Fatalf("setup is %+v after a restart", state)
		}
	})

	var root *harness.Client
	t.Run("of several people at once, one becomes Root", func(t *testing.T) {
		names := []string{"first", "second", "third", "fourth"}
		status := make([]int, len(names))
		var all sync.WaitGroup
		for i, name := range names {
			all.Go(func() { status[i] = env.NewClient(name).Post(t, setupPath, firstRoot(name)).Status })
		}
		all.Wait()
		made := 0
		for i, one := range status {
			switch one {
			case 204:
				made++
				names[0] = names[i]
			case 409:
			default:
				t.Errorf("%s got %d", names[i], one)
			}
		}
		var roots int
		if err := env.DB.QueryRow(context.Background(), "SELECT count(*) FROM people WHERE kind='person'").Scan(&roots); err != nil {
			t.Fatal(err)
		}
		if made != 1 || roots != 1 {
			t.Fatalf("%d were told that they are Root and there are %d accounts: %v", made, roots, status)
		}
		root = env.SignIn(t, "root", names[0]+"@example.test")
	})
	if root == nil {
		t.FailNow()
	}

	t.Run("then setup is closed for good, also after a restart", func(t *testing.T) {
		if wrote := restart(t, env); wrote != "" {
			t.Errorf("the log says %q", wrote)
		}
		sql(t, env, "UPDATE instance_settings SET setup_open_until=now()+interval '1 hour'")
		if state := setupOf(t, env); state.Access != "closed" {
			t.Fatalf("setup is %+v", state)
		}
		anyone.Post(t, setupPath, firstRoot("again")).Want(409)
		anyone.Post(t, setupPath+"/restore", storage).Want(409)
	})

	onboarding(t, env, root)
}

func onboarding(t *testing.T, env *harness.Env, root *harness.Client) {
	const path = "/api/settings/onboarding"
	type state struct {
		Step string   `json:"step"`
		Left []string `json:"left"`
	}
	read := func(t *testing.T) (now state) {
		t.Helper()
		root.Get(t, path).Want(200).JSON(&now)
		if me := root.Get(t, "/api/me").Want(200).Map(); me["onboarding"] != now.Step {
			t.Errorf("the session says %v, the settings say %s", me["onboarding"], now.Step)
		}
		return now
	}

	t.Run("the first Root goes on with the team, and any step can be left out", func(t *testing.T) {
		now := read(t)
		if now.Step != "team" || strings.Join(now.Left, " ") != "team project people chat codehost pilot" {
			t.Fatalf("onboarding is %+v", now)
		}
		for _, step := range []string{"email", "project", "people", "card"} {
			root.Post(t, path, map[string]string{"step": step}).Want(204)
			if now = read(t); now.Step != step {
				t.Fatalf("onboarding is %+v after going to %s", now, step)
			}
		}
		root.Post(t, path, map[string]string{"step": "elsewhere"}).Want(422)
	})

	t.Run("what is set up leaves the list", func(t *testing.T) {
		root.Post(t, "/api/settings/name", map[string]string{"name": "Acme"}).Want(204)
		root.Post(t, "/api/v1/projects", map[string]string{"key": "WEB", "name": "Website"}).Want(201)
		invite(t, env, root, "Grace", "grace@example.test")
		if now := read(t); strings.Join(now.Left, " ") != "chat codehost pilot" {
			t.Errorf("onboarding is %+v", now)
		}
	})

	t.Run("only Root sees it or changes it", func(t *testing.T) {
		grace := env.SignIn(t, "grace", "grace@example.test")
		grace.Get(t, path).Want(403)
		grace.Post(t, path, map[string]string{"step": "done"}).Want(403)
		env.NewClient("anyone").Get(t, path).Want(401)
		if me := grace.Get(t, "/api/me").Want(200).Map(); me["onboarding"] != nil {
			t.Errorf("a member is told %v", me["onboarding"])
		}
	})

	t.Run("dismissed, it stays away", func(t *testing.T) {
		root.Post(t, path, map[string]string{"step": "done"}).Want(204)
		root.Post(t, path, map[string]string{"step": "done"}).Want(204)
		root.Post(t, path, map[string]string{"step": "team"}).Want(409)
		if now := read(t); now.Step != "done" || len(now.Left) != 0 {
			t.Errorf("onboarding is %+v", now)
		}
	})
}

var codeInLog = regexp.MustCompile(`setup code: (\S+)`)

// A kam that is in use holds data, so losing its Root never opens it to whoever comes first.
func TestSetupOfKamInUse(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)

	t.Run("it has nothing to onboard", func(t *testing.T) {
		if me := people.Owner.Get(t, "/api/me").Want(200).Map(); me["onboarding"] != "done" {
			t.Errorf("onboarding is %v", me["onboarding"])
		}
		if got := string(people.Owner.Get(t, "/api/settings/onboarding").Want(200).Body); !strings.Contains(got, `"step":"done"`) {
			t.Error(got)
		}
	})

	sql(t, env, "UPDATE people SET active=false")
	anyone := env.NewClient("anyone")

	t.Run("without a Root it stays locked until a start writes a code to the log", func(t *testing.T) {
		// Even a time left over from before opens nothing.
		sql(t, env, "UPDATE instance_settings SET setup_open_until=now()+interval '1 hour'")
		if state := setupOf(t, env); state.Access != "locked" || state.Fresh {
			t.Fatalf("setup is %+v", state)
		}
		anyone.Post(t, setupPath, firstRoot("eve")).Want(409)
	})

	t.Run("then it needs the newest code, with a limit on guesses", func(t *testing.T) {
		old, code := codeInLog.FindStringSubmatch(restart(t, env)), codeInLog.FindStringSubmatch(restart(t, env))
		if old == nil || code == nil {
			t.Fatal("no setup code in the log")
		}
		if state := setupOf(t, env); state.Access != "code" || state.Fresh {
			t.Fatalf("setup is %+v", state)
		}
		with := func(code string) map[string]string {
			body := firstRoot("eve")
			body["code"] = code
			return body
		}
		anyone.Post(t, setupPath, with("")).Want(409)
		anyone.Post(t, setupPath, with(old[1])).Want(409)
		anyone.Post(t, setupPath+"/backups", map[string]any{"code": "wrong", "storage": map[string]string{}}).Want(409)
		for range 4 {
			anyone.Post(t, setupPath, with("wrong")).Want(409)
		}
		anyone.Post(t, setupPath, with(code[1])).Want(429)
		sql(t, env, "DELETE FROM sign_in_attempts")
		anyone.Post(t, setupPath, with(code[1])).Want(204)
		root := env.SignIn(t, "eve", "eve@example.test")
		if me := root.Get(t, "/api/me").Want(200).Map(); me["role"] != "root" || me["onboarding"] != "done" {
			t.Errorf("the new Root is %v", me)
		}
	})
}
