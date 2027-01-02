package settings

import (
	"kam/internal/core/access"
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/projects"
	"kam/internal/core/settings/queries"
	"kam/internal/core/spec"
)

func (s Handlers) Routes(api *spec.Group) {
	api.GET("/integration-errors", s.IntegrationErrors).Returns(200, base.Page[IntegrationError]{})
	api.POST("/integration-errors/clear", s.ClearIntegrationError).Reads(ClearIntegrationErrorInput{}).Returns(204, nil).Problems(400, 403, 409)
	mail := api.Group("/email", middleware.Need("integrations.manage"))
	mail.GET("", s.ShowEmail).Returns(200, ShowEmailAnswer{})
	mail.POST("", s.SaveEmail).Reads(SaveEmailInput{}).Returns(204, nil).Problems(400, 409)
	mail.POST("/remove", s.RemoveEmail).Reads(RemoveEmailInput{}).Returns(204, nil).Problems(400, 409)
	mail.POST("/test", s.TestEmail).Reads(TestEmailInput{}).Returns(204, nil).Problems(400, 409, 502)
	api.GET("/history", middleware.Need("history.read"), s.ShowHistory).Returns(200, base.Page[queries.InstanceHistoryRow]{})
	// How people get in decides about everything else: a provider can map claims to roles.
	signIn := api.Group("", middleware.Need("signin.manage"))
	signIn.GET("/providers", s.ListProviders).Returns(200, ListProvidersAnswer{})
	signIn.POST("/providers", s.SaveProvider).Reads(SaveProviderInput{}).Returns(201, SaveProviderAnswer{}).Problems(400, 409).Named("addProvider")
	signIn.POST("/providers/:provider", s.SaveProvider).Reads(SaveProviderInput{}).Returns(200, SaveProviderAnswer{}).Problems(400, 404, 409).Named("updateProvider")
	signIn.POST("/providers/:provider/test", s.TestProvider).Returns(204, nil).Problems(404, 409, 502)
	signIn.POST("/providers/:provider/remove", s.RemoveProvider).Returns(204, nil).Problems(404, 409)
	signIn.GET("/rules", s.ShowRules).Returns(200, ShowRulesAnswer{})
	signIn.POST("/rules", s.SaveRules).Reads(SaveRulesInput{}).Returns(204, nil).Problems(400, 409)
	apps := api.Group("/external-apps", middleware.Need("integrations.manage"))
	apps.GET("", s.ShowExternalApps).Returns(200, ExternalApps{})
	apps.POST("", s.SaveExternalApps).Reads(SaveExternalAppsInput{}).Returns(204, nil).Problems(400, 409)
	brand := api.Group("", middleware.Need("brand.manage"))
	brand.POST("/name", s.RenameKam).Reads(RenameKamInput{}).Returns(204, nil).Problems(400, 409)
	brand.POST("/logo", s.UploadLogo).ReadsRaw("image/png").Returns(204, nil).Problems(400, 409, 413)
	brand.POST("/logo/remove", s.RemoveLogo).Returns(204, nil).Problems(409)
	brand.POST("/brand-color", s.SetBrandColor).Reads(SetBrandColorInput{}).Returns(204, nil).Problems(400, 409, 422)
	api.GET("/features", s.ShowFeatures).Says("The features that are on, and the brand colour. Everyone who signed in may read them").Returns(200, Features{})
	api.GET("/project-presets", middleware.Need("projects.create"), s.ShowProjectPresets).Says("The presets a new project can start from, for everyone who may make a project").Returns(200, projects.ProjectDefaults{})
	features := api.Group("", middleware.Need("features.manage"))
	features.PATCH("/features", s.SaveFeatures).Reads(SaveFeaturesInput{}).Returns(200, Features{}).Problems(400, 409)
	features.GET("/defaults", s.ShowDefaults).Returns(200, Defaults{})
	features.PATCH("/defaults", s.SaveDefaults).Reads(SaveDefaultsInput{}).Returns(200, Defaults{}).Problems(400, 409, 422)
	jobs := api.Group("/background-work", middleware.Need("jobs.manage"))
	jobs.GET("", s.BackgroundWork).Returns(200, base.Page[queries.BackgroundWork]{})
	jobs.POST("/clear", s.ClearWorkError).Reads(ClearWorkErrorInput{}).Returns(204, nil).Problems(400, 409)
	root := api.Group("", middleware.Need(access.Everything))
	root.GET("/onboarding", s.ShowOnboarding).Says("The step that the first setup is at, and what is left to set up").Returns(200, ShowOnboardingAnswer{})
	root.POST("/onboarding", s.SetOnboarding).Reads(SetOnboardingInput{}).Returns(204, nil).Problems(400, 409)
	root.GET("/releases", s.ShowReleases).Says("The running version and the newest release, kept in memory. GitHub is asked when nothing is known yet, the answer is a week old, or refetch is true").Query(ReleasesQuery{}).Returns(200, ReleasesAnswer{})
	root.GET("/notices", s.AdminNotices).Returns(200, base.Page[queries.AdminNoticesRow]{})
	root.POST("/notices/dismiss", s.DismissAdminNotice).Reads(DismissAdminNoticeInput{}).Returns(204, nil).Problems(400, 409)
	machines := api.Group("/machines", middleware.Need("integrations.manage"))
	machines.GET("", s.ListMachines).Returns(200, base.Page[queries.MachinesRow]{})
	machines.POST("", s.SaveMachine).Reads(SaveMachineInput{}).Returns(201, MachineKey{}).Returns(204, nil).Problems(400, 409)
	machines.POST("/key", s.NewMachineKey).Reads(NewMachineKeyInput{}).Returns(200, MachineKey{}).Problems(400, 409)
	machines.POST("/key/remove", s.RemoveMachineKey).Reads(MachineInput{}).Returns(204, nil).Problems(400, 409)
	machines.POST("/remove", s.RemoveMachine).Reads(MachineInput{}).Returns(204, nil).Problems(400, 409)
}

// IntegrationRoutes say which providers this kam has. Everyone who signed in may know.
func (s Handlers) IntegrationRoutes(scoped *spec.Group) {
	scoped.GET("/integrations", s.ListIntegrations).Returns(200, base.Page[Integration]{})
}

// IconRoutes are the addresses of the web app's icon, which the workspace's logo takes over. Pages before signing in
// show them too, so they need no session.
func (s Handlers) IconRoutes(router *spec.Group) {
	for _, i := range icons {
		router.GET("/"+i.name, s.Icon).Says("The icon "+i.name+": the workspace's logo, or the product's own").Raw(200, i.contentType()).Returns(304, nil).Named(i.operation)
	}
}
