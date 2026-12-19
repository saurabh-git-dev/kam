package notifications

import (
	"kam/internal/core/base"
	"kam/internal/core/chat"
	"kam/internal/core/notifications/queries"
)

// Handlers answer the routes of notification settings and delivery.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Service Service
	Chat    chat.Service
}

func NewHandlers(b base.Controller, service Service, chat chat.Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Service: service, Chat: chat}
}
