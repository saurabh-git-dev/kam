package projects

import (
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/projects/queries"
	"kam/internal/core/spec"
)

// Routes are a project itself, under both addresses of a project.
func (s Handlers) Routes(g *spec.Group) {
	g.GET("/projects/:key/events", s.ProjectStream).Raw(200, "text/event-stream").Problems(404)
	g.GET("/projects", s.ListProjects).Returns(200, base.Page[queries.ListProjectsRow]{})
	g.POST("/projects", middleware.Need("projects.create"), s.CreateProject).Reads(CreateProjectInput{}).Returns(201, queries.CreateProjectRow{}).Problems(400, 409, 422)
	g.GET("/projects/:key", s.GetProject).Returns(200, queries.ListProjectsRow{}).Problems(404)
	g.POST("/projects/:key", s.Rename).Reads(RenameInput{}).Returns(204, nil).Problems(400)
	g.POST("/projects/:key/archived", s.Archive).Reads(ArchiveInput{}).Returns(204, nil).Problems(400).Is(base.OpenWhenArchived)
	g.GET("/projects/:key/export", s.Export).Query(ExportQuery{}).Raw(200, "application/zip").Problems(404)
	g.POST("/projects/:key/delete", middleware.Need("projects.delete"), s.Delete).Reads(DeleteInput{}).Returns(204, nil).Is(base.OpenWhenArchived)
	g.GET("/projects/:key/members", s.Members).Returns(200, MembersAnswer{})
	g.POST("/projects/:key/members", s.SetMember).Reads(SetMemberInput{}).Returns(204, nil)
	g.POST("/projects/:key/members/remove", s.RemoveMember).Reads(RemoveMemberInput{}).Returns(204, nil)
}

// ChangeRoutes are what changed in a project since the reader last looked. They change nothing on the board, so they
// are mounted apart from Routes, without the middleware that announces changes.
func (s Handlers) ChangeRoutes(scoped *spec.Group) {
	scoped.GET("/projects/changes/counts", s.UnreadCounts).Returns(200, UnreadCountsAnswer{})
	scoped.GET("/projects/:key/changes", s.ProjectChanges).Returns(200, ProjectChangesAnswer{})
	scoped.GET("/projects/:key/changes/recent", s.RecentChanges).Query(RecentChangesQuery{}).Returns(200, RecentChangesAnswer{}).Problems(400, 404)
	scoped.POST("/projects/:key/changes/seen", s.SeeChanges).Reads(SeeChangesInput{}).Returns(204, nil).Problems(400)
}
