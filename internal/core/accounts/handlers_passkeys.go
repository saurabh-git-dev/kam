package accounts

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"slices"
	"strings"
	"unicode/utf8"

	"kam/internal/core/accounts/queries"
	"kam/internal/core/base"
	"kam/internal/platform/email"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// mailCode sends a code to the address of the account, to sign in or, when confirming, to confirm that it is them while
// signed in. Only the newest one works.
func (s Handlers) mailCode(c *gin.Context, who uuid.UUID, st Steps, confirming bool) {
	ctx := c.Request.Context()
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	code := fmt.Sprintf("%06d", number)
	count, err := s.Queries.NewMailCode(ctx, queries.NewMailCodeParams{PersonID: who, Data: support.Digest(code)})
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	if count == 0 {
		base.Problem(c, base.RateLimited, "A code is on its way already. You can ask for a new one after 30 seconds.")
		return
	}
	brand := s.Brand(ctx)
	kind, title, page := "Sign-in code", "Your code to sign in", "the sign-in page"
	warning := "If you did not try to sign in, someone knows your password. Change it now."
	if confirming {
		kind, title, page = "Confirmation code", "Your code to confirm that it is you", "the page that asked for it"
		warning = "If you did not ask for it, someone may be using your account: sign out everywhere and tell the person who runs " + brand + "."
	}
	letter := email.Letter{Kind: kind, Meta: "works for 10 minutes", Title: title, Parts: []email.Part{
		{Code: code[:3] + " " + code[3:]},
		{Text: "Hello " + st.Name + ", enter it on " + page + ". It works once. " + brand + " never asks you for it by phone or message."},
		{Small: warning},
	}, Why: "Sent to " + st.Address + " about your " + brand + " account."}
	if err := s.SendLetter(ctx, st.Address, code+" is your "+brand+" code", letter); err != nil {
		log.Print("A sign-in code could not be sent")
		base.Problem(c, base.Upstream, "The email could not be sent. Use another way, or try again later.")
		return
	}
	c.Status(204)
}

// startPasskey keeps the challenge, so that only an answer to this very question counts.
func (s Handlers) startPasskey(c *gin.Context, who uuid.UUID, kind string, options any, session *webauthn.SessionData, err error) {
	var data []byte
	if err == nil {
		data, err = json.Marshal(session)
	}
	if err == nil {
		err = s.Queries.KeepChallenge(c.Request.Context(), queries.KeepChallengeParams{PersonID: who, Kind: kind, Data: data})
	}
	if err != nil {
		log.Printf("A passkey could not be asked for: %v", err)
		base.Problem(c, base.Internal, "")
		return
	}
	c.JSON(200, options)
}

func (s Handlers) askPasskey(c *gin.Context, who uuid.UUID, st Steps) {
	if !slices.Contains(st.Usable(), StepPasskey) {
		base.Problem(c, base.NotFound, "")
		return
	}
	owner, err := s.Service.KeyOwner(c.Request.Context(), who, st)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	party, err := s.Service.PasskeyParty()
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	options, session, err := party.BeginLogin(owner, webauthn.WithUserVerification(protocol.VerificationPreferred))
	s.startPasskey(c, who, "passkey-use", options, session, err)
}

func passkeyRefused(c *gin.Context) {
	base.Problem(c, base.Forbidden, "That passkey did not work. Try again, or use another way.")
}

