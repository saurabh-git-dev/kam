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

	"kam/internal/core/backups/queries"
	"kam/internal/database/migration"
	"kam/internal/platform/email"
	"kam/internal/platform/objectstore"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

// failureLetter tells someone who runs this kam that a backup failed, with what went wrong.
func failureLetter(title, body, link, brand string) email.Letter {
	return email.Letter{Kind: "Server notice", Meta: time.Now().UTC().Format("2 Jan, 15:04 UTC"), Tone: email.Bad, Title: title,
		Parts: []email.Part{{Quote: body}}, Button: email.Link{Label: "Open backups", URL: link},
		Why: "You get this because you run " + brand + ". It comes at most once a day while backups fail."}
}

// Warning is something that will not work the same after a restore. Blocks stops the restore. Off names the sign-in
// method that can't work on this server, so the restore turns it off for now: providers, passkeys or twoStep.
type Warning struct {
	Kind   string `json:"kind"`
	Text   string `json:"text"`
	Blocks bool   `json:"blocks"`
	Off    string `json:"off,omitempty" enum:"providers,passkeys,twoStep"`
}

const turnOnAgain = "Turn it on again under Settings → Sign-in & 2FA"

// Check compares a backup with this server and says what will not work here, before anything changes. Only what
// really differs from this server is named: a restore of the same server's data says nothing.
func (s Service) Check(ctx context.Context, m Manifest) []Warning {
	warnings := []Warning{}
	add := func(w Warning) { warnings = append(warnings, w) }
	if !migration.Known(m.Migrations) {
		add(Warning{Kind: "version", Blocks: true, Text: m.unknown("database changes").Error()})
	}
	warnings = append(warnings, s.signIn(m)...)
	if oldOrigin, newOrigin := origin(m.Origin), origin(s.Origin); oldOrigin != "" && oldOrigin != newOrigin {
		add(Warning{Kind: "connections", Text: fmt.Sprintf("Integrations with webhooks still send to %s. Change their addresses to %s after the restore.", oldOrigin, newOrigin)})
	}
	if m.SignIn.EmailSetUp && !m.SignIn.EmailSaved {
		add(Warning{Kind: "email", Text: "The old server sent email with settings from its environment, which the backup doesn't carry. Notifications and password links by email stop until email is set up under Settings → Email."})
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
			"Sign-in with %s sends people back to %s, and this server is %s, so "+product.Name+" turns these providers off for now. Add %s to the allowed redirect addresses at each provider, then turn them on again under Settings → Sign-in & 2FA. Until then people sign in with a password; Root's always works.",
			joinNames(names), oldOrigin, newOrigin, newOrigin)})
	}
	if oldHost, newHost := hostname(m.Origin), hostname(s.Origin); m.SignIn.Passkeys > 0 && oldHost != "" && oldHost != newHost {
		warnings = append(warnings, Warning{Kind: "passkeys", Off: "passkeys", Text: fmt.Sprintf(
			"%d passkeys were made for %s and only work there, so "+product.Name+" turns passkeys off for now. People can add new ones here. %s if "+product.Name+" moves back to %s.",
			m.SignIn.Passkeys, oldHost, turnOnAgain, oldHost)})
	}
	// Email works after the restore only with the settings that come back with it.
	if !m.SignIn.EmailSaved {
		if len(m.SignIn.RootEmailOnly) > 0 {
			warnings = append(warnings, Warning{Kind: "two-step", Off: "twoStep", Text: fmt.Sprintf(
				"Email isn't set up in the backup, but %s get their two-step code by email, so "+product.Name+" turns two-step sign-in off for now. Set up email, then %s.",
				joinNames(m.SignIn.RootEmailOnly), strings.ToLower(turnOnAgain[:1])+turnOnAgain[1:])})
		} else if m.SignIn.StepEmail {
			warnings = append(warnings, Warning{Kind: "two-step", Text: "Email isn't set up in the backup, so nobody can get a two-step code by email. People whose only second step is email can't sign in until email is set up."})
		}
	}
	return warnings
}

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

type Source func(context.Context) (io.ReadCloser, error)

func FromStore(store *objectstore.S3, key string) Source {
	return func(ctx context.Context) (io.ReadCloser, error) {
		resp, err := store.Get(ctx, key)
		if err != nil {
			return nil, err
		}
		return resp.Body, nil
	}
}

