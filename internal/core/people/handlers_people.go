package people

import (
	"cmp"
	"context"
	"fmt"
	"kam/internal/core/app"
	"log"
	"time"

	shared "kam/internal/core/app/queries"

	"kam/internal/core/access"
	"kam/internal/core/accounts"
	"kam/internal/core/base"
	"kam/internal/core/people/queries"
	"kam/internal/platform/email"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s Handlers) ListPeople(c *gin.Context) {
	rows, err := s.Queries.InstancePeople(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	people := make([]ListedPerson, len(rows))
	for i, row := range rows {
		people[i] = ListedPerson{row, base.Raw[[]LinkedProvider](row.Providers)}
	}
	base.List(c, people, "")
}

// AddPerson makes an account. The person chooses the password through a link, so nobody else ever knows it.
func (s Handlers) AddPerson(c *gin.Context) {
	var input AddPersonInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok || base.Refuse(c, append(problems, input.Problems()...)...) {
		return
	}
	if input.Invite && !s.EmailOn(c.Request.Context(), app.Transactional) {
		base.SettingsRefusal(c, noEmail)
		return
	}
	const valid = 3 * 24 * time.Hour
	var link string
	var added uuid.UUID
	if !s.SettingsChange(c, "Added a person", func(ctx context.Context, tx pgx.Tx) (string, error) {
		id, err := accounts.CreatePerson(ctx, tx, accounts.CreatePersonParams{Name: input.Name, Email: input.Email, Username: input.Username})
		if err != nil {
			return "", err
		}
		if input.Role != "" {
			if err := access.MayGive(ctx, tx, base.Me(c).Permissions, input.Role); err != nil {
				return "", err
			}
			if _, err := accounts.SetRole(ctx, tx, accounts.SetRoleParams{PersonID: id, Role: input.Role}); err != nil {
				return "", err
			}
		}
		added = id
		if input.Invite {
			link, err = accounts.LinkForEmail(ctx, tx, s.Origin, id, valid)
		} else {
			link, err = accounts.PasswordLink(ctx, tx, s.Origin, id, valid)
		}
		return input.Email, err
	}) {
		return
	}
	answer := AddPersonAnswer{Link: link}
	if input.Invite {
		answer.Link = ""
		brand, by := s.Brand(c.Request.Context()), base.Me(c).Name
		if err := s.SendLetter(c.Request.Context(), input.Email, by+" invited you to "+brand, email.Letter{Kind: "Invitation", Meta: "link works for 3 days", Title: by + " invited you to " + brand,
			Parts:  []email.Part{{Text: "Hello " + input.Name + ", choose a password to start. The link works once."}},
			Button: email.Link{Label: "Choose a password", URL: link},
			After:  "After that you sign in with " + input.Email + " at " + s.Origin + ".",
			Why:    "Sent because " + by + " added " + input.Email + " to " + brand + "."}); err != nil {
			// The account is there already, so the answer has another way in instead of an error.
			answer.EmailFailed = true
			if answer.Link, err = accounts.PasswordLink(c.Request.Context(), s.DB, s.Origin, added, valid); err != nil {
				log.Printf("A link for a new account could not be made: %v", err)
			}
		}
	}
	base.Created(c, "/api/settings/people", answer)
}

// tx is the transaction that q is in, for what other areas keep.
type accountWork func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (detail string, err error)

// changeAccount is a change to one account. Whoever can change an account can also take it over, so nobody may do that to
// someone who can do more than they can. There is always someone left who can sign in as Root.
func (s Handlers) changeAccount(c *gin.Context, action string, work accountWork) bool {
	return s.changeAccountIn(c, action, func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (string, error) {
		return work(ctx, tx, q, person)
	})
}

// changeAccountIn is changeAccount with the transaction itself too, for a change that the store of a provider takes
// part in.
func (s Handlers) changeAccountIn(c *gin.Context, action string, work func(context.Context, pgx.Tx, *queries.Queries, queries.AccountToManageRow) (string, error)) bool {
	id, ok := base.SettingsID(c, "person")
	if !ok {
		return false
	}
	return s.SettingsChangeOf(c, id, action, func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		person, err := q.AccountToManage(ctx, id)
		if err != nil {
			return "", err
		}
		if person.Machine {
			return "", pgx.ErrNoRows
		}
		if !access.Covers(base.Me(c).Permissions, person.Permissions) {
			return "", support.Kept(person.Name + " can do things that you cannot, so you cannot change this account.")
		}
		detail, err := work(ctx, tx, q, person)
		if err != nil || person.Role != access.RootRole {
			return detail, err
		}
		settings, err := s.Shared().WithTx(tx).InstanceSettings(ctx)
		if err == nil && !settings.HasRoot {
			err = support.Kept("Someone with the Root role has to be able to sign in. Give the role to another person first.")
		}
		return detail, err
	})
}

