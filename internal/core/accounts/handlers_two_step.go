package accounts

import (
	"errors"
	"slices"
	"time"

	"kam/internal/contracts/points/auth"
	"kam/internal/core/accounts/queries"
	"kam/internal/core/base"
	"kam/internal/platform/email"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"kam/internal/platform/product"
)

func (s Handlers) afterPassword(c *gin.Context, who uuid.UUID) {
	ctx := c.Request.Context()
	st, err := s.Service.StepsOf(ctx, who)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	next := st.Next()
	if next == "" {
		if s.createSession(c, who) {
			c.Status(204)
		}
		return
	}
	token := support.Token()
	if err := s.Queries.AddSignInStep(ctx, queries.AddSignInStepParams{TokenHash: support.Digest(token), PersonID: who}); err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	s.cookie(c, product.Name+"_step", token, StepPath, 600)
	methods := st.Allowed
	if next == "code" {
		methods = st.Usable()
	}
	c.JSON(200, NextStep{Next: next, Methods: methods, Address: HiddenAddress(st.Address)})
}

const StepPath = "/api/auth"

// duringStep runs work for someone who is in the second part of signing in. They have given the right password and nothing
// more, so they can add a second step only while they have none.
func (s Handlers) duringStep(c *gin.Context, next string, work func(*gin.Context, uuid.UUID, Steps)) {
	token, err := c.Cookie(product.Name + "_step")
	var who uuid.UUID
	if err == nil {
		who, err = s.Queries.SignInStep(c.Request.Context(), support.Digest(token))
	}
	if err != nil {
		base.Problem(c, base.Unauthorized, "That took too long. Enter your password again.")
		return
	}
	st, err := s.Service.StepsOf(c.Request.Context(), who)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	if next != "" && st.Next() != next {
		base.Problem(c, base.Conflict, "This is not possible now. Sign in again.")
		return
	}
	work(c, who, st)
}

func (s Handlers) finishStep(c *gin.Context, who uuid.UUID) bool {
	if err := s.Queries.DropSignInSteps(c.Request.Context(), who); err != nil {
		base.Problem(c, base.Internal, "")
		return false
	}
	s.cookie(c, product.Name+"_step", "", StepPath, -1)
	return s.createSession(c, who)
}

func (s Handlers) addedStep(c *gin.Context, who uuid.UUID) {
	if codes, ok := s.newRecovery(c, who); ok && s.finishStep(c, who) {
		c.JSON(200, RecoveryCodes{Recovery: codes})
	}
}

func (s Handlers) StepCode(c *gin.Context) {
	s.duringStep(c, "code", func(c *gin.Context, who uuid.UUID, st Steps) {
		var input CodeInput
		if base.Bind(c, &input) && s.checkCode(c, who, st, input) && s.finishStep(c, who) {
			c.Status(204)
		}
	})
}

func (s Handlers) StepMail(c *gin.Context) {
	s.duringStep(c, "", func(c *gin.Context, who uuid.UUID, st Steps) {
		if st.Next() == "code" && !slices.Contains(st.Usable(), StepEmail) || !slices.Contains(st.Allowed, StepEmail) {
			base.Problem(c, base.NotFound, "")
			return
		}
		s.mailCode(c, who, st, false)
	})
}

func (s Handlers) StepAskPasskey(c *gin.Context) {
	s.duringStep(c, "code", func(c *gin.Context, who uuid.UUID, st Steps) { s.askPasskey(c, who, st) })
}

func (s Handlers) StepUsePasskey(c *gin.Context) {
	s.duringStep(c, "code", func(c *gin.Context, who uuid.UUID, st Steps) {
		if s.usePasskey(c, who, st) && s.finishStep(c, who) {
			c.Status(204)
		}
	})
}

func (s Handlers) StepSetup(c *gin.Context) {
	s.duringStep(c, "setup", func(c *gin.Context, who uuid.UUID, st Steps) { s.startApp(c, who, st) })
}

func (s Handlers) StepConfirm(c *gin.Context) {
	s.duringStep(c, "setup", func(c *gin.Context, who uuid.UUID, st Steps) {
		if s.confirmNew(c, who, st) {
			s.addedStep(c, who)
		}
	})
}

