package codehosts

import (
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/spec"
)

// WebhookRoutes are called by the hosts themselves. The providers of code hosts add their own hooks first.
func (s Handlers) WebhookRoutes(router *spec.Group) {
	router.POST(CodeHostWebhookPath, s.CodeHostWebhook).Says("An event, sent by GitLab, Gitea or Forgejo").ReadsRaw("application/json").Returns(200, nil).Returns(202, nil).Returns(204, nil).Problems(400, 401, 404, 413, 500).Is(base.Signed)
	router.POST(CodeHostRepositoryWebhookPath, s.CodeHostRepositoryWebhook).Says("An event of one repository, sent by GitLab, Gitea or Forgejo").ReadsRaw("application/json").Returns(200, nil).Returns(202, nil).Returns(204, nil).Problems(400, 401, 404, 413, 500).Is(base.Signed)
}

// Routes are the code hosts of this kam and people's accounts there. The providers add their own settings first.
func (s Handlers) Routes(scoped *spec.Group) {
	// Anyone signed in: a link in a text shows what the caller's own account at its host may see (ATL-227).
	scoped.POST("/code-preview", s.PreviewCode).Says("What a link to code, an issue or a pull request shows").Reads(PreviewCodeInput{}).Returns(200, CodePreviewAnswer{}).Problems(400, 422)
	// The other hosts.
	people := scoped.Group("/integrations/code-host-accounts")
	people.GET("", s.ListCodeHostAccounts).Returns(200, base.Page[CodeHostLogin]{})
	people.POST("/:host", s.LinkCodeHostAccount).Reads(TokenInput{}).Returns(204, nil).Problems(400, 404, 409, 422, 502)
	people.POST("/:host/remove", s.UnlinkCodeHostAccount).Returns(204, nil).Problems(404)
	// Each host with its integration on is a built-in bot.
	bots := scoped.Group("/integrations/host-bots", middleware.Need("integrations.manage"))
	bots.GET("", s.ListHostBots).Returns(200, base.Page[HostBot]{})
	bots.POST("/:host", s.SetHostBot).Reads(SetHostBotInput{}).Returns(204, nil).Problems(404, 422)
	g := scoped.Group("/integrations/code-hosts", middleware.Need("integrations.manage"))
	g.GET("", s.ListCodeHosts).Returns(200, base.Page[CodeHostSettings]{})
	g.POST("", s.AddCodeHost).Reads(AddCodeHostInput{}).Returns(201, AddCodeHostAnswer{}).Problems(400, 409, 422, 502)
	g.POST("/:host", s.RenameCodeHost).Reads(RenameCodeHostInput{}).Returns(204, nil).Problems(400, 404, 409, 422)
	g.POST("/:host/token", s.RenewCodeHostToken).Reads(TokenInput{}).Returns(204, nil).Problems(400, 404, 409, 422, 502)
	g.POST("/:host/remove", s.RemoveCodeHost).Returns(200, RemoveCodeHostAnswer{}).Problems(404)
	g.POST("/:host/repositories/remove", s.RemoveCodeHostRepository).Reads(RemoveCodeHostRepositoryInput{}).Returns(200, RemoveCodeHostRepositoryAnswer{}).Problems(400, 404, 422)
}

// ProjectRoutes are a project's repositories and the development linked to its items.
func (s Handlers) ProjectRoutes(g *spec.Group) {
	// The repositories of a project, from every code host (ATL-229).
	g.GET("/projects/:key/repositories", s.ProjectRepositories).Returns(200, ProjectRepositoriesAnswer{}).Problems(404)
	g.GET("/projects/:key/repositories/choices", s.ProjectRepositoryChoices).Query(RepositoryChoicesQuery{}).Returns(200, base.Page[RepositoryChoice]{}).Problems(400, 404, 409, 502)
	g.POST("/projects/:key/repositories", s.AddProjectRepository).Reads(ProjectRepositoryInput{}).Returns(204, nil).Problems(400, 404, 409, 422, 502)
	g.POST("/projects/:key/repositories/linking", s.SetRepositoryLinking).Reads(RepositoryLinkingInput{}).Returns(204, nil).Problems(400, 404, 422)
	g.POST("/projects/:key/repositories/remove", s.RemoveProjectRepository).Reads(ProjectRepositoryInput{}).Returns(200, RemoveCodeHostRepositoryAnswer{}).Problems(400, 404, 422)
	g.GET("/projects/:key/development", s.BoardDevelopment).Returns(200, BoardDevelopmentAnswer{})
	g.GET("/projects/:key/items/:item/development", s.ItemDevelopment).Returns(200, ItemDevelopmentAnswer{})
	g.POST("/projects/:key/items/:item/development", s.LinkItemDevelopment).Reads(LinkItemDevelopmentInput{}).Returns(204, nil).Problems(400, 409, 422, 502)
	g.POST("/projects/:key/items/:item/development/remove", s.UnlinkItemDevelopment).Reads(UnlinkItemDevelopmentInput{}).Returns(204, nil).Problems(400, 422)
	g.POST("/projects/:key/items/:item/development/done-when-merged", s.CompleteWhenMerged).Reads(CompleteWhenMergedInput{}).Returns(204, nil).Problems(400, 422)
}
