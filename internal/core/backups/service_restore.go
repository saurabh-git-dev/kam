package backups

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"strings"
	"sync"
	"time"

	"kam/internal/database/migration"
	"kam/internal/platform/email"
	"kam/internal/platform/objectstore"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

func emailMessage(to, title, body, link string) email.Message {
	return email.Message{To: to, Subject: product.Name + ": " + title, Text: title + ".\n\n" + body + "\n\nSee " + link}
}

// Warning is something that will not work the same after a restore. Blocks stops the restore. Off names the sign-in
// method that can't work on this server, so the restore turns it off for now: providers, passkeys or twoStep.
type Warning struct {
	Kind   string `json:"kind"`
	Text   string `json:"text"`
	Blocks bool   `json:"blocks"`
	Off    string `json:"off,omitempty" enum:"providers,passkeys,twoStep"`
}

const turnOnAgain = "Turn it on again under Settings → Sign-in methods"

// Check compares a backup with this server and says what will not work here, before anything changes. Only what
// really differs from this server is named: a restore of the same server's data says nothing.
func (s Service) Check(ctx context.Context, m Manifest) []Warning {
	warnings := []Warning{}
	add := func(w Warning) { warnings = append(warnings, w) }
	if !migration.Known(m.Migrations) {
		add(Warning{Kind: "version", Blocks: true, Text: "This backup comes from a newer " + product.Name + " than this one. Update this " + product.Name + " first, then restore."})
	}
	warnings = append(warnings, s.signIn(m)...)
	if oldOrigin, newOrigin := origin(m.Origin), origin(s.Origin); oldOrigin != "" && oldOrigin != newOrigin {
		add(Warning{Kind: "connections", Text: fmt.Sprintf("The Slack app, the GitHub App and webhooks still send to %s. Change their addresses to %s after the restore.", oldOrigin, newOrigin)})
	}
	if s.Email == nil && m.SignIn.EmailSetUp {
		add(Warning{Kind: "email", Text: "The old server sent email, this one can't. Notifications and password links by email stop until email is set up."})
	}
	if m.Summary.Files > 0 {
		switch {
		case s.Attachments == nil:
			add(Warning{Kind: "files", Text: fmt.Sprintf(
				"The backup has %d files, but this server keeps no files. Point KAM_S3_ENDPOINT, KAM_S3_BUCKET and the keys at the file storage or the file backup, then restart "+product.Name+".", m.Summary.Files)})
		default:
			missing, checked := s.missingFiles(ctx, m.Files.Sample)
			if missing > 0 {
				add(Warning{Kind: "files", Text: fmt.Sprintf(
					"%d of %d files checked are not in this server's file storage (%s). Files aren't copied back: point the KAM_S3_ settings at the storage that has them, such as the file backup, then restart "+product.Name+".", missing, checked, s.Attachments.Where())})
			}
		}
	}
	return warnings
}

// signIn names the sign-in methods of the backup that can't work on this server: providers send people back to the
// old address, passkeys belong to the old host name, and codes by email need email here.
func (s Service) signIn(m Manifest) []Warning {
	warnings := []Warning{}
	oldOrigin, newOrigin := origin(m.Origin), origin(s.Origin)
	if len(m.SignIn.Providers) > 0 && oldOrigin != "" && oldOrigin != newOrigin {
		names := make([]string, len(m.SignIn.Providers))
		for i, p := range m.SignIn.Providers {
			names[i] = p.Name
		}
		warnings = append(warnings, Warning{Kind: "provider", Off: "providers", Text: fmt.Sprintf(
			"Sign-in with %s sends people back to %s, and this server is %s, so "+product.Name+" turns these providers off for now. Add %s to the allowed redirect addresses at each provider, then turn them on again under Settings → Sign-in methods. Until then people sign in with a password; Root's always works.",
			joinNames(names), oldOrigin, newOrigin, newOrigin)})
	}
	if oldHost, newHost := hostname(m.Origin), hostname(s.Origin); m.SignIn.Passkeys > 0 && oldHost != "" && oldHost != newHost {
		warnings = append(warnings, Warning{Kind: "passkeys", Off: "passkeys", Text: fmt.Sprintf(
			"%d passkeys were made for %s and only work there, so "+product.Name+" turns passkeys off for now. People can add new ones here. %s if "+product.Name+" moves back to %s.",
			m.SignIn.Passkeys, oldHost, turnOnAgain, oldHost)})
	}
	if s.Email == nil {
		if len(m.SignIn.RootEmailOnly) > 0 {
			warnings = append(warnings, Warning{Kind: "two-step", Off: "twoStep", Text: fmt.Sprintf(
				"Email isn't set up on this server, but %s get their two-step code by email, so "+product.Name+" turns two-step sign-in off for now. Set up email, then %s.",
				joinNames(m.SignIn.RootEmailOnly), strings.ToLower(turnOnAgain[:1])+turnOnAgain[1:])})
		} else if m.SignIn.StepEmail {
			warnings = append(warnings, Warning{Kind: "two-step", Text: "Email isn't set up on this server, so nobody can get a two-step code by email. People whose only second step is email can't sign in until email is set up."})
		}
	}
	return warnings
}

