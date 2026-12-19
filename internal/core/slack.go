package core

import (
	"kam/internal/contracts/chat"
	"kam/internal/core/spec"
)

// slackWebhooks are called by Slack itself. The Slack provider adds them: commands, interactions and events, at
// /api/webhooks/slack/....
func (s controllers) slackWebhooks(router *spec.Group) {
	s.providerHooks(router, chat.Families.Name)
}

// slackRoutes are Slack's connection: its provider adds the settings and a person's own account.
func (s controllers) slackRoutes(scoped *spec.Group) {
	s.providerRoutes(scoped, chat.Families.Name)
}

// slackProjectRoutes are what the Slack provider shows of a work item: its tracked threads, and the Slack messages of
// its comments, below /api/v1/projects/:key/items/:item.
func (s controllers) slackProjectRoutes(g *spec.Group) {
	s.providerItemRoutes(g, chat.Families.Name)
}
