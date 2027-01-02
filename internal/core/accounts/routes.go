package accounts

import (
	signin "kam/internal/contracts/points/auth"
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/backups"
	"kam/internal/core/base"
	"kam/internal/core/spec"
)

func (s Handlers) Routes(private *spec.Group) {
	// The web app's client has these under auth, as before they had a folder of their own.
	private = private.In("auth")
	private.GET("/me", s.ShowMe).Returns(200, ShowMeAnswer{}).Redirects(302).Is(base.BeforeLinking)
	private.POST("/time-zone", s.SetTimeZone).Reads(SetTimeZoneInput{}).Returns(200, SetTimeZoneAnswer{}).Problems(400)
	private.GET("/time-zones", s.TimeZones).Returns(200, base.Page[string]{})
	private.GET("/sessions", s.MySessions).Returns(200, base.Page[Session]{})
	private.POST("/sessions/:session/remove", s.EndMySession).Returns(204, nil).Problems(404, 409)
	private.POST("/sessions/remove-others", s.EndMyOtherSessions).Returns(204, nil)
	private.GET("/two-step", s.TwoStep).Returns(200, TwoStepAnswer{})
	private.GET("/sign-in-providers", s.MyProviders).Returns(200, MyProvidersAnswer{}).Is(base.BeforeLinking)
	private.POST("/sign-in-providers/:provider/remove", s.UnlinkMyProvider).Returns(204, nil).Problems(404)
	private.POST("/sign-in-providers/:provider/link", s.LinkMyProvider).Returns(200, LinkMyProviderAnswer{}).Problems(403, 404).Is(base.BeforeLinking)
	private.POST("/password-link", s.MyPasswordLink).Returns(200, MyPasswordLinkAnswer{}).Problems(403)
	private.POST("/two-step/prove", s.TwoStepProve).Reads(TwoStepProveInput{}).Returns(204, nil).Problems(400, 403, 409, 429)
	private.POST("/two-step/passkey", s.TwoStepAskPasskey).Returns(200, PasskeyOptions{}).Problems(404)
	private.POST("/two-step/passkey/use", s.TwoStepUsePasskey).Reads(UsePasskeyInput{}).Returns(204, nil).Problems(400, 403, 404, 429)
	private.POST("/two-step/sign-in-again/:provider", s.SignInAgain).Says("Starts signing in again at a linked provider, to confirm that it is them").Returns(200, LinkMyProviderAnswer{}).Problems(404)
	private.POST("/two-step/email", s.TwoStepMail).Returns(204, nil).Problems(404, 429, 502)
	private.POST("/two-step/setup", s.TwoStepSetup).Returns(200, AppSetup{}).Problems(403, 409)
	private.POST("/two-step/confirm", s.TwoStepConfirm).Reads(CodeInput{}).Returns(200, RecoveryCodes{}).Problems(400, 403, 409, 429)
	private.POST("/two-step/passkey/new", s.TwoStepOfferPasskey).Returns(200, PasskeyOptions{}).Problems(403, 409)
	private.POST("/two-step/passkey/add", s.TwoStepAddPasskey).Reads(AddPasskeyInput{}).Returns(200, RecoveryCodes{}).Problems(400, 403, 409)
	private.POST("/two-step/recovery", s.TwoStepRecovery).Returns(200, RecoveryCodes{}).Problems(403, 409)
	private.POST("/two-step/prefer", s.TwoStepPrefer).Reads(TwoStepPreferInput{}).Returns(204, nil).Problems(400)
	private.POST("/two-step/remove", s.TwoStepRemove).Reads(RemoveStepInput{}).Returns(204, nil).Problems(400, 403, 409)
}

