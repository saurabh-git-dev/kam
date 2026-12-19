package apps

import (
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/spec"
)

// Routes are the apps that a person made or connected, and their approval.
func (s Handlers) Routes(private *spec.Group) {
	// The web app's client has these under auth, as before they had a folder of their own.
	private = private.In("auth")
	private.GET("/oauth/request", s.ShowAuthorization).ReturnsOneOf(200, RedirectAnswer{}, ShowAuthorizationAnswer{}).Problems(400)
	private.POST("/oauth/approve", s.ApproveApp).Reads(ApproveAppInput{}).Returns(200, RedirectAnswer{}).Problems(400)
	private.GET("/connected-apps", s.ConnectedApps).Returns(200, base.Page[ConnectedApp]{})
	private.POST("/connected-apps/:app", s.ChangeConnectedApp).Reads(ChangeConnectedAppInput{}).Returns(204, nil).Problems(400, 404)
	private.GET("/own-apps", s.OwnApps).Returns(200, OwnAppsAnswer{})
	private.POST("/own-apps", middleware.Need(oauth.CreateApps), s.SaveOwnApp).Reads(SaveOwnAppInput{}).Returns(201, AppSecret{}).Returns(204, nil).Problems(400)
	private.POST("/own-apps/secret", middleware.Need(oauth.CreateApps), s.NewOwnSecret).Reads(NewOwnSecretInput{}).Returns(200, AppSecret{}).Problems(400)
	private.POST("/own-apps/remove", s.RemoveOwnApp).Reads(RemoveOwnAppInput{}).Returns(204, nil).Problems(400)
	private.POST("/connected-apps/:app/remove", s.DisconnectApp).Returns(204, nil).Problems(404).Named("disconnectApp")
}