func (s Handlers) ChangePerson(c *gin.Context) {
	var input base.PersonInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok || base.Refuse(c, append(problems, input.Problems()...)...) {
		return
	}
	if s.changeAccount(c, "Changed an account", func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (string, error) {
		_, err := q.ChangePerson(ctx, queries.ChangePersonParams{ID: person.ID, Name: input.Name, Email: input.Email, Username: input.Username})
		return input.Email, err
	}) {
		c.Status(204)
	}
}

func (s Handlers) passwordLink(c *gin.Context, action string, toEmail bool) (link string, person queries.AccountToManageRow, ok bool) {
	ok = s.changeAccount(c, action, func(ctx context.Context, tx pgx.Tx, q *queries.Queries, one queries.AccountToManageRow) (_ string, err error) {
		person = one
		if !one.Active {
			return "", support.Kept("This account is deactivated.")
		}
		if allowed, err := accounts.PasswordAllowed(ctx, tx, one.ID); err != nil || !allowed {
			return "", cmp.Or[error](err, support.Kept("This account signs in through providers only. Allow a password first."))
		}
		if toEmail {
			link, err = accounts.LinkForEmail(ctx, tx, s.Origin, one.ID, 24*time.Hour)
		} else {
			link, err = accounts.PasswordLink(ctx, tx, s.Origin, one.ID, 24*time.Hour)
		}
		return "", err
	})
	return link, person, ok
}

func (s Handlers) PersonPasswordLink(c *gin.Context) {
	if link, _, ok := s.passwordLink(c, "Made a password link", false); ok {
		c.JSON(200, PasswordLinkAnswer{Link: link})
	}
}

const noEmail = "Email is not set up on this server."

// EmailPasswordLink sends the link to the person's own address and never shows it to who asked.
func (s Handlers) EmailPasswordLink(c *gin.Context) {
	if !s.EmailOn(c.Request.Context(), app.Transactional) {
		base.SettingsRefusal(c, noEmail)
		return
	}
	link, person, ok := s.passwordLink(c, "Emailed a password link", true)
	if !ok {
		return
	}
	brand, by := s.Brand(c.Request.Context()), base.Me(c).Name
	if err := s.SendLetter(c.Request.Context(), person.Email, "Choose your "+brand+" password", email.Letter{Kind: "Password", Meta: "link works for 24 hours", Title: "Choose your password",
		Parts:  []email.Part{{Text: "Hello " + person.Name + ", " + by + " sent you a link to choose a password for your " + brand + " account."}},
		Button: email.Link{Label: "Choose a password", URL: link},
		After:  "The link works once. If you did not expect this, ignore this message. Your password stays as it is.",
		Why:    "Sent because " + by + " asked for it in " + brand + "."}); err != nil {
		base.Problem(c, base.Upstream, "The message could not be sent. Make a link instead and give it to "+person.Name+".")
		return
	}
	c.Status(204)
}

func (s Handlers) SignOutPerson(c *gin.Context) {
	if s.changeAccount(c, "Signed someone out everywhere", func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (string, error) {
		_, err := accounts.SignOutPerson(ctx, tx, person.ID)
		return "", err
	}) {
		c.Status(204)
	}
}

func (s Handlers) PersonSessions(c *gin.Context) {
	id, ok := base.SettingsID(c, "person")
	if !ok {
		return
	}
	sessions, err := accounts.PersonSessions(c.Request.Context(), s.DB, id, base.Me(c).GrantID)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	c.JSON(200, base.Page[accounts.Session]{Items: sessions})
}