func (s Handlers) StepOfferPasskey(c *gin.Context) {
	s.duringStep(c, "setup", func(c *gin.Context, who uuid.UUID, st Steps) { s.offerPasskey(c, who, st) })
}

func (s Handlers) StepAddPasskey(c *gin.Context) {
	s.duringStep(c, "setup", func(c *gin.Context, who uuid.UUID, st Steps) {
		if s.addPasskey(c, who, st) {
			s.addedStep(c, who)
		}
	})
}

func (s Handlers) withSteps(c *gin.Context, work func(*gin.Context, uuid.UUID, Steps)) {
	st, err := s.Service.StepsOf(c.Request.Context(), base.Me(c).ID)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	work(c, base.Me(c).ID, st)
}

// provedSteps lets in someone who has just shown that it is really them. Anyone at an unlocked computer could otherwise add
// their own phone.
func (s Handlers) provedSteps(c *gin.Context, work func(*gin.Context, uuid.UUID, Steps)) {
	s.withSteps(c, func(c *gin.Context, who uuid.UUID, st Steps) {
		if s.RecentProof(c) {
			work(c, who, st)
		}
	})
}

func (s Handlers) proveStep(c *gin.Context) {
	if err := s.StepUp.Prove(c.Request.Context(), base.Me(c).GrantID); err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	c.Status(204)
}

func (s Handlers) TwoStep(c *gin.Context) {
	s.withSteps(c, func(c *gin.Context, who uuid.UUID, st Steps) {
		ctx := c.Request.Context()
		password, err := s.Queries.PersonHasPassword(ctx, who)
		if err != nil {
			base.Problem(c, base.Internal, "")
			return
		}
		settings, err := s.Shared().InstanceSettings(ctx)
		if err != nil {
			base.Problem(c, base.Internal, "")
			return
		}
		passkeys, err := s.Queries.Passkeys(ctx, who)
		if err != nil {
			base.Problem(c, base.Internal, "")
			return
		}
		ok, err := s.StepUp.Recent(ctx, base.Me(c).GrantID)
		if err != nil {
			base.Problem(c, base.Internal, "")
			return
		}
		keys := make([]Passkey, len(passkeys))
		for i, key := range passkeys {
			keys[i] = Passkey{ID: key.ID, Name: key.Name, CreatedAt: key.CreatedAt, UsedAt: key.UsedAt}
		}
		usable := st.Usable()
		again, err := s.signInAgainWays(ctx, who, st)
		if err != nil {
			base.Problem(c, base.Internal, "")
			return
		}
		c.JSON(200, TwoStepAnswer{Available: password && settings.PasswordLogin, Allowed: st.Allowed, Usable: usable, App: st.App, Email: st.Email, Passkeys: keys,
			Address: st.Address, On: len(usable) > 0, Required: st.Required, RecoveryLeft: st.RecoveryLeft, Proved: ok, MailToConfirm: s.mailsToConfirm(st), SignInAgain: again})
	})
}

// With a second step, only that counts as proof. Before, it is the password, or a code sent to the account's address.
func (s Handlers) TwoStepProve(c *gin.Context) {
	s.withSteps(c, func(c *gin.Context, who uuid.UUID, st Steps) {
		var input TwoStepProveInput
		if !base.Bind(c, &input) {
			return
		}
		if len(st.Usable()) > 0 {
			if s.checkCode(c, who, st, input.CodeInput) {
				s.proveStep(c)
			}
			return
		}
		if input.Kind == StepEmail {
			if !s.mailsToConfirm(st) {
				base.Problem(c, base.NotFound, "")
				return
			}
			keys, ok := s.attempt(c, "code", who.String())
			if !ok {
				return
			}
			used, err := s.Service.UseMailCode(c.Request.Context(), who, PlainCode(input.Code))
			if s.answerCode(c, used, err, keys) {
				s.proveStep(c)
			}
			return
		}
		keys, ok := s.attempt(c, "confirm", who.String())
		if !ok {
			return
		}
		hash, err := s.Queries.PersonPassword(c.Request.Context(), who)
		if err != nil {
			base.Problem(c, base.Internal, "")
			return
		}
		if !CheckPassword(c.Request.Context(), input.Password, hash) {
			base.Problem(c, base.Forbidden, "That password is not right.")
			return
		}
		if err := s.Queries.DeleteSignInAttempts(c.Request.Context(), keys); err != nil {
			base.Problem(c, base.Internal, "")
			return
		}
		s.proveStep(c)
	})
}

