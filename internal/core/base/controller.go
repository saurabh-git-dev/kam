// Package base has what every controller needs: reading requests, answering errors, files and changes to settings.
package base

import (
	"kam/internal/core/access"
	"kam/internal/core/app"
	"kam/internal/core/files"
)

type Controller struct {
	*app.App
	Files  files.Service
	StepUp access.StepUp
}

// New takes what every controller shares, not the bundle of services: the bundle builds the areas, whose handlers use
// base.
func New(a *app.App, files files.Service, stepUp access.StepUp) Controller {
	return Controller{App: a, Files: files, StepUp: stepUp}
}
