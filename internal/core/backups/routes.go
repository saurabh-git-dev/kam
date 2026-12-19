package backups

import (
	"kam/internal/core/access"
	"kam/internal/core/backups/queries"
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/spec"
)

// Routes are the backups of this kam, below /api/settings. Like how people sign in, they stay with Root.
func (s Handlers) Routes(api *spec.Group) {
	// The web app's client has these under settings, as before they had a folder of their own.
	root := api.Group("", middleware.Need(access.Everything)).In("settings")
	root.GET("/backups", s.ShowBackups).Returns(200, ShowBackupsAnswer{})
	root.POST("/backups", s.SaveBackups).Reads(SettingsInput{}).Returns(204, nil).Problems(400, 409)
	root.POST("/backups/test", s.TestBackupStorage).Reads(TestBackupStorageInput{}).Returns(204, nil).Problems(400, 409)
	root.POST("/backups/run", s.BackUpNow).Reads(BackUpNowInput{}).Returns(204, nil).Problems(400, 409)
	root.GET("/backups/list", s.ListBackups).Returns(200, base.Page[Backup]{}).Problems(502)
	root.POST("/backups/check", s.CheckRestore).Reads(RestoreInput{}).Returns(200, CheckRestoreAnswer{}).Problems(400, 409, 502)
	root.POST("/backups/restore", s.Restore).Reads(RestoreInput{}).Returns(202, nil).Problems(400, 409, 502)
	root.GET("/sign-in-paused", s.PausedSignIn).Returns(200, base.Page[queries.PausedSignInRow]{})
	root.POST("/sign-in-paused/resume", s.ResumeSignIn).Reads(ResumeSignInInput{}).Returns(204, nil).Problems(400, 409)
}

// PublicRoutes say how a restore goes. Anyone may ask: after a restore, nobody is signed in.
func (s Handlers) PublicRoutes(router *spec.Group) {
	router.In("settings").GET("/api/restore-status", s.RestoreStatus).Returns(200, Progress{})
}
