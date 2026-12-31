package discussions

import "kam/internal/core/base"

type Handlers struct {
	base.Controller
	Service Service
}

func NewHandlers(b base.Controller, service Service) Handlers {
	return Handlers{Controller: b, Service: service}
}