func (s Handlers) EndPersonSession(c *gin.Context) {
	session, ok := base.SettingsID(c, "session")
	if !ok {
		return
	}
	if s.changeAccount(c, "Signed someone out of one browser", func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (string, error) {
		ended, err := accounts.EndPersonSession(ctx, tx, person.ID, session)
		if err == nil && ended == 0 {
			err = pgx.ErrNoRows
		}
		return "", err
	}) {
		c.Status(204)
	}
}

// SetPersonRole gives a role. Without one, someone can still sign in but sees nothing.
func (s Handlers) SetPersonRole(c *gin.Context) {
	var input SetPersonRoleInput
	if !base.Bind(c, &input) {
		return
	}
	action := "Gave a role"
	if input.Role == "" {
		action = "Took away a role"
	}
	if s.changeAccount(c, action, func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (name string, err error) {
		if person.Deleted {
			return "", support.Kept("This account was deleted.")
		}
		if input.Role == "" {
			_, err = q.TakeRole(ctx, person.ID)
		} else {
			role, e := s.Shared().WithTx(tx).RolePermissions(ctx, shared.RolePermissionsParams{Kind: "instance", ID: input.Role})
			if e != nil {
				return "", e
			}
			if !access.Covers(base.Me(c).Permissions, role.Permissions) {
				return "", access.TooStrong
			}
			name = role.Name
			_, err = accounts.SetRole(ctx, tx, accounts.SetRoleParams{PersonID: person.ID, Role: input.Role})
		}
		return name, err
	}) {
		c.Status(204)
	}
}

// DeactivatePerson is for someone who is away or left. Everything stays, and it can be undone.
func (s Handlers) DeactivatePerson(c *gin.Context) {
	var input DeactivatePersonInput
	if !base.Bind(c, &input) {
		return
	}
	var moved int32
	if s.changeAccount(c, "Deactivated an account", func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (detail string, err error) {
		if person.ID == base.Me(c).ID {
			return "", support.Kept("You cannot deactivate your own account.")
		}
		if input.HandTo != nil {
			if moved, err = q.HandOverItems(ctx, queries.HandOverItemsParams{FromPerson: person.ID, ToPerson: *input.HandTo, Actor: base.Me(c).ID}); err != nil {
				return "", err
			}
			detail = fmt.Sprintf("Open items handed over: %d", moved)
		}
		changed, err := q.SetActive(ctx, queries.SetActiveParams{ID: person.ID, Active: false})
		if err == nil && changed == 0 {
			err = support.Kept("This account is deactivated already.")
		}
		if err == nil {
			_, err = accounts.SignOutPerson(ctx, tx, person.ID)
		}
		return detail, err
	}) {
		c.JSON(200, DeactivatePersonAnswer{Moved: moved})
	}
}

func (s Handlers) ActivatePerson(c *gin.Context) {
	if s.changeAccount(c, "Activated an account", func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (string, error) {
		changed, err := q.SetActive(ctx, queries.SetActiveParams{ID: person.ID, Active: true})
		if err == nil && changed == 0 {
			err = support.Kept("This account is active already, or it was deleted.")
		}
		return "", err
	}) {
		c.Status(204)
	}
}

// DeletePerson cannot be undone. The address is free afterwards, and the name stays on the work.
func (s Handlers) DeletePerson(c *gin.Context) {
	if s.changeAccountIn(c, "Deleted an account", func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (string, error) {
		if person.Active || person.Deleted {
			return "", support.Kept("Only a deactivated account can be deleted.")
		}
		if _, err := accounts.SignOutPerson(ctx, tx, person.ID); err != nil {
			return "", err
		}
		if err := q.ForgetSignIn(ctx, person.ID); err != nil {
			return "", err
		}
		if err := s.Chat.ForgetPerson(ctx, tx, person.ID); err != nil {
			return "", err
		}
		if err := q.ForgetPersonal(ctx, person.ID); err != nil {
			return "", err
		}
		if err := q.ForgetAddress(ctx, person.Email); err != nil {
			return "", err
		}
		_, err := q.DeletePerson(ctx, person.ID)
		return "", err
	}) {
		c.Status(204)
	}
}