func (s Handlers) TwoStepAskPasskey(c *gin.Context) {
	s.withSteps(c, func(c *gin.Context, who uuid.UUID, st Steps) { s.askPasskey(c, who, st) })
}

func (s Handlers) TwoStepUsePasskey(c *gin.Context) {
	s.withSteps(c, func(c *gin.Context, who uuid.UUID, st Steps) {
		if s.usePasskey(c, who, st) {
			s.proveStep(c)
		}
	})
}

// TwoStepMail sends a code to confirm that it is them: as a second step, or, for someone without one, in place of the
// password.
func (s Handlers) TwoStepMail(c *gin.Context) {
	s.withSteps(c, func(c *gin.Context, who uuid.UUID, st Steps) {
		if !slices.Contains(st.Allowed, StepEmail) && !s.mailsToConfirm(st) {
			base.Problem(c, base.NotFound, "")
			return
		}
		s.mailCode(c, who, st, true)
	})
}

func (s Handlers) mailsToConfirm(st Steps) bool {
	return len(st.Usable()) == 0 && st.EmailOn && st.Address != ""
}

func (s Handlers) addedOwnStep(c *gin.Context, who uuid.UUID, before Steps) {
	if len(before.Usable()) > 0 && before.RecoveryLeft > 0 {
		c.JSON(200, RecoveryCodes{Recovery: []string{}})
		return
	}
	if codes, ok := s.newRecovery(c, who); ok {
		c.JSON(200, RecoveryCodes{Recovery: codes})
	}
}

func (s Handlers) TwoStepSetup(c *gin.Context) {
	s.provedSteps(c, s.startApp)
}

func (s Handlers) TwoStepConfirm(c *gin.Context) {
	s.provedSteps(c, func(c *gin.Context, who uuid.UUID, st Steps) {
		if s.confirmNew(c, who, st) {
			s.addedOwnStep(c, who, st)
		}
	})
}

func (s Handlers) TwoStepOfferPasskey(c *gin.Context) {
	s.provedSteps(c, s.offerPasskey)
}

func (s Handlers) TwoStepAddPasskey(c *gin.Context) {
	s.provedSteps(c, func(c *gin.Context, who uuid.UUID, st Steps) {
		if s.addPasskey(c, who, st) {
			s.addedOwnStep(c, who, st)
		}
	})
}

func (s Handlers) TwoStepRecovery(c *gin.Context) {
	s.provedSteps(c, func(c *gin.Context, who uuid.UUID, st Steps) {
		if len(st.Usable()) == 0 {
			base.Problem(c, base.Conflict, "")
			return
		}
		if codes, ok := s.newRecovery(c, who); ok {
			c.JSON(200, RecoveryCodes{Recovery: codes})
		}
	})
}

func (s Handlers) TwoStepPrefer(c *gin.Context) {
	s.withSteps(c, func(c *gin.Context, who uuid.UUID, st Steps) {
		var input TwoStepPreferInput
		if !base.Bind(c, &input) {
			return
		}
		if !slices.Contains(st.Usable(), input.Kind) {
			base.Refuse(c, base.FieldError{Pointer: "#/kind", Detail: "This second step is not set up."})
			return
		}
		if err := s.Queries.PreferStep(c.Request.Context(), queries.PreferStepParams{PersonID: who, Prefer: input.Kind}); err != nil {
			base.Problem(c, base.Internal, "")
			return
		}
		c.Status(204)
	})
}

func (s Handlers) TwoStepRemove(c *gin.Context) {
	s.provedSteps(c, s.removeStep)
}

