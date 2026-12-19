// Package codehosts is the code hosts: the hosts this kam reaches, people's accounts there, a project's
// repositories, the development linked to items and the previews of links to code. It is core's side of the codehost
// contract, which the providers of code hosts call through their Plug. Its routes are in routes.go, their handlers in
// handlers_*.go, its rules in service*.go and its SQL in codehosts.sql.
package codehosts

import (
	"kam/internal/core/app"
	"kam/internal/core/codehosts/queries"
)

type Service struct {
	*app.App
	Queries *queries.Queries
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB)}
}
