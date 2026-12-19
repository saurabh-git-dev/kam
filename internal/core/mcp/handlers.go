// Package mcp is the MCP server that coding agents call: its route is in routes.go and its handler in
// handlers_mcp.go. What it answers comes from Pilot's service, with the caller's rights.
package mcp

import (
	"kam/internal/core/base"
	"kam/internal/core/items"
	"kam/internal/core/pilot"
)

// Handlers answer MCP.
type Handlers struct {
	base.Controller
	Pilot pilot.Service
	Items items.Service
}

func NewHandlers(b base.Controller, pilot pilot.Service, items items.Service) Handlers {
	return Handlers{Controller: b, Pilot: pilot, Items: items}
}