func (s Handlers) usePasskey(c *gin.Context, who uuid.UUID, st Steps) bool {
	var input UsePasskeyInput
	if !base.BindText(c, &input) {
		return false
	}
	if !slices.Contains(st.Usable(), StepPasskey) {
		base.Problem(c, base.NotFound, "")
		return false
	}
	ctx := c.Request.Context()
	keys, ok := s.attempt(c, "code", who.String())
	if !ok {
		return false
	}
	owner, err := s.Service.KeyOwner(ctx, who, st)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return false
	}
	party, err := s.Service.PasskeyParty()
	if err != nil {
		base.Problem(c, base.Internal, "")
		return false
	}
	session, err := s.Service.TakePasskey(ctx, who, "passkey-use")
	if err != nil {
		passkeyRefused(c)
		return false
	}
	answer, err := protocol.ParseCredentialRequestResponseBytes(input.Credential)
	if err != nil {
		passkeyRefused(c)
		return false
	}
	key, err := party.ValidateLogin(owner, session, answer)
	if err != nil || key.Authenticator.CloneWarning {
		// A counter that went back can mean that someone copied the key.
		passkeyRefused(c)
		return false
	}
	data, err := json.Marshal(key)
	if err == nil {
		err = s.Queries.PasskeyUsed(ctx, queries.PasskeyUsedParams{PersonID: who, CredentialID: key.ID, Credential: data})
	}
	if err == nil {
		err = s.Queries.ForgetAttempts(ctx, keys)
	}
	if err != nil {
		base.Problem(c, base.Internal, "")
		return false
	}
	return true
}

func (s Handlers) offerPasskey(c *gin.Context, who uuid.UUID, st Steps) {
	if !slices.Contains(st.Allowed, StepPasskey) {
		notAllowed(c)
		return
	}
	owner, err := s.Service.KeyOwner(c.Request.Context(), who, st)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	if len(owner.Keys) >= 20 {
		base.Problem(c, base.Conflict, "You have 20 passkeys already. Remove one first.")
		return
	}
	party, err := s.Service.PasskeyParty()
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	options, session, err := party.BeginRegistration(owner, webauthn.WithExclusions(webauthn.Credentials(owner.Keys).CredentialDescriptors()),
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{ResidentKey: protocol.ResidentKeyRequirementPreferred, UserVerification: protocol.VerificationPreferred}),
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation))
	s.startPasskey(c, who, "passkey-add", options, session, err)
}

func (s Handlers) addPasskey(c *gin.Context, who uuid.UUID, st Steps) bool {
	var input AddPasskeyInput
	if !base.BindText(c, &input) {
		return false
	}
	if !slices.Contains(st.Allowed, StepPasskey) {
		notAllowed(c)
		return false
	}
	if input.Name = strings.TrimSpace(input.Name); input.Name == "" || utf8.RuneCountInString(input.Name) > 60 || strings.ContainsRune(input.Name, 0) {
		input.Name = "Passkey"
	}
	ctx := c.Request.Context()
	owner, err := s.Service.KeyOwner(ctx, who, st)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return false
	}
	party, err := s.Service.PasskeyParty()
	if err != nil {
		base.Problem(c, base.Internal, "")
		return false
	}
	session, err := s.Service.TakePasskey(ctx, who, "passkey-add")
	if err != nil {
		passkeyRefused(c)
		return false
	}
	answer, err := protocol.ParseCredentialCreationResponseBytes(input.Credential)
	if err != nil {
		passkeyRefused(c)
		return false
	}
	key, err := party.CreateCredential(owner, session, answer)
	if err != nil {
		passkeyRefused(c)
		return false
	}
	data, err := json.Marshal(key)
	if err == nil {
		_, err = s.Queries.AddPasskey(ctx, queries.AddPasskeyParams{PersonID: who, Name: input.Name, CredentialID: key.ID, Credential: data})
	}
	if errors.Is(err, pgx.ErrNoRows) {
		base.Problem(c, base.Conflict, "This passkey is in use already.")
		return false
	}
	if err != nil {
		base.Problem(c, base.Internal, "")
		return false
	}
	return true
}

type UsePasskeyInput struct {
	Credential json.RawMessage `json:"credential,omitempty"`
}

type AddPasskeyInput struct {
	Name       string          `json:"name,omitempty" check:"max=65536" doc:"Up to 60 characters; Passkey otherwise."`
	Credential json.RawMessage `json:"credential,omitempty"`
}

// PasskeyOptions are the WebAuthn options that the browser passes to navigator.credentials, to make or use a passkey.
type PasskeyOptions map[string]any