// Read reads the manifest of a backup on S3, without the rest of the file.
func Read(ctx context.Context, store *objectstore.S3, key string) (Manifest, error) {
	file, err := store.Parts(ctx, key)
	if err != nil {
		return Manifest{}, err
	}
	return Inspect(file, file.Size)
}

// Start runs a restore in the background, since it can take longer than a request may. With backUpFirst, the data
// that is here now is backed up first, and nothing changes when that fails.
func (s Service) Start(open Source, choices Choices, backUpFirst bool) error {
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
		err := s.restore(ctx, open, choices, backUpFirst)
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

func (s Service) restore(ctx context.Context, open Source, choices Choices, backUpFirst bool) error {
	if backUpFirst {
		step("Backing up the current data")
		// Nothing is removed here: the backup to restore may be one that is no longer kept.
		bucket, prefix, err := s.Store(ctx, Database)
		if err == nil {
			_, err = s.write(ctx, bucket, prefix)
		}
		if err != nil {
			return fmt.Errorf("the current data could not be backed up first, so nothing was changed: %w", err)
		}
	}
	step("Restoring the database")
	in, err := open(ctx)
	if err != nil {
		return err
	}
	defer in.Close()
	return s.Restore(ctx, in, choices)
}

// Choices are what the person who restores decides about.
type Choices struct {
	TurnOff
	// OtherKey goes on although the backup belongs to another KAM_SECRET_KEY, so its saved keys and tokens are lost.
	OtherKey bool
}

const ErrOtherKey = support.Kept("This backup was made on a " + product.Name + " with another KAM_SECRET_KEY, so the keys and tokens saved in it can't be read here. " +
	"Set KAM_SECRET_KEY to the key of that " + product.Name + " and restart, or choose to continue without them.")

// SameKey tells whether the saved keys and tokens of a backup can be read here.
func (s Service) SameKey(m Manifest) bool {
	return m.KeyFingerprint == s.IntegrationCipher.Fingerprint()
}

// Restore replaces all data with the backup. Sign-in methods that can't work on this server are turned off for now, and
// so is what the choices name.
func (s Service) Restore(ctx context.Context, in io.Reader, choices Choices) error {
	file, b, err := whole(in)
	if err != nil {
		return err
	}
	defer func() {
		if err := discard(file); err != nil {
			log.Printf("The copy of a restored backup could not be removed: %v", err)
		}
	}()
	err = load(ctx, s.DB, b, s.IntegrationCipher.Fingerprint(), func(m Manifest) (TurnOff, error) {
		if !s.SameKey(m) && !choices.OtherKey {
			return TurnOff{}, ErrOtherKey
		}
		off := s.TurnsOff(m)
		off.Providers, off.Passkeys, off.TwoStep = off.Providers || choices.Providers, off.Passkeys || choices.Passkeys, off.TwoStep || choices.TwoStep
		return off, nil
	})
	if err != nil {
		return err
	}
	// Connections may have kept plans of tables that are gone.
	s.DB.Reset()
	if err := s.TellUnreadable(ctx); err != nil {
		// The data is in place, so this does not make the restore fail.
		log.Printf("Which saved keys and tokens have to be entered again could not be found out: %v", err)
	}
	return nil
}

const secretKeyNotice = "secret-key"

// TellUnreadable tells Root which saved keys and tokens this server's KAM_SECRET_KEY does not open, when there are any.
func (s Service) TellUnreadable(ctx context.Context) error {
	if s.Secrets == nil {
		return nil
	}
	_, unreadable, err := s.Secrets.CheckSealed(ctx)
	if err != nil {
		return err
	}
	if len(unreadable) == 0 {
		return s.Queries.SettleAdminNotice(ctx, secretKeyNotice)
	}
	list := strings.Join(unreadable, "; ")
	log.Printf("Saved with another KAM_SECRET_KEY, so to be entered again: %s", list)
	return s.Queries.PutAdminNotice(ctx, queries.PutAdminNoticeParams{Kind: secretKeyNotice, Title: "Enter saved keys and tokens again",
		Body: support.Cut("They were saved with another KAM_SECRET_KEY, so "+product.Name+" can't read them: "+list+".", 2000), Link: "/settings/integrations"})
}
