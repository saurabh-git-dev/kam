package core

import (
	"kam/internal/contracts/codehost"
	"kam/internal/core/spec"
)

// codeHostWebhooks are called by the hosts themselves. The providers of the point add their own addresses first.
func (s controllers) codeHostWebhooks(router *spec.Group) {
	s.providerHooks(router, codehost.Families.Name)
	s.CodeHosts.WebhookRoutes(router)
}

func (s controllers) codeHostRoutes(scoped *spec.Group) {
	s.providerRoutes(scoped, codehost.Families.Name)
	s.CodeHosts.Routes(scoped)
}
