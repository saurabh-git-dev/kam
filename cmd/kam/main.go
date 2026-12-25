package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"net/mail"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"kam/internal/platform/product"

	// The server image has no zoneinfo files. Pilot reads each person's time zone with it.

	"kam/internal/app"
	"kam/internal/contracts/auth"
	"kam/internal/core/accounts"
	coreapp "kam/internal/core/app"
	"kam/internal/core/backups"
	"kam/internal/core/services"
	"kam/internal/database/migration"
	"kam/internal/integrations/all"
	"kam/internal/platform/config"
	"kam/internal/platform/email"
	"kam/internal/platform/objectstore"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	usage := errors.New("usage: kam serve | routes | openapi | jobs | migration up|revert|rebase|drop INTEGRATION | account add EMAIL NAME ROLE [SUBJECT [PROVIDER]] | account root EMAIL | secret-key accept [--yes] | restore FILE [--turn-off providers,passkeys,two-step] [--without-saved-keys] [--yes]")
	if len(args) == 0 {
		return usage
	}
	if len(args) == 1 && args[0] == "routes" {
		printRoutes(os.Stdout)
		return nil
	}
	if len(args) == 1 && args[0] == "openapi" {
		return printOpenAPI(os.Stdout)
	}
	if len(args) == 1 && args[0] == "jobs" {
		printJobs(os.Stdout)
		return nil
	}
	settings := config.FromEnv()
	if settings.JSONLogs {
		// The log package writes through this too, so every line becomes JSON.
		slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	}
	if settings.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	db, err := pgxpool.New(ctx, settings.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	switch args[0] {
	case "migration":
		if len(args) == 3 && args[1] == "drop" {
			return dropIntegration(ctx, db, args[2])
		}
		if len(args) != 2 {
			return usage
		}
		switch args[1] {
		case "up":
			return migration.Run(ctx, db, false)
		case "revert":
			return migration.Run(ctx, db, true)
		case "rebase":
			moved, err := migration.Rebase(ctx, db)
			if err == nil && !moved {
				fmt.Println("The database is on today's migrations already.")
			} else if err == nil {
				fmt.Println("The database is on today's migrations now.")
			}
			return err
		}
	case "account":
		if len(args) == 3 && args[1] == "root" {
			return rootAccount(ctx, db, settings, args[2])
		}
		if len(args) < 5 || len(args) > 7 || args[1] != "add" {
			return usage
		}
		return addAccount(ctx, db, settings.AccountPassword, args[2:])
	case "serve":
		if len(args) != 1 {
			return usage
		}
		return serve(ctx, db, settings)
	case "secret-key":
		if len(args) < 2 || len(args) > 3 || args[1] != "accept" || len(args) == 3 && args[2] != "--yes" {
			return usage
		}
		return acceptSecretKey(ctx, db, settings, len(args) == 3)
	case "restore":
		if len(args) < 2 {
			return usage
		}
		return restore(ctx, db, settings, args[1], args[2:])
	}
	return usage
}

// dropIntegration removes an integration taken out of the build for good, after writing the rows of its tables to a
// file in the working folder.
func dropIntegration(ctx context.Context, db *pgxpool.Pool, owner string) error {
	name := fmt.Sprintf("kam-%s-%s.jsonl", owner, time.Now().UTC().Format("20060102-150405"))
	file, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := migration.Drop(ctx, db, owner, file); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	fmt.Println("Dropped", owner+". Its rows are in", name)
	return nil
}

// rootAccount is all or nothing, so a failure never leaves someone without a way to sign in.
func rootAccount(ctx context.Context, db *pgxpool.Pool, settings config.Config, email string) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	link, err := accounts.RootAccount(ctx, tx, settings.Origin, email)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	fmt.Println("This account now has the Root role. Its two-step sign-in was reset, and passwords are allowed.\nThe password it has keeps working. To choose another one, open this link within an hour:\n" + link)
	return nil
}

