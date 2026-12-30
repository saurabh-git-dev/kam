package backups

import (
	"kam/internal/core/backups/queries"
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/spec"
)

// Routes are the backups of this kam, below /api/settings. A restore replaces the whole database, so backups.manage is
// as strong as Root.
func (s Handlers) Routes(api *spec.Group) {
	// The web app's client has these under settings, as before they had a folder of their own.
	root := api.Group("", middleware.Need("backups.manage")).In("settings")
	root.GET("/backups", s.ShowBackups).Returns(200, ShowBackupsAnswer{})
	root.POST("/backups", s.SaveBackups).Reads(SettingsInput{}).Returns(204, nil).Problems(400, 409)
	root.POST("/backups/test", s.TestBackupStorage).Reads(TestBackupStorageInput{}).Returns(204, nil).Problems(400, 409)
	root.POST("/backups/run", s.BackUpNow).Reads(BackUpNowInput{}).Returns(204, nil).Problems(400, 409)
	root.GET("/backups/list", s.ListBackups).Returns(200, base.Page[Backup]{}).Problems(502)
	root.POST("/backups/check", s.CheckRestore).Reads(RestoreInput{}).Returns(200, CheckRestoreAnswer{}).Problems(400, 409, 502)
	root.POST("/backups/restore", s.Restore).Reads(RestoreInput{}).Returns(202, nil).Problems(400, 409, 502)
	// What a restore turned off is turned on again on the sign-in page.
	signIn := api.Group("/sign-in-paused", middleware.Need("signin.manage")).In("settings")
	signIn.GET("", s.PausedSignIn).Returns(200, base.Page[queries.PausedSignInRow]{})
	signIn.POST("/resume", s.ResumeSignIn).Reads(ResumeSignInInput{}).Returns(204, nil).Problems(400, 409)
}

// PublicRoutes say how a restore goes. Anyone may ask: after a restore, nobody is signed in.
func (s Handlers) PublicRoutes(router *spec.Group) {
	router.In("settings").GET("/api/restore-status", s.RestoreStatus).Returns(200, Progress{})
}