// AnonymizePerson takes the name off the work of a deleted account, also where others mentioned it.
func (s Handlers) AnonymizePerson(c *gin.Context) {
	if s.changeAccount(c, "Removed the name of a deleted account", func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (string, error) {
		if !person.Deleted {
			return "", support.Kept("Only the name of a deleted account can be removed.")
		}
		if _, err := q.AnonymizePerson(ctx, person.ID); err != nil {
			return "", err
		}
		if err := q.AnonymizeItemMentions(ctx, person.ID); err != nil {
			return "", err
		}
		return "", q.AnonymizeWikiMentions(ctx, person.ID)
	}) {
		c.Status(204)
	}
}

// ResetTwoStep is for someone who lost the phone and the recovery codes. Their sessions end too.
func (s Handlers) ResetTwoStep(c *gin.Context) {
	if s.changeAccount(c, "Reset two-step sign-in", func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (string, error) {
		if _, err := accounts.SignOutPerson(ctx, tx, person.ID); err != nil {
			return "", err
		}
		_, err := accounts.RemoveTwoStep(ctx, tx, person.ID)
		return "", err
	}) {
		c.Status(204)
	}
}

// AllowPassword makes an account local, so that its person can choose a password, or lets it sign in through its linked
// providers only. Then the password goes, and so do links to choose one.
func (s Handlers) AllowPassword(c *gin.Context) {
	var input AllowPasswordInput
	if !base.Bind(c, &input) {
		return
	}
	action := "Allowed a password"
	if !input.Allowed {
		action = "Made an account sign in through providers only"
	}
	if s.changeAccount(c, action, func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (string, error) {
		if !input.Allowed {
			if has, err := q.HasEnabledProvider(ctx, person.ID); err != nil || !has {
				return "", cmp.Or[error](err, support.Kept("Link a sign-in provider that is on to this account first, or they couldn’t sign in."))
			}
			if err := accounts.DropPasswordLinks(ctx, tx, person.ID); err != nil {
				return "", err
			}
		}
		if err := accounts.AllowPassword(ctx, tx, accounts.AllowPasswordParams{ID: person.ID, Allowed: input.Allowed}); err != nil {
			return "", err
		}
		return "", nil
	}) {
		c.Status(204)
	}
}

// UnlinkPersonProvider takes a provider away from someone's account. Their role stays, as one from kam.
func (s Handlers) UnlinkPersonProvider(c *gin.Context) {
	provider, ok := base.SettingsID(c, "provider")
	if !ok {
		return
	}
	if s.changeAccount(c, "Unlinked a sign-in provider", func(ctx context.Context, tx pgx.Tx, q *queries.Queries, person queries.AccountToManageRow) (string, error) {
		gone, err := accounts.UnlinkProvider(ctx, tx, accounts.UnlinkProviderParams{ProviderID: provider, PersonID: person.ID})
		if err == nil && gone == 0 {
			err = pgx.ErrNoRows
		}
		return "", err
	}) {
		c.Status(204)
	}
}

type ListedPerson struct {
	queries.InstancePeopleRow
	Providers base.Raw[[]LinkedProvider] `json:"providers"`
}

type LinkedProvider struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Kind    string    `json:"kind"`
	Account string    `json:"account"`
	Syncs   bool      `json:"syncs"`
}

type SetPersonRoleInput struct {
	Role string `json:"role,omitempty" check:"max=4000" doc:"Empty takes the role away."`
}

type DeactivatePersonInput struct {
	HandTo *uuid.UUID `json:"handTo,omitempty"`
}

type AllowPasswordInput struct {
	Allowed bool `json:"allowed,omitempty"`
}

type AddPersonInput struct {
	base.PersonInput
	Invite bool `json:"invite,omitempty" doc:"Emails the link to the person instead of answering with it."`
}

type AddPersonAnswer struct {
	Link        string `json:"link" doc:"Empty when it was emailed."`
	EmailFailed bool   `json:"emailFailed" doc:"The account was added, but the invitation could not be sent. The link is for giving to the person another way."`
}

type PasswordLinkAnswer struct {
	Link string `json:"link"`
}

type DeactivatePersonAnswer struct {
	Moved int32 `json:"moved"`
}