func addAccount(ctx context.Context, db *pgxpool.Pool, password string, args []string) error {
	email, name, role := strings.ToLower(strings.TrimSpace(args[0])), strings.TrimSpace(args[1]), args[2]
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || name == "" || role == "root" {
		return errors.New("provide an email address, a name and the ID of a role, such as admin or member. For Root, add the account first and then use account root")
	}
	subject, issuer := "", ""
	if len(args) >= 4 {
		if subject = strings.TrimSpace(args[3]); subject == "" {
			return errors.New("give the subject of the account at the sign-in provider")
		}
		name := ""
		if len(args) == 5 {
			name = strings.TrimSpace(args[4])
		}
		if issuer, err = accounts.ProviderIssuer(ctx, db, name); err != nil {
			return err
		}
	}
	var hash *string
	if password != "" {
		value, err := auth.HashPassword(password)
		if err != nil {
			return err
		}
		hash = &value
	}
	if hash == nil && subject == "" {
		return errors.New("provide KAM_ACCOUNT_PASSWORD or a sign-in subject")
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := accounts.InvitePerson(ctx, tx, accounts.InvitePersonParams{Email: email, Name: name, Role: role, PasswordHash: hash}); err != nil {
		return err
	}
	if subject != "" {
		person, err := accounts.PersonByEmail(ctx, tx, email)
		if err != nil {
			return err
		}
		if err := accounts.AddSignInIdentity(ctx, tx, accounts.AddSignInIdentityParams{Issuer: issuer, Subject: subject, PersonID: person.ID}); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func serve(ctx context.Context, db *pgxpool.Pool, settings config.Config) error {
	handler, err := app.Start(ctx, db, settings)
	if err != nil {
		return err
	}
	srv := http.Server{Addr: settings.Listen, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	log.Printf(product.Name+" listening on %s", settings.Listen)
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}

// coreFor builds kam for a command that works with saved secrets, without its background work.
func coreFor(db *pgxpool.Pool, settings config.Config) (*services.Core, error) {
	key, err := coreapp.NewSecretKey(settings.SecretKey)
	if err != nil {
		return nil, err
	}
	attachments, err := objectstore.New(settings.Storage)
	if err != nil {
		return nil, err
	}
	sender, err := email.New(settings.Email)
	if err != nil {
		return nil, err
	}
	if err := all.Register(); err != nil {
		return nil, err
	}
	return services.New(&coreapp.App{DB: db, IntegrationCipher: key, Attachments: attachments, Email: sender, Origin: settings.Origin}), nil
}

// acceptSecretKey is the way out for someone who has lost the KAM_SECRET_KEY of a database. Without --yes it only
// says what can't be read with the new one.
func acceptSecretKey(ctx context.Context, db *pgxpool.Pool, settings config.Config, yes bool) error {
	kam, err := coreFor(db, settings)
	if err != nil {
		return err
	}
	opened, unreadable, err := kam.CheckSealed(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("KAM_SECRET_KEY opens %d saved keys and tokens.\n", opened)
	if len(unreadable) > 0 {
		fmt.Println("It can't open these, so they have to be entered again:\n- " + strings.Join(unreadable, "\n- "))
	}
	if !yes {
		fmt.Println("Nothing changed. If you still have the earlier key, set KAM_SECRET_KEY to it instead. Run again with --yes to go on with this key.")
		return nil
	}
	if err := kam.AcceptSecretKey(ctx); err != nil {
		return err
	}
	fmt.Println("This database goes with this KAM_SECRET_KEY now. Start " + product.Name + " again.")
	return nil
}

// restore brings back a backup file on the server, for one too large to choose in the browser. An encrypted one
// from an older version asks for its passphrase, on the first line of the input. Without --yes it only checks the backup. Stop kam first, and start it again
// after.
func restore(ctx context.Context, db *pgxpool.Pool, settings config.Config, path string, flags []string) error {
	var choices backups.Choices
	yes := false
	for i := 0; i < len(flags); i++ {
		switch flags[i] {
		case "--yes":
			yes = true
		case "--without-saved-keys":
			choices.OtherKey = true
		case "--turn-off":
			if i+1 == len(flags) {
				return errors.New("--turn-off needs a list such as providers,passkeys,two-step")
			}
			i++
			for one := range strings.SplitSeq(flags[i], ",") {
				switch strings.TrimSpace(one) {
				case "providers":
					choices.Providers = true
				case "passkeys":
					choices.Passkeys = true
				case "two-step":
					choices.TwoStep = true
				default:
					return fmt.Errorf("%q can't be turned off: use providers, passkeys or two-step", one)
				}
			}
		default:
			return fmt.Errorf("unknown option %s", flags[i])
		}
	}
	kam, err := coreFor(db, settings)
	if err != nil {
		return err
	}
	service := kam.Backups
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	passphrase := ""
	manifest, err := backups.Inspect(file, info.Size(), passphrase)
	if errors.Is(err, backups.ErrNeedsPassphrase) {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprint(os.Stderr, "Passphrase of the backup: ")
		line, readErr := bufio.NewReader(os.Stdin).ReadString('\n')
		if readErr != nil && line == "" {
			return errors.New("type the passphrase of the backup, or give it on the first line of the input")
		}
		passphrase = strings.TrimRight(line, "\r\n")
		manifest, err = backups.Inspect(file, info.Size(), passphrase)
	}
	if err != nil {
		return err
	}
	m := manifest.Summary
	with := ""
	if manifest.Version != "" {
		with = " with " + product.Name + " " + manifest.Version
	}
	fmt.Printf("Backup of %q from %s, made %s%s: %d people, %d projects, %d items, %d wiki pages, %d files.\n",
		m.Instance, manifest.Origin, manifest.CreatedAt.Format(time.RFC1123), with, m.People, m.Projects, m.Items, m.WikiPages, m.Files)
	if service.SameKey(manifest) {
		fmt.Println("- The KAM_SECRET_KEY of this server is the key of the backup, so its saved keys and tokens can be read.")
	} else {
		fmt.Println("- " + backups.ErrOtherKey.Error() + " Here, --without-saved-keys continues.")
	}
	blocked := false
	for _, w := range service.Check(ctx, manifest) {
		mark := "Note"
		if w.Blocks {
			mark, blocked = "Stops the restore", true
		} else if w.Off != "" {
			mark = "Turned off for now"
		}
		fmt.Printf("- %s: %s\n", mark, w.Text)
	}
	if !choices.OtherKey && !service.SameKey(manifest) {
		blocked = true
	}
	if blocked {
		return errors.New("the backup can't be restored here")
	}
	if !yes {
		fmt.Println("Nothing changed. Run again with --yes to replace all data of this " + product.Name + " with the backup.")
		return nil
	}
	if err := service.Restore(ctx, file, passphrase, choices); err != nil {
		return err
	}
	fmt.Println("Restored. Start " + product.Name + " again.")
	return nil
}
