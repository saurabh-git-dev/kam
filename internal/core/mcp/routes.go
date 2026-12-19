package mcp

import (
	"kam/internal/core/base"
	"kam/internal/core/spec"
)

// Routes are the one address of MCP, on a group that needs a session or token.
func (s Handlers) Routes(route *spec.Group) {
	// JSON-RPC 2.0 in MCP's Streamable HTTP form, answered with JSON only. Errors of the protocol are its own envelope.
	route.POST("", s.AnswerMCP).Reads(RPCRequest{}).ReturnsOneOf(200, RPCAnswer{}, RPCFailure{}).Returns(202, nil).Returns(400, RPCFailure{}).Returns(413, RPCFailure{}).
		Says("Answers one MCP request (JSON-RPC 2.0)").Is(base.AnyOrigin)
	route.GET("", RefuseMCP).Refuses(405).Is(base.AnyOrigin)
	route.DELETE("", RefuseMCP).Refuses(405).Named("refuseMCPDelete").Is(base.AnyOrigin)
}