// TurnsOff is what a restore of this backup turns off for now, because it can't work on this server.
func (s Service) TurnsOff(m Manifest) TurnOff {
	var off TurnOff
	for _, w := range s.signIn(m) {
		switch w.Off {
		case "providers":
			off.Providers = true
		case "passkeys":
			off.Passkeys = true
		case "twoStep":
			off.TwoStep = true
		}
	}
	return off
}

func joinNames(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	}
	var out strings.Builder
	for i, n := range names {
		switch {
		case i == 0:
		case i == len(names)-1:
			out.WriteString(" and ")
		default:
			out.WriteString(", ")
		}
		out.WriteString(n)
	}
	return out.String()
}

// origin is the scheme and host of an address, which is what sign-in providers send people back to.
func origin(address string) string {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || u.Host == "" {
		return ""
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

// hostname is the name passkeys belong to, without the port.
func hostname(address string) string {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

func (s Service) missingFiles(ctx context.Context, sample []string) (missing, checked int) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	for _, key := range sample {
		resp, err := s.Attachments.GetRange(ctx, key, 0, 0)
		switch {
		case errors.Is(err, objectstore.ErrMissing):
			missing++
			checked++
		case err == nil:
			resp.Body.Close()
			checked++
		}
	}
	return missing, checked
}

// Progress is how the restore that runs now, or ran last, went. Only one runs at a time in a process.
type Progress struct {
	Running bool       `json:"running"`
	Step    string     `json:"step"`
	Error   string     `json:"error"`
	Done    bool       `json:"done"`
	At      *time.Time `json:"at"`
}

var restoring struct {
	sync.Mutex
	Progress
}

// Status returns how the last restore went.
func Status() Progress {
	restoring.Lock()
	defer restoring.Unlock()
	return restoring.Progress
}

func step(text string) {
	restoring.Lock()
	restoring.Step = text
	restoring.Unlock()
}

// Source opens a backup to restore.
type Source func(context.Context) (io.ReadCloser, error)

// FromStore opens a backup in S3.
func FromStore(store *objectstore.S3, key string) Source {
	return func(ctx context.Context) (io.ReadCloser, error) {
		resp, err := store.Get(ctx, key)
		if err != nil {
			return nil, err
		}
		return resp.Body, nil
	}
}

// Read opens a backup and returns its manifest.
func Read(ctx context.Context, open Source, passphrase string) (Manifest, error) {
	in, err := open(ctx)
	if err != nil {
		return Manifest{}, err
	}
	defer in.Close()
	return Inspect(in, passphrase)
}

// Start runs a restore in the background, since it can take longer than a request may. With backUpFirst, the data
// that is here now is backed up first, and nothing changes when that fails.
func (s Service) Start(open Source, passphrase string, off TurnOff, backUpFirst bool) error {
	restoring.Lock()
	if restoring.Running {
		restoring.Unlock()
		return support.Kept("A restore is running already.")
	}
	now := time.Now()
	restoring.Progress = Progress{Running: true, Step: "Starting", At: &now}
	restoring.Unlock()
	go func() {
		ctx := context.Background()
		err := s.restore(ctx, open, passphrase, off, backUpFirst)
		restoring.Lock()
		defer restoring.Unlock()
		restoring.Running = false
		if err != nil {
			log.Printf("Restore failed: %v", err)
			restoring.Error = err.Error()
			return
		}
		restoring.Done, restoring.Step = true, "Done"
	}()
	return nil
}

func (s Service) restore(ctx context.Context, open Source, passphrase string, off TurnOff, backUpFirst bool) error {
	if backUpFirst {
		step("Backing up the current data")
		if _, err := s.BackUp(ctx); err != nil {
			return fmt.Errorf("the current data could not be backed up first, so nothing was changed: %w", err)
		}
	}
	step("Restoring the database")
	in, err := open(ctx)
	if err != nil {
		return err
	}
	defer in.Close()
	return s.Restore(ctx, in, passphrase, off)
}

// Restore replaces all data with the backup, then uses its key, so the secrets in it can be opened.
// Sign-in methods that can't work on this server are turned off for now, and so is what extra names.
func (s Service) Restore(ctx context.Context, in io.Reader, passphrase string, extra TurnOff) error {
	_, key, err := load(ctx, s.DB, in, passphrase, func(m Manifest) TurnOff {
		off := s.TurnsOff(m)
		off.Providers, off.Passkeys, off.TwoStep = off.Providers || extra.Providers, off.Passkeys || extra.Passkeys, off.TwoStep || extra.TwoStep
		return off
	})
	if err != nil {
		return err
	}
	// Connections may have kept plans of tables that are gone.
	s.DB.Reset()
	if keys, ok := s.IntegrationCipher.(interface{ Replace([]byte) error }); ok {
		if err := keys.Replace(key); err != nil {
			return fmt.Errorf("the data was restored, but the key of the backup could not be saved, so its secrets can't be opened: %w", err)
		}
	}
	return nil
}