// removeStep takes away one second step. The last one stays when someone must have one, and takes everything else along
// when not.
func (s Handlers) removeStep(c *gin.Context, who uuid.UUID, st Steps) {
	var input RemoveStepInput
	if !base.Bind(c, &input) {
		return
	}
	ctx := c.Request.Context()
	label := ""
	err := s.Tx(ctx, func(tx pgx.Tx) (err error) {
		q := s.Queries.WithTx(tx)
		if err := q.LockTwoStep(ctx, who); err != nil {
			return err
		}
		switch input.Kind {
		case StepApp:
			err = q.RemoveAppStep(ctx, who)
		case StepEmail:
			err = q.TurnOffEmailStep(ctx, who)
		case StepPasskey:
			label, err = q.RemovePasskey(ctx, queries.RemovePasskeyParams{ID: input.ID, PersonID: who})
		default:
			err = pgx.ErrNoRows
		}
		if err != nil {
			return err
		}
		if st.SecondStepsRow, err = q.SecondSteps(ctx, who); err != nil || len(st.Usable()) > 0 {
			return err
		}
		if st.Required {
			return support.Refusal("Two-step sign-in is required for you. Add another second step before you remove this one.")
		}
		_, err = q.RemoveTwoStep(ctx, who)
		return err
	})
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	s.sendNotice(c, st, stepRemovedLetter(s.Brand(ctx), s.Origin, st.Name, input.Kind, label, Device(c.Request.UserAgent()), len(st.Usable()) == 0, time.Now()))
	c.Status(204)
}

// sendNotice sends a security notice to the address of the account. Sending notes its own failure for the email settings
// to show, and what the person did stays done.
func (s Handlers) sendNotice(c *gin.Context, st Steps, letter email.Letter) {
	_ = s.SendLetter(c.Request.Context(), st.Address, letter)
}

// sendStepAddedNotice tells the person of their new second step. label is the name of a passkey.
func (s Handlers) sendStepAddedNotice(c *gin.Context, st Steps, kind, label string) {
	s.sendNotice(c, st, stepAddedLetter(s.Brand(c.Request.Context()), s.Origin, st.Name, kind, label, Device(c.Request.UserAgent()), time.Now()))
}

func (s Handlers) newRecovery(c *gin.Context, who uuid.UUID) ([]string, bool) {
	codes := auth.RecoveryCodes()
	var hashes [][]byte
	for _, code := range codes {
		hashes = append(hashes, support.Digest(PlainCode(code)))
	}
	if err := s.Queries.SetRecoveryCodes(c.Request.Context(), queries.SetRecoveryCodesParams{PersonID: who, Recovery: hashes}); err != nil {
		base.Problem(c, base.Internal, "")
		return nil, false
	}
	return codes, true
}

func notAllowed(c *gin.Context) {
	base.Problem(c, base.Conflict, "This second step is switched off.")
}

// startApp makes a secret for an authenticator app. It counts only after confirmNew.
func (s Handlers) startApp(c *gin.Context, who uuid.UUID, st Steps) {
	if !slices.Contains(st.Allowed, StepApp) {
		notAllowed(c)
		return
	}
	secret := auth.CodeSecret()
	count, err := s.Queries.StartTwoStep(c.Request.Context(), queries.StartTwoStepParams{PersonID: who, SealedSecret: s.IntegrationCipher.Seal(nil, nil, secret, TwoStepScope(who))})
	if err == nil && count == 0 {
		err = support.Refusal("You have an authenticator app already. Remove it first.")
	}
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	address, key := auth.CodeAddress(secret, st.Address)
	c.JSON(200, AppSetup{Address: address, Key: key})
}

