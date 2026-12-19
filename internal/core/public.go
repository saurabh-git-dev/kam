package core

import (
	"kam/internal/core/base"
	"kam/internal/core/pilot"
	"kam/internal/core/spec"
	"kam/internal/platform/outside"
	"strings"
)

// publicRoutes need no session: signing in, the calendar feed, and the pages that explain problems.
func (s controllers) publicRoutes(router *spec.Group) {
	// The pages that the type of every error answer points to (ATL-225).
	router.GET(strings.TrimSuffix(base.ProblemDocs, "/"), base.ProblemPage).Says("The page that lists every problem type").Raw(200, "text/html").Named("problemList")
	router.GET(base.ProblemDocs+":slug", base.ProblemPage).Says("The page of one problem type, which its type points to").Raw(200, "text/html").Problems(404).Named("problemPage")
	router.GET(pilot.ConnectionDocument, s.Pilot.DescribeKam).Returns(200, outside.ClientDocument{})
	s.Accounts.PublicRoutes(router)
	s.Calendar.PublicRoutes(router)
	s.Backups.PublicRoutes(router)
	s.Settings.IconRoutes(router)
}
