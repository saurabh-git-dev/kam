//go:build e2e

// Package harness runs kam for the end-to-end suites in test/: a real server on a free port with its own
// database and mail catcher, clients for each kind of person, and checkers that hold every answer to its standard.
// Suites only talk to kam over HTTP. See .claude/skills/add-test.
package harness

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"kam/internal/app"
	coreapp "kam/internal/core/app"
	"kam/internal/platform/config"
	"kam/internal/platform/email"
	"kam/internal/platform/product"
	"kam/test/harness/check/mcp"
	"kam/test/harness/check/oauth"
	"kam/test/harness/check/openapi"
	"kam/test/harness/check/problem"
	"kam/test/harness/check/shape"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Env struct {
	URL  string
	Mail *Mail
	// DB is for setting up what has no address yet, such as the first people. Suites read through kam, never here.
	DB       *pgxpool.Pool
	Settings config.Config
	Checkers []Checker
	// FollowCreated reads what each 201 says it made, at its Location, and fails the test if that doesn't answer 200.
	FollowCreated bool
	speed         *speed
}

var (
	document     *openapi.Checker
	documentErr  error
	documentOnce sync.Once
)

// standardCheckers hold every answer to the published contract, RFC 9457 for problems, kam's own conventions and
// the OAuth standards.
func standardCheckers(t *testing.T, origin string) []Checker {
	documentOnce.Do(func() { document, documentErr = openapi.Load() })
	if documentErr != nil {
		t.Fatalf("describe the API: %v", documentErr)
	}
	return []Checker{document, problem.Checker{}, shape.Checker{}, oauth.Checker{Origin: origin}, mcp.Checker{}}
}

// SecretKey and OtherSecretKey are obviously fake: base64 of "only for tests, never a real key" and "another fake key,
// only for tests".
const (
	SecretKey      = "b25seSBmb3IgdGVzdHMsIG5ldmVyIGEgcmVhbCBrZXk="
	OtherSecretKey = "YW5vdGhlciBmYWtlIGtleSwgb25seSBmb3IgdGVzdHM="
)

type Options struct {
	Configure func(*config.Config)
}

func Start(t *testing.T, options ...Options) *Env {
	t.Helper()
	gin.SetMode(gin.ReleaseMode)
	address := newDatabase(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	url := "http://" + listener.Addr().String()
	mail := startMail(t)
	settings := config.Config{
		DatabaseURL: address,
		Origin:      url,
		Listen:      listener.Addr().String(),
		SecretKey:   SecretKey,
	}
	for _, one := range options {
		if one.Configure != nil {
			one.Configure(&settings)
		}
	}
	ctx, stop := context.WithCancel(context.Background())
	pool, err := pgxpool.ParseConfig(address)
	if err != nil {
		t.Fatal(err)
	}
	// Every query is counted against the request that made it, for the speed baseline and the N+1 checks.
	pool.ConnConfig.Tracer = tracer{}
	db, err := pgxpool.NewWithConfig(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	// Every suite sends its mail to the stand-in mail server, as an admin would set it up.
	if err := saveEmail(ctx, db, settings.SecretKey, mail.Addr); err != nil {
		t.Fatalf("set up email: %v", err)
	}
	handler, err := app.Start(ctx, db, settings)
	if err != nil {
		t.Fatalf("start "+product.Name+": %v", err)
	}
	checkers := standardCheckers(t, url)
	costs := &speed{costs: map[string]Cost{}}
	handler = costs.measure(handler, document.Route)
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			t.Errorf(product.Name+" stopped: %v", err)
		}
	}()
	// Cleanups run last first: the server stops before the database it uses goes.
	t.Cleanup(func() {
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
		stop()
		db.Close()
		costs.report(t)
	})
	env := &Env{URL: url, Mail: mail, DB: db, Settings: settings, Checkers: checkers, FollowCreated: true, speed: costs}
	env.waitReady(t)
	return env
}

func (e *Env) waitReady(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		answer, err := http.Get(e.URL + "/api/ready")
		if err == nil {
			answer.Body.Close()
			if answer.StatusCode == http.StatusNoContent {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal(product.Name + " was not ready within 30 seconds")
}

func saveEmail(ctx context.Context, db *pgxpool.Pool, secretKey, addr string) error {
	key, err := coreapp.NewSecretKey(secretKey)
	if err != nil {
		return err
	}
	kam := coreapp.App{DB: db, IntegrationCipher: key}
	return kam.StoreEmail(ctx, kam.Shared(), coreapp.EmailSettings{coreapp.Transactional: email.Settings{
		Provider: email.ProviderSMTP, From: "kam@example.test", SMTP: email.SMTP{Addr: addr, TLS: "none"}}})
}
