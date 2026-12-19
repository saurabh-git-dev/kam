package imports

import "kam/internal/core/spec"

// Routes are a project's imports from another tracker.
func (s Handlers) Routes(g *spec.Group) {
	// The web app's client has these under projects, as before they had a folder of their own.
	g = g.In("projects")
	g.GET("/projects/:key/imports", s.ListImports).Returns(200, ListImportsAnswer{}).Problems(404)
	g.POST("/projects/:key/imports", s.StartImport).Reads(Request{}).Returns(202, StartImportAnswer{}).Problems(400, 404, 409)
	g.POST("/projects/:key/imports/:id/confirm", s.ConfirmImport).Reads(ConfirmImportInput{}).Returns(204, nil).Problems(400, 409)
	g.POST("/projects/:key/imports/:id/stop", s.StopImport).Returns(204, nil).Problems(404, 409)
}