// PublicRoutes are for signing in, so they need no session.
func (s Handlers) PublicRoutes(router *spec.Group) {
	router = router.In("auth")
	router.GET("/api/auth/options", s.SignInOptions).Returns(200, SignInOptionsAnswer{})
	router.POST("/api/auth/login", s.Login).Reads(LoginInput{}).Returns(200, NextStep{}).Returns(204, nil).Problems(400, 401, 404, 429)
	router.POST("/api/auth/password-link", s.ShowPasswordLink).Reads(ShowPasswordLinkInput{}).Returns(200, ShowPasswordLinkAnswer{}).Problems(400)
	router.POST("/api/auth/password", s.UsePasswordLink).Reads(UsePasswordLinkInput{}).Returns(200, UsePasswordLinkAnswer{}).Returns(204, nil).Problems(400, 403, 404, 429)
	router.POST("/api/auth/forgot", s.ForgotPassword).Reads(ForgotPasswordInput{}).Returns(204, nil).Problems(400, 404, 429)
	router.GET("/api/auth/setup", s.ShowSetup).Says("How the server is set up while it has no Root, and until when").Returns(200, ShowSetupAnswer{})
	router.POST("/api/auth/setup", s.SetupRoot).Reads(SetupRootInput{}).Returns(200, NextStep{}).Returns(204, nil).Problems(400, 429)
	router.POST("/api/auth/setup/backups", s.SetupBackups).Reads(SetupRestoreInput{}).Returns(200, base.Page[backups.Backup]{}).Problems(400, 429, 502)
	router.POST("/api/auth/setup/check", s.SetupCheck).Reads(SetupRestoreInput{}).Returns(200, SetupCheckAnswer{}).Problems(400, 429, 502)
	router.POST("/api/auth/setup/restore", s.SetupRestore).Reads(SetupRestoreInput{}).Returns(202, nil).Problems(400, 429, 502)
	router.GET("/api/auth/pending-link", s.PendingLink).Says("The account that a provider's sign-in found, and how that account signs in").Returns(200, PendingLinkAnswer{}).Returns(204, nil).Problems(404)
	router.POST("/api/auth/pending-link/cancel", s.CancelPendingLink).Says("Drops the pending link: nothing is signed in or linked").Returns(204, nil)
	router.POST(StepPath+"/step/code", s.StepCode).Reads(CodeInput{}).Returns(204, nil).Problems(400, 401, 403, 409, 429)
	router.POST(StepPath+"/step/email", s.StepMail).Returns(204, nil).Problems(401, 404, 409, 429, 502)
	router.POST(StepPath+"/step/passkey", s.StepAskPasskey).Returns(200, PasskeyOptions{}).Problems(401, 404, 409)
	router.POST(StepPath+"/step/passkey/use", s.StepUsePasskey).Reads(UsePasskeyInput{}).Returns(204, nil).Problems(400, 401, 403, 404, 409, 429)
	router.POST(StepPath+"/step/setup", s.StepSetup).Returns(200, AppSetup{}).Problems(401, 409)
	router.POST(StepPath+"/step/confirm", s.StepConfirm).Reads(CodeInput{}).Returns(200, RecoveryCodes{}).Problems(400, 401, 403, 409, 429)
	router.POST(StepPath+"/step/passkey/new", s.StepOfferPasskey).Returns(200, PasskeyOptions{}).Problems(401, 409)
	router.POST(StepPath+"/step/passkey/add", s.StepAddPasskey).Reads(AddPasskeyInput{}).Returns(200, RecoveryCodes{}).Problems(400, 401, 403, 409)
	// Each kind of provider has its own addresses. The flow behind them is the same.
	for _, kind := range signin.Kinds() {
		router.GET(SignInPath(kind)+"/start/:provider", s.StartSignIn(kind)).Redirects(302).Redirects(303).Problems(404).Named("start" + signInName(kind))
		router.GET(SignInPath(kind)+"/callback", s.FinishSignIn(kind)).Redirects(303).Named("finish" + signInName(kind))
		if driver, _ := signin.Lookup(kind); driver.OpenID {
			router.POST(BackChannelPath(kind), s.BackChannelLogout).Returns(200, nil).Problems(400).Is(base.Signed).Named("endSessionsAt" + driver.Word)
		}
	}
	router.GET("/.well-known/oauth-authorization-server", s.DescribeSignIn).Returns(200, DescribeSignInAnswer{})
	router.GET(oauth.ResourcePath, s.DescribeResource("", "read", "write")).Returns(200, DescribeResourceAnswer{})
	router.GET(oauth.ResourcePath+oauth.MCPPath, s.DescribeResource(oauth.MCPPath, "read", "write")).Returns(200, DescribeResourceAnswer{}).Named("describeMCPResource")
	router.GET(oauth.OAuthPath+"/authorize", OpenAuthorization).Redirects(302)
	router.GET(oauth.OAuthPath+"/continue", s.ContinueSession).Query(ContinueSessionQuery{}).Redirects(302).Returns(401, OAuthError{}).Problems(400)
	router.POST(oauth.OAuthPath+"/logout", s.Logout).Reads(LogoutInput{}).Returns(200, LogoutAnswer{}).Returns(204, nil).Problems(400)
	router.POST(oauth.OAuthPath+"/token", s.OAuthToken).ReadsRaw("application/x-www-form-urlencoded").Returns(200, OAuthTokenAnswer{}).Returns(400, OAuthError{}).Returns(401, OAuthError{}).Problems(403).Is(base.AnyOrigin)
	router.POST(oauth.OAuthPath+"/revoke", s.OAuthRevoke).ReadsRaw("application/x-www-form-urlencoded").Returns(200, nil).Returns(400, OAuthError{}).Returns(401, OAuthError{}).Is(base.AnyOrigin)
}

func signInName(kind string) string {
	driver, _ := signin.Lookup(kind)
	return driver.Word + "SignIn"
}
