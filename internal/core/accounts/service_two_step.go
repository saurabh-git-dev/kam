package accounts

import (
	"context"
	"kam/internal/core/app"
	"slices"
	"strings"
	"time"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/points/auth"
	"kam/internal/core/access"
	"kam/internal/core/accounts/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
)

// The second steps someone can have. A recovery code replaces any of them once.
const (
	StepApp      = "app"
	StepPasskey  = "passkey"
	StepEmail    = "email"
	stepRecovery = "recovery"
)

func TwoStepScope(person uuid.UUID) []byte { return []byte("two-step " + person.String()) }

// Root has its own rule; the rule for everyone with a password covers the other roles.
func needsTwoStep(settings shared.InstanceSettingsRow, role string) bool {
	if role == access.RootRole {
		return settings.RootTwoStep
	}
	return settings.TwoStepRequired
}

// errUnreadableApp stops at the second step: an app whose secret can't be read still counts as one, so the password alone
// never lets anyone in.
const errUnreadableApp = support.Refusal(product.Name + " can't check codes from your authenticator app any more, because the KAM_SECRET_KEY of this server was changed. " +
	"Use a recovery code or another second step, or ask someone who manages people to reset your two-step sign-in. The server command account reset also does that.")

type Steps struct {
	queries.SecondStepsRow
	// allowed are switched on in the settings and work on this server.
	Allowed  []string
	Required bool
	// EmailOn is whether this server can send the account's mail.
	EmailOn bool
}

// possibleSteps leaves out what is switched off, and what cannot work here. It is never empty, because someone who must have
// a second step could then not get in at all.
func (s Service) possibleSteps(settings shared.InstanceSettingsRow, emailOn bool) []string {
	var allowed []string
	if settings.StepPasskey && s.PasskeysWork() {
		allowed = append(allowed, StepPasskey)
	}
	if settings.StepApp {
		allowed = append(allowed, StepApp)
	}
	if settings.StepEmail && emailOn {
		allowed = append(allowed, StepEmail)
	}
	if len(allowed) == 0 {
		return []string{StepApp}
	}
	return allowed
}

func (s Service) StepsOf(ctx context.Context, who uuid.UUID) (Steps, error) {
	settings, err := s.Shared().InstanceSettings(ctx)
	if err != nil {
		return Steps{}, err
	}
	row, err := s.Queries.SecondSteps(ctx, who)
	emailOn := s.EmailOn(ctx, app.Transactional)
	return Steps{row, s.possibleSteps(settings, emailOn), needsTwoStep(settings, row.Role), emailOn}, err
}

func (st Steps) has(kind string) bool {
	switch kind {
	case StepApp:
		return st.App
	case StepPasskey:
		return st.Passkeys > 0
	case StepEmail:
		return st.Email
	}
	return false
}

// Usable lists what the person can use now, with their own choice first.
func (st Steps) Usable() []string {
	usable := slices.DeleteFunc(slices.Clone(st.Allowed), func(kind string) bool { return !st.has(kind) })
	if i := slices.Index(usable, st.Prefer); i > 0 {
		usable = slices.Insert(slices.Delete(usable, i, i+1), 0, st.Prefer)
	}
	return usable
}

// Next says what has to follow the password. Someone whose only second step was switched off sets up another one.
func (st Steps) Next() string {
	switch {
	case len(st.Usable()) > 0:
		return "code"
	case st.Required || st.App || st.Email || st.Passkeys > 0:
		return "setup"
	}
	return ""
}

func HiddenAddress(address string) string {
	name, host, _ := strings.Cut(address, "@")
	first := []rune(name)
	return string(first[:min(1, len(first))]) + "•••@" + host
}

// CodeInput is a code for a second step. Kind says which, or is left out for a code that tells by its length.
type CodeInput struct {
	Kind string `json:"kind,omitempty" enum:"app,email,recovery"`
	Code string `json:"code,omitempty" check:"max=4000"`
}

func (s Service) UseCode(ctx context.Context, who uuid.UUID, st Steps, input CodeInput) (bool, error) {
	code := PlainCode(input.Code)
	if input.Kind == stepRecovery || input.Kind == "" && len(code) == 16 {
		count, err := s.Queries.UseRecoveryCode(ctx, queries.UseRecoveryCodeParams{PersonID: who, Code: support.Digest(code)})
		return count == 1, err
	}
	if input.Kind == "" {
		input.Kind = StepApp
	}
	if !slices.Contains(st.Usable(), input.Kind) {
		return false, nil
	}
	if input.Kind == StepEmail {
		return s.UseMailCode(ctx, who, code)
	}
	if input.Kind != StepApp {
		return false, nil
	}
	secret, err := s.IntegrationCipher.Open(nil, nil, st.SealedSecret, TwoStepScope(who))
	if err != nil {
		return false, errUnreadableApp
	}
	step, right := auth.CheckCode(secret, code, time.Now())
	if !right {
		return false, nil
	}
	count, err := s.Queries.UseCode(ctx, queries.UseCodeParams{PersonID: who, Step: step})
	return count == 1, err
}

func PlainCode(code string) string {
	return strings.ToLower(strings.NewReplacer(" ", "", "-", "").Replace(code))
}

// NeedsMoreForReset tells whether a password link that came by email is too little. When codes come by email as well, whoever
// reads that mailbox would otherwise have both steps.
func (st Steps) NeedsMoreForReset(byEmail bool) bool {
	return byEmail && slices.Contains(st.Usable(), StepEmail)
}
