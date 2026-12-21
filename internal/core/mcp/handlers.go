// Package mcp is the MCP server that coding agents call. What it answers comes from Pilot's service, with the caller's
// rights.
package mcp

import (
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/base"
	"kam/internal/core/items"
	"kam/internal/core/pilot"
)

type Handlers struct {
	base.Controller
	Pilot pilot.Service
	Items items.Service
	OAuth oauth.Service
}

func NewHandlers(b base.Controller, pilot pilot.Service, items items.Service, oauth oauth.Service) Handlers {
	return Handlers{Controller: b, Pilot: pilot, Items: items, OAuth: oauth}
}