func (s Handlers) confirmNew(c *gin.Context, who uuid.UUID, st Steps) bool {
	var input CodeInput
	if !base.Bind(c, &input) {
		return false
	}
	ctx := c.Request.Context()
	keys, ok := s.attempt(c, "code", who.String())
	if !ok {
		return false
	}
	right := false
	var err error
	if input.Kind == StepEmail {
		if !slices.Contains(st.Allowed, StepEmail) {
			notAllowed(c)
			return false
		}
		if right, err = s.Service.UseMailCode(ctx, who, input.Code); err == nil && right {
			err = s.Queries.TurnOnEmailStep(ctx, who)
		}
	} else {
		var secret []byte
		if !st.App && len(st.SealedSecret) > 0 {
			if secret, err = s.IntegrationCipher.Open(nil, nil, st.SealedSecret, TwoStepScope(who)); err != nil {
				err = support.Refusal("Start again with a new QR code. This one can't be used any more.")
			}
		}
		if err == nil && secret != nil {
			step, fits := auth.CheckCode(secret, PlainCode(input.Code), time.Now())
			if fits {
				var count int64
				// The secret is compared, so that one which was replaced meanwhile does not count.
				count, err = s.Queries.ConfirmTwoStep(ctx, queries.ConfirmTwoStepParams{PersonID: who, Step: step, SealedSecret: st.SealedSecret})
				right = count == 1
			}
		}
	}
	if !s.answerCode(c, right, err, keys) {
		return false
	}
	kind := StepApp
	if input.Kind == StepEmail {
		kind = StepEmail
	}
	s.sendStepAddedNotice(c, st, kind, "")
	return true
}

func (s Handlers) answerCode(c *gin.Context, right bool, err error, keys []string) bool {
	if err == nil && right {
		err = s.Queries.DeleteSignInAttempts(c.Request.Context(), keys)
	}
	if refusal, ok := errors.AsType[support.Refusal](err); ok {
		base.Problem(c, base.Conflict, string(refusal))
		return false
	}
	if err != nil {
		base.Problem(c, base.Internal, "")
		return false
	}
	if !right {
		base.Problem(c, base.Forbidden, "That code isn’t right, or it was used already. Check it and try again.")
	}
	return right
}

// checkCode takes a code from the app, from an email, or a recovery code. Each works once.
func (s Handlers) checkCode(c *gin.Context, who uuid.UUID, st Steps, input CodeInput) bool {
	ctx := c.Request.Context()
	keys, ok := s.attempt(c, "code", who.String())
	if !ok {
		return false
	}
	used, err := s.Service.UseCode(ctx, who, st, input)
	return s.answerCode(c, used, err, keys)
}

type TwoStepProveInput struct {
	CodeInput
	Password string `json:"password,omitempty" check:"max=4000"`
}

type TwoStepPreferInput struct {
	Kind string `json:"kind,omitempty" check:"required" enum:"app,passkey,email"`
}

type RemoveStepInput struct {
	Kind string    `json:"kind,omitempty" check:"required" enum:"app,passkey,email"`
	ID   uuid.UUID `json:"id,omitempty" doc:"The passkey, when removing one."`
}

type NextStep struct {
	Address string   `json:"address"`
	Methods []string `json:"methods" enum:"app,passkey,email"`
	Next    string   `json:"next" enum:"code,setup"`
}

// RecoveryCodes are new recovery codes, shown once. Empty when someone keeps the ones they have.
type RecoveryCodes struct {
	Recovery []string `json:"recovery"`
}

type Passkey struct {
	CreatedAt pgtype.Timestamptz `json:"createdAt"`
	ID        uuid.UUID          `json:"id"`
	Name      string             `json:"name"`
	UsedAt    pgtype.Timestamptz `json:"usedAt"`
}

type TwoStepAnswer struct {
	Address   string   `json:"address"`
	Allowed   []string `json:"allowed" enum:"app,passkey,email"`
	App       bool     `json:"app"`
	Available bool     `json:"available"`
	Email     bool     `json:"email"`
	// MailToConfirm: someone without a second step can confirm that it is them with a code sent to their address.
	MailToConfirm bool `json:"mailToConfirm"`
	// SignInAgain: providers linked to the account where signing in again confirms that it is them, without a second step.
	SignInAgain  []SignInWay `json:"signInAgain"`
	On           bool        `json:"on"`
	Passkeys     []Passkey   `json:"passkeys"`
	Proved       bool        `json:"proved"`
	RecoveryLeft int32       `json:"recoveryLeft"`
	Required     bool        `json:"required"`
	Usable       []string    `json:"usable" enum:"app,passkey,email"`
}

type AppSetup struct {
	Address string `json:"address"`
	Key     string `json:"key"`
}
